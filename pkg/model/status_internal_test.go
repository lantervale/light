package model

import (
	"errors"
	"testing"
)

// The status is read as the answer ends, by what the loop calls right after it: the
// soonest a caller that waits for the answer could read it.
func TestTheStatusIsRightOnceAnAnswerEnds(t *testing.T) {
	cause := errors.New("segmentation fault")
	const running, waiting = true, false
	for _, c := range []struct {
		name  string
		runs  bool
		phase int
		ends  func(l *Local)
		want  State
	}{
		{"it answered", running, phaseReady, func(l *Local) { l.finished(Result{}, nil) }, Ready},
		{"the request was refused", running, phaseReady, func(l *Local) { l.finished(Result{}, cause) }, Ready},
		{"the helper crashed", running, phaseReady, func(l *Local) { l.crashed(cause, false) }, Failed},
		{"the helper crashed as it started", waiting, phaseLoading, func(l *Local) { l.crashed(cause, false) }, Failed},
		{"the helper will not run", waiting, phaseHandshake, func(l *Local) { l.refuse(cause) }, Failed},
		{"the helper will not go on", running, phaseReady, func(l *Local) { l.refuse(cause) }, Failed},
		{"the model was turned off", running, phaseReady, turnedOff, Off},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := &Local{
				opts:     Options{Dir: t.TempDir()}.withDefaults(),
				manifest: Pinned(),
				settings: Settings{On: true},
				state:    Working,
				loaded:   true,
				phase:    c.phase,
			}
			asked := &job{stream: newStream(false)}
			var got Status
			asked.unhook = func() bool {
				got = l.Status()

				return true
			}
			if c.runs {
				l.job = asked
			} else {
				l.waiting[Interactive] = []*job{asked}
			}

			c.ends(l)

			if !asked.stream.over() {
				t.Fatal("the answer did not end")
			}
			if got.State != c.want {
				t.Errorf("as the answer ended the model was %v (%q), want %v", got.State, got.Reason, c.want)
			}
			if failed := c.want == Failed; got.Loaded == (c.want != Ready) || (got.Reason != "") != failed {
				t.Errorf("as the answer ended the model was %+v", got)
			}
		})
	}
}

func turnedOff(l *Local) {
	l.settings.On = false
	l.halt(ErrChanged, l.procEpoch+1)
}
