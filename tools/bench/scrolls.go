package main

import (
	"context"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/lantervale/light/tools/internal/driver"
)

// A swipe of a trackpad: the fingers' steps grow to the fastest, a step a
// frame, and the glide the system then sends slows by a share of itself each
// frame, to its last single pixels.
const (
	fingerSteps = 12
	fastestStep = 40
	glideKeeps  = 0.94
	swipes      = 5
	// swipeRest is how long the fingers are off between two swipes.
	swipeRest = 150 * time.Millisecond
)

// A hand turns a mouse's wheel in spins of a few notches, and rests between
// them until the page stands still.
const (
	spins       = 5
	spinNotches = 6
	notchEvery  = 80 * time.Millisecond
	spinRest    = 400 * time.Millisecond
)

// toTopScript takes the page back to its top, for the next scenario.
const toTopScript = "window.scrollTo(0, 0)"

// byProgramScript scrolls the page to each of the stops it is given, one a
// frame, and ends after the last.
const byProgramScript = `
const stops = arguments[0];

return new Promise((done) => {
	let next = 0;
	const step = () => {
		if (next === stops.length) {
			done(next);
			return;
		}
		window.scrollTo({ top: stops[next], behavior: "instant" });
		next++;
		requestAnimationFrame(step);
	};
	requestAnimationFrame(step);
});`

// swipeSteps are the pixels of each frame of a swipe.
func swipeSteps() []int {
	var steps []int
	for i := 1; i <= fingerSteps; i++ {
		steps = append(steps, int(math.Round(fastestStep*float64(i)/fingerSteps)))
	}

	for speed := fastestStep * glideKeeps; speed >= 0.5; speed *= glideKeeps {
		steps = append(steps, int(math.Round(speed)))
	}

	return steps
}

// scrollSteps are the pixels of each frame of a whole scroll, without the
// rests between its swipes.
func scrollSteps() []int {
	return slices.Repeat(swipeSteps(), swipes)
}

// stopsOf are the places a page is at after each of steps.
func stopsOf(steps []int) []int {
	stops := make([]int, len(steps))
	at := 0
	for i, step := range steps {
		at += step
		stops[i] = at
	}

	return stops
}

// trackpadActions scroll by steps at x, y, one a frame.
func trackpadActions(x, y int, steps []int) []map[string]any {
	actions := make([]map[string]any, 0, len(steps))
	for _, step := range steps {
		actions = append(actions, wheelScroll(x, y, step, 0))
	}

	return wheelSource(actions)
}

// scrollByTrackpad swipes down the page as a hand does on a trackpad, the
// pointer over its middle.
func scrollByTrackpad(ctx context.Context, s *driver.Session) error {
	width, height, err := viewSize(ctx, s)
	if err != nil {
		return err
	}

	for range swipes {
		if err = s.Perform(ctx, trackpadActions(width/2, height/2, swipeSteps())); err != nil {
			return err
		}
		if err = pause(ctx, swipeRest); err != nil {
			return err
		}
	}

	return backToTheCorner(ctx, s)
}

// scrollByNotches spins a mouse's wheel down the page, the pointer over its
// middle.
func scrollByNotches(ctx context.Context, s *driver.Session) error {
	width, height, err := viewSize(ctx, s)
	if err != nil {
		return err
	}

	for range spins {
		for range spinNotches {
			if err = s.TurnWheel(ctx, width/2, height/2, 1); err != nil {
				return err
			}
			if err = pause(ctx, notchEvery); err != nil {
				return err
			}
		}
		if err = pause(ctx, spinRest); err != nil {
			return err
		}
	}

	return backToTheCorner(ctx, s)
}

// lacksCommand reports whether err is a light saying that it has no such
// command, as one older than the scenario.
func lacksCommand(err error) bool {
	return err != nil && strings.Contains(err.Error(), "unknown command")
}

// scrollByProgram has a script of the page's scroll it as far as the trackpad
// does, in as many frames, with the pointer where the trackpad has it.
func scrollByProgram(ctx context.Context, s *driver.Session) error {
	width, height, err := viewSize(ctx, s)
	if err != nil {
		return err
	}
	if err = pointAt(ctx, s, width/2, height/2); err != nil {
		return err
	}

	if _, err = s.Execute(ctx, byProgramScript, stopsOf(scrollSteps())); err != nil {
		return err
	}

	return backToTheCorner(ctx, s)
}

func pointAt(ctx context.Context, s *driver.Session, x, y int) error {
	move := pointerMove(float64(x), float64(y), 0)

	return s.Perform(ctx, []map[string]any{pointerSource([]map[string]any{move})})
}

// backToTheCorner leaves the page at its top and the pointer in its corner, as
// scroll does: the budgets of the scenarios after it begin there.
func backToTheCorner(ctx context.Context, s *driver.Session) error {
	if err := pointAt(ctx, s, 0, 0); err != nil {
		return err
	}

	return toTop(ctx, s)
}

func toTop(ctx context.Context, s *driver.Session) error {
	_, err := s.Execute(ctx, toTopScript)

	return err
}
