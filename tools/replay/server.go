package main

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

// answer is one answer as it came: its status, headers and body, and how long after it was asked for its headers
// and its last byte came.
type answer struct {
	Status int           `json:"status"`
	Header http.Header   `json:"header"`
	Body   []byte        `json:"body"`
	First  time.Duration `json:"first"`
	Last   time.Duration `json:"last"`
}

// chunks is how many writes a body is spread over when it is replayed.
const chunks = 16

// hopHeaders are those of one connection, never handed on.
func hopHeaders() []string {
	return []string{
		"Connection",
		"Keep-Alive",
		"Proxy-Connection",
		"Transfer-Encoding",
		"Upgrade",
		"Te",
		"Trailer",
	}
}

// server answers from what it kept, or, recording, forwards to the real host and keeps its answer.
type server struct {
	dir      string
	record   bool
	upstream *http.Client
	scheme   string
	authority

	mu   sync.Mutex
	kept map[string]answer
}

// open is the server of dir: its certificate authority, made the first time, and the answers kept there.
func open(dir string, record bool) (*server, error) {
	s := &server{
		dir:    dir,
		record: record,
		scheme: "https",
		kept:   map[string]answer{},
		upstream: &http.Client{
			Transport: &http.Transport{
				DisableCompression: true,
				ForceAttemptHTTP2:  true,
			},
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}

	err := s.readAuthority(dir)
	if err != nil {
		return nil, err
	}

	err = s.load()
	if errors.Is(err, fs.ErrNotExist) && record {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (s *server) mode() string {
	if s.record {
		return "recording"
	}
	return "replaying"
}

// key names a request by its method and address.
func key(r *http.Request) string {
	return r.Method + " https://" + r.Host + r.URL.RequestURI()
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.record {
		s.forward(w, r)
		return
	}

	s.mu.Lock()
	got, ok := s.kept[key(r)]
	s.mu.Unlock()
	if !ok {
		log.Printf("replay: not kept: %s", key(r))
		http.NotFound(w, r)
		return
	}
	s.replay(w, got)
}

// replay writes got with the timings it came with: its headers after First, its body spread up to Last.
func (s *server) replay(w http.ResponseWriter, got answer) {
	began := time.Now()
	time.Sleep(got.First)

	for name, values := range got.Header {
		w.Header()[name] = values
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(got.Body)))
	w.WriteHeader(got.Status)

	flusher, _ := w.(http.Flusher)
	spread := got.Last - got.First
	for i := range chunks {
		from := len(got.Body) * i / chunks
		to := len(got.Body) * (i + 1) / chunks
		_, _ = w.Write(got.Body[from:to])
		if flusher != nil {
			flusher.Flush()
		}

		due := got.First + spread*time.Duration(i+1)/chunks
		time.Sleep(due - time.Since(began))
	}
}

// forward asks the real host, keeps its answer with its timings and hands it on.
func (s *server) forward(w http.ResponseWriter, r *http.Request) {
	address := s.scheme + "://" + r.Host + r.URL.RequestURI()
	out, err := http.NewRequestWithContext( //nolint:gosec // recording forwards to the host asked for
		r.Context(),
		r.Method,
		address,
		r.Body,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	out.Header = r.Header.Clone()
	for _, h := range hopHeaders() {
		out.Header.Del(h)
	}

	began := time.Now()
	got, err := s.upstream.Do(out) //nolint:gosec // recording forwards to the host asked for
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer func() { _ = got.Body.Close() }()
	first := time.Since(began)
	body, err := io.ReadAll(got.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	last := time.Since(began)

	header := got.Header.Clone()
	for _, h := range hopHeaders() {
		header.Del(h)
	}
	header.Del("Content-Length")
	header.Del("Alt-Svc")
	s.keep(key(r), answer{
		Status: got.StatusCode,
		Header: header,
		Body:   body,
		First:  first,
		Last:   last,
	})

	for name, values := range header {
		w.Header()[name] = values
	}
	w.WriteHeader(got.StatusCode)
	_, _ = w.Write(body)
}

// keep adds got to the answers kept, saved at once.
func (s *server) keep(name string, got answer) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.kept[name] = got
	err := s.save()
	if err != nil {
		log.Printf("replay: %v", err)
	}
}

func (s *server) answers() string {
	return filepath.Join(s.dir, "answers.json")
}

func (s *server) save() error {
	data, err := json.Marshal(s.kept)
	if err != nil {
		return err
	}
	return os.WriteFile(s.answers(), data, 0o600)
}

func (s *server) load() error {
	data, err := os.ReadFile(s.answers())
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &s.kept)
}
