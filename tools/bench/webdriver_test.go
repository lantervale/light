package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/internal/profiler"
	"github.com/lantervale/light/tools/internal/driver"
)

// fakeDriver answers the WebDriver commands the bench sends as light's
// driver does, and keeps what it was asked.
type fakeDriver struct {
	navigated []string
	scripts   []string
	// performed are the sources of each Perform Actions.
	performed [][]map[string]any
	// turned is what each turn of the wheel was asked with, and wheelless a
	// light that has no such command.
	turned    []map[string]any
	wheelless bool
	level     string
	// frames are those of the recording it answers, which is no recording
	// without them.
	frames []profiler.Frame
	// startedAt and stoppedAt are when the recording was, completeAt when
	// the page was said to be complete.
	startedAt, completeAt, stoppedAt time.Time
}

func (f *fakeDriver) handler() http.Handler {
	mux := http.NewServeMux()
	answer := func(w http.ResponseWriter, value any) {
		_ = json.NewEncoder(w).Encode(map[string]any{"value": value})
	}
	fail := func(w http.ResponseWriter, status int, kind, message string) {
		w.WriteHeader(status)
		answer(w, map[string]string{"error": kind, "message": message})
	}
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, map[string]any{"ready": true})
	})
	mux.HandleFunc("POST /session", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, map[string]any{"sessionId": "s1", "capabilities": map[string]any{}})
	})
	mux.HandleFunc("POST /session/s1/url", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			URL string `json:"url"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if strings.HasPrefix(body.URL, "file:") {
			fail(w, http.StatusInternalServerError, "unsupported operation", "light opens http(s) addresses")
			return
		}
		f.navigated = append(f.navigated, body.URL)
		answer(w, nil)
	})
	mux.HandleFunc("POST /session/s1/execute/sync", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Script string `json:"script"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.scripts = append(f.scripts, body.Script)
		if strings.Contains(body.Script, "readyState") {
			f.completeAt = time.Now()
			answer(w, "complete")
			return
		}
		answer(w, []float64{2500, 1000})
	})
	mux.HandleFunc("POST /session/s1/actions", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Actions []map[string]any `json:"actions"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.performed = append(f.performed, body.Actions)
		answer(w, nil)
	})
	mux.HandleFunc("POST /session/s1/light/wheel", func(w http.ResponseWriter, r *http.Request) {
		if f.wheelless {
			fail(w, http.StatusNotFound, "unknown command", "light does not know POST light/wheel")
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.turned = append(f.turned, body)
		answer(w, nil)
	})
	mux.HandleFunc("POST /session/s1/light/recording", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Level string `json:"level"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.level = body.Level
		f.startedAt = time.Now()
		answer(w, nil)
	})
	mux.HandleFunc("DELETE /session/s1/light/recording", func(w http.ResponseWriter, _ *http.Request) {
		f.stoppedAt = time.Now()
		data := []byte("pprof")
		if f.frames != nil {
			rec := &profiler.Recording{Began: f.startedAt, Frames: f.frames}
			data, _ = profiler.Save(nil, rec)
		}
		answer(w, base64.StdEncoding.EncodeToString(data))
	})
	mux.HandleFunc("DELETE /session/s1", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, nil)
	})

	return mux
}

func TestASessionDrivesThePageAndReadsARecordingBack(t *testing.T) {
	fake := &fakeDriver{}
	server := httptest.NewServer(fake.handler())
	defer server.Close()
	ctx := context.Background()

	if err := driver.Wait(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	s, err := driver.New(ctx, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.StartRecording(ctx, "frames"); err != nil {
		t.Fatal(err)
	}
	if err = walkPage(ctx, s, "https://a.test/", pauses{}); err != nil {
		t.Fatal(err)
	}
	profile, err := s.StopRecording(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(ctx); err != nil {
		t.Fatal(err)
	}

	if fake.level != "frames" || string(profile) != "pprof" {
		t.Errorf("level %q, profile %q", fake.level, profile)
	}
	if len(fake.navigated) != 1 || fake.navigated[0] != "https://a.test/" {
		t.Errorf("navigated %v", fake.navigated)
	}
	scrolls := 0
	for _, script := range fake.scripts {
		if strings.Contains(script, "scrollTo") {
			scrolls++
		}
	}
	if scrolls != 3 {
		t.Errorf("%d scrolls for a page of 2500 in a viewport of 1000, want two down and one back up", scrolls)
	}
}

func TestAFailedCommandIsTheDriversErrorAndMessage(t *testing.T) {
	fake := &fakeDriver{}
	server := httptest.NewServer(fake.handler())
	defer server.Close()
	ctx := context.Background()
	s, err := driver.New(ctx, server.URL)
	if err != nil {
		t.Fatal(err)
	}

	err = s.Navigate(ctx, "file:///a.html")

	if err == nil || !strings.Contains(err.Error(), "unsupported operation: light opens http(s) addresses") {
		t.Errorf("error %v", err)
	}
}
