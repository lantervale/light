package dom

import (
	"encoding/json"
	"errors"
	"math"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
	styling "github.com/lantervale/ember/ui/style"
)

// animations are what the page's scripts run with element.animate(): each
// ui's own, by the number scripts know it by. Their time is the scripts'.
type animations struct {
	running map[int]*ui.ScriptAnimation
	last    int
}

// scriptTiming is an animation's timing as scripts send it: times in
// milliseconds, Infinite for iterations no number holds.
type scriptTiming struct {
	Duration   float64 `json:"duration"`
	Delay      float64 `json:"delay"`
	Iterations float64 `json:"iterations"`
	Infinite   bool    `json:"infinite"`
	Direction  string  `json:"direction"`
	Fill       string  `json:"fill"`
	Easing     string  `json:"easing"`
	Composite  string  `json:"composite"`
}

// scriptKeyframe is a keyframe as scripts send it: its declarations
// already written as a style attribute writes them.
type scriptKeyframe struct {
	Offset       float64 `json:"offset"`
	Easing       string  `json:"easing"`
	Composite    string  `json:"composite"`
	Declarations string  `json:"declarations"`
}

var errNoAnimation = errors.New("light: a script named an animation the page does not run")

func (r *Runtime) animationOps() {
	r.animations.running = map[int]*ui.ScriptAnimation{}
	r.ops["animate"] = r.on(r.animate)
	r.ops["seekAnimation"] = r.seekAnimation
	r.ops["removeAnimation"] = r.removeAnimation
	r.ops["restyled"] = r.on(r.restyled)
	r.ops["transitionsOf"] = r.on(r.transitionsOf)
	r.ops["animationsOf"] = r.on(r.animationsOf)
	r.ops["takeAnimation"] = r.on(r.takeAnimation)
	r.ops["seekTransition"] = r.on(r.seekTransition)
}

// restyled has the styles follow the page, which begins the transitions of
// what a script just changed: reading a computed value does, of any element.
func (r *Runtime) restyled(n *ui.Node, _ arguments) (any, error) {
	r.fresh()
	css.ComputedValueBeforeLayout(r.doc, n, "display")

	return nothing()
}

// transitionsOf lists an element's running transitions, each its
// longhand's name, then its elapsed time, delay and duration in
// milliseconds.
func (r *Runtime) transitionsOf(n *ui.Node, _ arguments) (any, error) {
	list := []any{}
	for _, running := range r.doc.TransitionsOf(n) {
		entry := []any{
			running.Property,
			float64(running.Elapsed) * 1000,
			float64(running.Delay) * 1000,
			float64(running.Duration) * 1000,
		}
		list = append(list, entry)
	}

	return list, nil
}

// animationDirections and animationFills are the words of what ui says of an
// animation.
//
//nolint:gochecknoglobals // lookup tables
var (
	animationDirections = map[styling.AnimationDirection]string{
		styling.AnimateNormal:           "normal",
		styling.AnimateReverse:          "reverse",
		styling.AnimateAlternate:        "alternate",
		styling.AnimateAlternateReverse: "alternate-reverse",
	}
	animationFills = map[styling.AnimationFill]string{
		styling.FillNone:      "none",
		styling.FillForwards:  "forwards",
		styling.FillBackwards: "backwards",
		styling.FillBoth:      "both",
	}
)

// animationsOf lists the animations of @keyframes an element's style gives it:
// of each its name, its elapsed time, delay and duration in milliseconds, its
// iterations, below 0 for no end, its direction, its fill and whether it is
// paused.
func (r *Runtime) animationsOf(n *ui.Node, _ arguments) (any, error) {
	list := []any{}
	for _, running := range r.doc.AnimationsOf(n) {
		iterations := float64(running.Iterations)
		if math.IsInf(iterations, 1) {
			iterations = -1
		}
		entry := []any{
			running.Name,
			float64(running.Elapsed) * 1000,
			float64(running.Delay) * 1000,
			float64(running.Duration) * 1000,
			iterations,
			animationDirections[running.Direction],
			animationFills[running.Fill],
			running.Paused,
		}
		list = append(list, entry)
	}

	return list, nil
}

// takeAnimation has a script move one of animationsOf, by its place there, and
// gives the number it then knows it by, 0 where there is none.
func (r *Runtime) takeAnimation(n *ui.Node, a arguments) (any, error) {
	taken := r.doc.TakeAnimation(n, int(a.number(1)))
	if taken == nil {
		return 0, nil
	}
	r.animations.last++
	r.animations.running[r.animations.last] = taken

	return r.animations.last, nil
}

// seekTransition puts an element's transition of a longhand at a time in
// milliseconds from its making.
func (r *Runtime) seekTransition(n *ui.Node, a arguments) (any, error) {
	property := a.text(1)
	at := float32(a.number(2) / 1000)
	r.doc.SeekTransition(n, property, at)

	return nothing()
}

// animate starts an animation of an element from its keyframes and its
// timing, each as JSON, and gives its number.
func (r *Runtime) animate(n *ui.Node, a arguments) (any, error) {
	var frames []scriptKeyframe
	if err := json.Unmarshal([]byte(a.text(1)), &frames); err != nil {
		return nil, err
	}
	var timing scriptTiming
	if err := json.Unmarshal([]byte(a.text(2)), &timing); err != nil {
		return nil, err
	}

	keyframes := make([]css.ScriptKeyframe, 0, len(frames))
	for _, f := range frames {
		keyframe := css.ScriptKeyframe{
			Offset:       float32(f.Offset),
			Easing:       f.Easing,
			Composite:    f.Composite,
			Declarations: f.Declarations,
		}
		keyframes = append(keyframes, keyframe)
	}
	iterations := float32(timing.Iterations)
	if timing.Infinite {
		iterations = float32(math.Inf(1))
	}
	runs := css.ScriptTiming{
		Duration:   float32(timing.Duration / 1000),
		Delay:      float32(timing.Delay / 1000),
		Iterations: iterations,
		Direction:  timing.Direction,
		Fill:       timing.Fill,
		Easing:     timing.Easing,
		Composite:  timing.Composite,
	}

	r.animations.last++
	r.animations.running[r.animations.last] = css.Animate(r.doc, n, keyframes, runs)

	return r.animations.last, nil
}

// seekAnimation puts an animation at a time of its own, in
// milliseconds, or takes its effect off for a time that is null.
func (r *Runtime) seekAnimation(a arguments) (any, error) {
	running := r.animations.running[int(a.number(0))]
	if running == nil {
		return nil, errNoAnimation
	}
	at, timed := 0.0, false
	if len(a) > 1 {
		at, timed = a[1].(float64)
	}
	running.Seek(at/1000, timed)

	return nothing()
}

// removeAnimation takes an animation off its element for good.
func (r *Runtime) removeAnimation(a arguments) (any, error) {
	id := int(a.number(0))
	if running := r.animations.running[id]; running != nil {
		running.Remove()
		delete(r.animations.running, id)
	}

	return nothing()
}
