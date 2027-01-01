package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/lantervale/light/tools/internal/driver"
)

// The scenarios of the bench, those the strategy names (ember#748): each
// is recorded on its own, after the page is loaded.
const (
	ScenarioLoad   = "load"
	ScenarioReload = "reload"
	ScenarioRest   = "rest"
	// ScenarioScroll turns the wheel by 120 pixels at a time, the pointer in
	// the page's corner: fewer and longer steps than a hand's.
	ScenarioScroll = "scroll"
	// ScenarioScrollNotches turns a mouse's wheel, a notch at a time, and the
	// page glides from one to the next.
	ScenarioScrollNotches = "scroll-notches"
	// ScenarioScrollProgram and ScenarioScrollTrackpad go the same way in as
	// many frames, by the page's own script and by a trackpad's steps.
	ScenarioScrollProgram  = "scroll-program"
	ScenarioScrollTrackpad = "scroll-trackpad"

	ScenarioPointer  = "pointer"
	ScenarioHover    = "hover"
	ScenarioResize   = "resize"
	ScenarioDevtools = "devtools"
	ScenarioTyping   = "typing"
	// ScenarioSlowTyping types the same text with the time, after each key,
	// for the page to end what the key began. Typing alone measures how much
	// of it a page gets done before the next key, so that a light whose
	// scripts run faster can lay out more there.
	ScenarioSlowTyping = "slow-typing"
	// ScenarioInspector scrolls the page with an element selected in the
	// Inspector.
	ScenarioInspector = "inspector"
)

// scenarioNames are the scenarios in the order they run.
func scenarioNames() []string {
	return []string{
		ScenarioLoad, ScenarioReload, ScenarioRest, ScenarioScroll, ScenarioScrollProgram, ScenarioScrollTrackpad,
		ScenarioScrollNotches, ScenarioPointer, ScenarioHover,
		ScenarioResize, ScenarioDevtools, ScenarioTyping, ScenarioSlowTyping, ScenarioInspector,
	}
}

// The window the scenarios run in, and what they do.
const (
	windowWidth  = 1280
	windowHeight = 800
	restFor      = 5 * time.Second
	wheelNotch   = 120
	wheelTicks   = 120
	sweepSteps   = 40
	hoverRounds  = 3
	hoverFor     = time.Second
	resizeStep   = 40
	resizeTo     = 900
	splitFrom    = 300
	splitTo      = 500
	splitStep    = 20
	typed        = "lantervale bench"
	typingPause  = 60 * time.Millisecond
	slowPause    = 600 * time.Millisecond
)

// scenarioFits reports whether a scenario runs on a target: the devtools
// drag and the Inspector on the devtools page alone, typing where the page
// has a field.
func scenarioFits(name string, tg target, hasField bool) bool {
	switch name {
	case ScenarioDevtools, ScenarioInspector:
		return tg.Page.Kind == KindDevtools
	case ScenarioTyping, ScenarioSlowTyping:
		return hasField
	}

	return true
}

// readyScenario readies s for the scenario called name, before its
// recording: the Inspector is opened on an element. The others start from
// the page as it is.
func readyScenario(ctx context.Context, s *driver.Session, name string) error {
	if name != ScenarioInspector {
		return nil
	}

	return openInspector(ctx, s)
}

// runScenario runs the scenario called name on s, the page loaded, with
// the recording under way; load and reload are run by the caller, as
// they open the page and wait for it.
func runScenario(ctx context.Context, s *driver.Session, name string) error {
	switch name {
	case ScenarioRest:
		return pause(ctx, restFor)
	case ScenarioScroll, ScenarioInspector:
		return scroll(ctx, s)
	case ScenarioScrollProgram:
		return scrollByProgram(ctx, s)
	case ScenarioScrollTrackpad:
		return scrollByTrackpad(ctx, s)
	case ScenarioScrollNotches:
		return scrollByNotches(ctx, s)
	case ScenarioPointer:
		return sweep(ctx, s)
	case ScenarioHover:
		return hover(ctx, s)
	case ScenarioResize:
		return resizeSweep(ctx, s)
	case ScenarioDevtools:
		return splitDrag(ctx, s)
	case ScenarioTyping:
		return typing(ctx, s, typingPause)
	case ScenarioSlowTyping:
		return typing(ctx, s, slowPause)
	}

	return fmt.Errorf("bench: no scenario is called %q", name)
}

// scroll turns the wheel down the page a notch a tick, and goes back to
// the top.
func scroll(ctx context.Context, s *driver.Session) error {
	if err := s.Perform(ctx, wheelActions(wheelNotch, wheelTicks)); err != nil {
		return err
	}

	return toTop(ctx, s)
}

// sweep moves the pointer across the page's view, corner to corner.
func sweep(ctx context.Context, s *driver.Session) error {
	width, height, err := viewSize(ctx, s)
	if err != nil {
		return err
	}

	return s.Perform(ctx, sweepActions(width, height))
}

// viewSize is the page's view, in CSS pixels: the window less light's own
// bars.
func viewSize(ctx context.Context, s *driver.Session) (int, int, error) {
	raw, err := s.Execute(ctx, "return [window.innerWidth, window.innerHeight]")
	if err != nil {
		return 0, 0, err
	}
	var size []int
	if err = json.Unmarshal(raw, &size); err != nil || len(size) != 2 {
		return 0, 0, fmt.Errorf("bench: the view's size did not come as two numbers: %s", raw)
	}

	return size[0], size[1], nil
}

// hover puts the pointer on the first link, rests, takes it off, rests,
// a few rounds.
func hover(ctx context.Context, s *driver.Session) error {
	x, y, ok, err := firstLinkMiddle(ctx, s)
	if err != nil {
		return err
	}
	if !ok {
		return pause(ctx, hoverFor)
	}

	return s.Perform(ctx, hoverActions(x, y, hoverRounds))
}

// resizeSweep narrows the window step by step and widens it back.
func resizeSweep(ctx context.Context, s *driver.Session) error {
	for _, width := range resizeWidths(windowWidth, resizeTo, resizeStep) {
		if err := s.SetWindowRect(ctx, width, windowHeight); err != nil {
			return err
		}
		if err := pause(ctx, 20*time.Millisecond); err != nil {
			return err
		}
	}

	return nil
}

// splitDrag opens the developer tools and drags their split down and
// up, as a hand does, then closes them.
func splitDrag(ctx context.Context, s *driver.Session) error {
	if err := s.SetDevtools(ctx, true, splitFrom); err != nil {
		return err
	}
	for _, height := range splitHeights(splitFrom, splitTo, splitStep) {
		if err := s.SetDevtools(ctx, true, height); err != nil {
			return err
		}
		if err := pause(ctx, 30*time.Millisecond); err != nil {
			return err
		}
	}

	return s.SetDevtools(ctx, false, 0)
}

// typing focuses the page's first field and types in it, then empties
// it.
func typing(ctx context.Context, s *driver.Session, between time.Duration) error {
	if _, err := s.Execute(ctx, focusFieldScript); err != nil {
		return err
	}
	if err := s.Perform(ctx, typingActions(typed, between)); err != nil {
		return err
	}
	_, err := s.Execute(ctx, "var f = document.activeElement; if (f) { f.value = ''; f.blur() }")

	return err
}

// fieldSelector finds the first field a person types in.
const fieldSelector = `input[type=search], input[type=text], input:not([type]), textarea`

// focusFieldScript focuses the first field.
const focusFieldScript = `var f = document.querySelector('` + fieldSelector + `'); if (f) f.focus(); return !!f`

// hasField reports whether the page has a field to type in.
func hasField(ctx context.Context, s *driver.Session) (bool, error) {
	raw, err := s.Execute(ctx, "return !!document.querySelector('"+fieldSelector+"')")
	if err != nil {
		return false, err
	}

	return string(raw) == "true", nil
}

// firstLinkMiddle is where the first link in view has its middle, ok
// when the page has one: a link placed off the view, as a skip link is,
// is passed over.
func firstLinkMiddle(ctx context.Context, s *driver.Session) (float64, float64, bool, error) {
	raw, err := s.Execute(ctx, `for (var a of document.querySelectorAll('a[href]')) {
	var r = a.getBoundingClientRect();
	if (r.width > 0 && r.height > 0 && r.left >= 0 && r.top >= 0 && r.right <= window.innerWidth &&
		r.bottom <= window.innerHeight) return [r.left + r.width / 2, r.top + r.height / 2];
}
return null`)
	if err != nil {
		return 0, 0, false, err
	}
	if string(raw) == "null" {
		return 0, 0, false, nil
	}
	var at []float64
	if err = json.Unmarshal(raw, &at); err != nil || len(at) != 2 {
		return 0, 0, false, fmt.Errorf("bench: the link's middle did not come as two numbers: %s", raw)
	}

	return at[0], at[1], true, nil
}

// The keys of an action as WebDriver spells them.
const (
	keyType     = "type"
	keyActions  = "actions"
	keyDuration = "duration"
	keyValue    = "value"
)

// wheelActions turn the wheel down notch pixels, ticks times.
func wheelActions(notch, ticks int) []map[string]any {
	actions := make([]map[string]any, 0, ticks)
	for range ticks {
		actions = append(actions, wheelScroll(0, 0, notch, 16))
	}

	return wheelSource(actions)
}

// wheelScroll scrolls by a number of pixels at x, y.
func wheelScroll(x, y, pixels, durationMS int) map[string]any {
	return map[string]any{
		keyType:     "scroll",
		"x":         x,
		"y":         y,
		"origin":    "viewport",
		"deltaX":    0,
		"deltaY":    pixels,
		keyDuration: durationMS,
	}
}

func wheelSource(actions []map[string]any) []map[string]any {
	return []map[string]any{{keyType: "wheel", "id": "wheel", keyActions: actions}}
}

// sweepActions move the pointer across the window, from its top-left to
// its bottom-right, in steps.
func sweepActions(width, height int) []map[string]any {
	actions := make([]map[string]any, 0, sweepSteps+1)
	for i := 0; i <= sweepSteps; i++ {
		x := (width - 2) * i / sweepSteps
		y := (height - 2) * i / sweepSteps
		actions = append(actions, pointerMove(float64(x+1), float64(y+1), 50))
	}

	return []map[string]any{pointerSource(actions)}
}

// hoverActions put the pointer at x, y, rest, take it to the corner,
// rest, rounds times.
func hoverActions(x, y float64, rounds int) []map[string]any {
	var actions []map[string]any
	for range rounds {
		actions = append(actions, pointerMove(x, y, 50), pauseAction(hoverFor), pointerMove(1, 1, 50), pauseAction(hoverFor))
	}

	return []map[string]any{pointerSource(actions)}
}

// typingActions press and release each character of text, a pause
// between.
func typingActions(text string, between time.Duration) []map[string]any {
	var actions []map[string]any
	for _, r := range text {
		key := string(r)
		actions = append(actions, map[string]any{keyType: "keyDown", keyValue: key},
			map[string]any{keyType: "keyUp", keyValue: key}, pauseAction(between))
	}

	return []map[string]any{{keyType: "key", "id": "keys", keyActions: actions}}
}

// resizeWidths are the widths a sweep takes from one width to another
// and back, a step at a time, the ends included.
func resizeWidths(from, to, step int) []int {
	var widths []int
	for w := from - step; w > to; w -= step {
		widths = append(widths, w)
	}
	widths = append(widths, to)
	for w := to + step; w < from; w += step {
		widths = append(widths, w)
	}

	return append(widths, from)
}

// splitHeights are the heights a drag of the split takes down and back.
func splitHeights(from, to, step int) []int {
	var heights []int
	for h := from + step; h < to; h += step {
		heights = append(heights, h)
	}
	heights = append(heights, to)
	for h := to - step; h > from; h -= step {
		heights = append(heights, h)
	}

	return append(heights, from)
}

func pointerSource(actions []map[string]any) map[string]any {
	return map[string]any{
		keyType: "pointer", "id": "mouse", "parameters": map[string]any{"pointerType": "mouse"}, keyActions: actions,
	}
}

func pointerMove(x, y float64, durationMS int) map[string]any {
	return map[string]any{keyType: "pointerMove", "x": x, "y": y, "origin": "viewport", keyDuration: durationMS}
}

func pauseAction(d time.Duration) map[string]any {
	return map[string]any{keyType: "pause", keyDuration: d.Milliseconds()}
}
