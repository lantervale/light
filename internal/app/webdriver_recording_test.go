package app //nolint:testpackage // the driver is checked against the screen it records: its profiler

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/lantervale/light/internal/profiler"
	"github.com/lantervale/light/pkg/webdriver"
)

func TestARecordingStartedOverWebDriverIsThePerformanceTabs(t *testing.T) {
	srv, _ := crypt(t)
	d := drive(t)
	d.begin("{}")
	d.open(srv.URL + "/")
	d.ok("POST", "/{s}/light/recording", `{"level":"functions"}`)
	if !d.profiler.Recording() {
		t.Fatal("the screen's profiler does not record once a recording is started")
	}
	if rec := d.profiler.Shown(); rec.Level != profiler.Functions || rec.Address != srv.URL+"/" {
		t.Fatalf("the recording keeps level %d of %q", rec.Level, rec.Address)
	}
	d.fails(webdriver.UnsupportedOperation, "POST", "/{s}/light/recording", `{"level":"frames"}`)
	d.until("frames are recorded", func() bool { return len(d.profiler.Frames()) >= 5 })
	var progress webdriver.Recording
	if err := json.Unmarshal([]byte(d.ok("GET", "/{s}/light/recording", "")), &progress); err != nil {
		t.Fatalf("the recording's progress is no JSON: %v", err)
	}
	if progress.Frames < 5 || progress.At <= 0 {
		t.Fatalf("the progress says %+v of a recording of %d frames", progress, len(d.profiler.Frames()))
	}

	var encoded string
	if err := json.Unmarshal([]byte(d.ok("DELETE", "/{s}/light/recording", "")), &encoded); err != nil {
		t.Fatalf("a stop answers no string: %v", err)
	}
	if d.profiler.Recording() {
		t.Fatal("the profiler still records once stopped")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("the profile is not in base64: %v", err)
	}
	saved, err := d.profiler.Saved()
	if err != nil || string(saved) != string(data) {
		t.Fatalf("the profile answered is not the one Save .pprof writes (%v)", err)
	}
	rec, _, err := profiler.Open(data)
	if err != nil {
		t.Fatalf("the profile answered does not open as a recording: %v", err)
	}
	if rec.Level != profiler.Functions || len(rec.Frames) < 5 {
		t.Fatalf("the profile holds %d frames at level %d", len(rec.Frames), rec.Level)
	}

	d.fails(webdriver.NoSuchRecording, "GET", "/{s}/light/recording", "")
	a := d.fails(webdriver.NoSuchRecording, "DELETE", "/{s}/light/recording", "")
	if a.message == "" {
		t.Fatal("a stop with no recording says nothing of why")
	}
	d.clean()
}

func TestEndingTheSessionStopsItsRecording(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.ok("POST", "/{s}/light/recording", `{"level":"frames"}`)
	d.ok("DELETE", "/{s}", "")
	if d.profiler.Recording() {
		t.Fatal("a recording goes on once its session ended")
	}
	d.begin("{}")
	d.fails(webdriver.NoSuchRecording, "DELETE", "/{s}/light/recording", "")
	d.clean()
}

// The driver records at no level it does not know: one past the routes'
// check is refused, never recorded as frames.
func TestTheDriverRecordsAtNoLevelItDoesNotKnow(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	done := make(chan error, 1)
	go func() { done <- d.driver.StartRecording(t.Context(), "everything") }()
	var err error
	d.until("the start is answered", func() bool {
		select {
		case err = <-done:
			return true
		default:
			return false
		}
	})
	var refused *webdriver.Error
	if !errors.As(err, &refused) || refused.Code != webdriver.InvalidArgument {
		t.Fatalf("an unknown level is answered %v", err)
	}
	if d.profiler.Recording() {
		t.Fatal("an unknown level still records")
	}
	d.clean()
}

func TestARecordingsProgressNamesTheLastBusyFrame(t *testing.T) {
	frames := []profiler.Frame{
		{At: 0, Restyled: 3},
		{At: 16 * time.Millisecond, Requests: []profiler.Request{{}}},
		{At: 32 * time.Millisecond},
		{At: 48 * time.Millisecond},
	}

	got := progressOf(frames)
	none := progressOf(nil)

	if got.Frames != 4 || got.At != 48*time.Millisecond || got.BusyAt != 16*time.Millisecond {
		t.Errorf("progress %+v", got)
	}
	if none.Frames != 0 || none.BusyAt != -1 {
		t.Errorf("no frames: %+v", none)
	}
}
