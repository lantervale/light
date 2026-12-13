package app

import (
	"context"
	"fmt"
	"time"

	"github.com/lantervale/light/internal/profiler"
	"github.com/lantervale/light/pkg/webdriver"
)

// recordingLevel is the level of a recording light/recording is sent
// as level, and whether light has it: one it has not is refused, never
// recorded as frames.
func recordingLevel(level string) (profiler.Level, bool) {
	switch level {
	case webdriver.RecordFrames:
		return profiler.Frames, true
	case webdriver.RecordTouched:
		return profiler.Touched, true
	case webdriver.RecordFunctions:
		return profiler.Functions, true
	}
	return profiler.Frames, false
}

// StartRecording records the session's window's page as the Performance
// tab's Record does at that level, into the same recorder: the window's
// frames from then on, and light's CPU profile. One recording is under
// way at a time, as the CPU profile is the whole program's.
func (d *Driver) StartRecording(ctx context.Context, level string) error {
	recorded, known := recordingLevel(level)
	if !known {
		return webdriver.Errorf(webdriver.InvalidArgument, fmt.Sprintf("%q is no level of a recording: %q, %q or %q",
			level, webdriver.RecordFrames, webdriver.RecordTouched, webdriver.RecordFunctions))
	}
	return d.once(ctx, func() error {
		s, err := d.window()
		if err != nil {
			return err
		}
		if d.recording() != nil {
			return webdriver.Errorf(webdriver.UnsupportedOperation, "a recording is under way already: stop it first")
		}
		s.profiler.Start(recorded, shownBy(s.browser.Tab().Current()), time.Now())
		s.tools.Refresh()
		return nil
	})
}

// StopRecording stops the recording under way, wherever it was started,
// and answers it as Save .pprof writes it: light's CPU profile with the
// frames in it.
func (d *Driver) StopRecording(ctx context.Context) ([]byte, error) {
	var data []byte
	err := d.once(ctx, func() error {
		s := d.recording()
		if s == nil {
			return webdriver.Errorf(webdriver.NoSuchRecording,
				"no recording is under way: POST /session/{id}/light/recording starts one")
		}
		s.profiler.Stop()
		s.tools.Refresh()
		var failed error
		data, failed = s.profiler.Saved()
		return failed
	})
	return data, err
}

// recording is the screen whose recording is under way, nil for none.
func (d *Driver) recording() *Screen {
	for _, s := range d.p.screens {
		if s.profiler.Recording() {
			return s
		}
	}
	return nil
}

// stopRecording stops the recording under way, if any, and keeps it in
// its Performance tab.
func (d *Driver) stopRecording() {
	if s := d.recording(); s != nil {
		s.profiler.Stop()
		s.tools.Refresh()
	}
}
