package main

import (
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lantervale/light/tools/internal/recording"
)

func gzipped(t *testing.T, text string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	_, err := z.Write([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	err = z.Close()
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// recorded is the folder of a recording of the page at path of an origin answering with body.
func recorded(t *testing.T, path string, body []byte) (string, string) {
	t.Helper()
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write(body)
	}))
	defer origin.Close()

	dir := t.TempDir()
	s, err := open(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	transport, ok := origin.Client().Transport.(*http.Transport)
	if !ok {
		t.Fatal("the test server's client has no *http.Transport")
	}
	transport.DisableCompression = true
	s.upstream.Transport = transport
	host := origin.Listener.Addr().String()

	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://"+host+path, nil))
	if !bytes.Equal(w.Body.Bytes(), body) {
		t.Fatalf("recording handed on %q, want %q", w.Body.Bytes(), body)
	}
	return dir, host
}

func TestAnAnswerRecordedIsReplayedByteForByte(t *testing.T) {
	body := gzipped(t, "<!doctype html><p>kept")
	dir, host := recorded(t, "/wiki/Main_Page", body)

	s, err := open(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://"+host+"/wiki/Main_Page", nil))

	if w.Code != http.StatusTeapot {
		t.Errorf("status %d, want %d", w.Code, http.StatusTeapot)
	}
	if got := w.Header().Get("Content-Encoding"); got != "gzip" {
		t.Errorf("Content-Encoding %q, want gzip", got)
	}
	if !bytes.Equal(w.Body.Bytes(), body) {
		t.Errorf("body %q, want %q", w.Body.Bytes(), body)
	}
}

func TestAnAnswerNotKeptIsNotFound(t *testing.T) {
	dir, host := recorded(t, "/kept", []byte("kept"))

	s, err := open(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://"+host+"/other", nil))

	if w.Code != http.StatusNotFound {
		t.Errorf("status %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestAReplayedAnswerTakesAsLongAsItCameIn(t *testing.T) {
	s, err := open(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	slow := recording.Answer{
		Status: http.StatusOK,
		Body:   []byte("slow"),
		First:  40 * time.Millisecond,
		Last:   80 * time.Millisecond,
	}

	began := time.Now()
	s.replay(httptest.NewRecorder(), slow)
	took := time.Since(began)

	if took < slow.Last {
		t.Errorf("replayed in %v, want at least %v", took, slow.Last)
	}
}

func TestEachHostGetsACertificateTheAuthorityKeptSigned(t *testing.T) {
	dir := t.TempDir()
	s, err := open(dir, true)
	if err != nil {
		t.Fatal(err)
	}

	made, err := s.certificate(&tls.ClientHelloInfo{ServerName: "en.wikipedia.org"})
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(made.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}

	caPEM, err := os.ReadFile(filepath.Join(dir, "ca.pem"))
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AppendCertsFromPEM(caPEM)
	_, err = leaf.Verify(x509.VerifyOptions{
		DNSName: "en.wikipedia.org",
		Roots:   roots,
	})
	if err != nil {
		t.Errorf("the certificate does not verify against ca.pem: %v", err)
	}
}

func TestACookieSetIsHandedOnButNotKept(t *testing.T) {
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Add("Set-Cookie", "session=secret; Secure")
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("hello"))
	}))
	defer origin.Close()
	dir := t.TempDir()
	s, err := open(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	s.upstream.Transport = origin.Client().Transport
	host := origin.Listener.Addr().String()

	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://"+host+"/", nil))
	kept := s.kept["GET https://"+host+"/"]

	if w.Header().Get("Set-Cookie") == "" {
		t.Error("the recording did not hand the cookie on to the browser")
	}
	if kept.Header.Get("Set-Cookie") != "" {
		t.Errorf("the recording kept the cookie: %v", kept.Header)
	}
}
