package app //nolint:testpackage // the driver is checked against the screen it records: its profiler

import (
	"encoding/base64"
	"encoding/json"
	"testing"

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
