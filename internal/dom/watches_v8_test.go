//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// watching is a page whose scripts write down what their observers are
// told.
//
//nolint:lll // a rule or a script is one line
const watching = `<!DOCTYPE html><style>html, body { margin: 0 } #far { margin-top: 1000px; width: 100px; height: 100px }
	#box { width: 100px; height: 100px; overflow: auto } #in { margin-top: 150px; width: 50px; height: 50px }</style>
	<div id="box"><div id="in"></div></div><div id="far"></div><div style="height: 3000px"></div><script>
	var told = [];
	const round = (n) => Math.round(n * 100) / 100;
	const place = (r) => r ? [r.left, r.top, r.right, r.bottom].map(round).join(" ") : "none";
	const watch = (target, options) => {
		const seen = (entries) => entries.forEach((e) => told.push(e.target.id + (e.isIntersecting ? " in " : " out ") + round(e.intersectionRatio)));
		const observer = new IntersectionObserver(seen, options);
		observer.observe(target);
		return observer;
	};
	const size = (target, options) => {
		const observer = new ResizeObserver((entries) => entries.forEach((e) => told.push(e.target.id + " " +
			[e.contentRect.x, e.contentRect.y, e.contentRect.width, e.contentRect.height].join(" "))));
		observer.observe(target, options);
		return observer;
	};
</script>`

// tells runs a script, then two frames, and gives what the page's
// observers were told.
func (s *scripted) tells(code string) string {
	s.t.Helper()
	s.eval(code + "; 0")
	for range 2 {
		s.rt.Frame()
		s.layout()
	}
	s.rt.Frame()

	return s.eval(`told.splice(0).join(", ")`)
}

type step struct{ name, script, want string }

func (s *scripted) walks(steps []step) {
	s.t.Helper()
	for _, c := range steps {
		if got := s.tells(c.script); got != c.want {
			s.t.Errorf("%s: %s tells %q, want %q", c.name, c.script, got, c.want)
		}
	}
}

func TestAnIntersectionObserverTellsWhatComesInView(t *testing.T) {
	run(t, watching).walks([]step{
		{"below the view", `var one = watch(far)`, "far out 0"},
		{"at rest", ``, ""},
		{"still below", `scrollTo(0, 300)`, ""},
		{"in part, as at first with no threshold", `scrollTo(0, 550)`, "far in 0.5"},
		{"more of it, no threshold crossed", `scrollTo(0, 600)`, ""},
		{"scrolled past", `scrollTo(0, 2000)`, "far out 0"},
		{"let go", `one.unobserve(far); scrollTo(0, 600)`, ""},
		{"observed again", `one.observe(far)`, "far in 1"},
		{"disconnected", `one.disconnect(); scrollTo(0, 0)`, ""},
	})
}

//nolint:lll // a script is one line of its table
func TestAnIntersectionObserverFollowsItsOptions(t *testing.T) {
	run(t, watching).walks([]step{
		{"a margin makes the view larger", `var one = watch(far, { rootMargin: "0px 0px 600px 0px" })`, "far in 1"},
		{"a margin in percents", `one.disconnect(); one = watch(far, { rootMargin: "0px 0px 87.5%" })`, "far in 0.25"},
		{"each threshold is told", `one.disconnect(); one = watch(far, { threshold: [0.25, 0.75] })`, "far out 0"},
		{"below the first", `scrollTo(0, 510)`, ""},
		{"the first", `scrollTo(0, 550)`, "far in 0.5"},
		{"the second", `scrollTo(0, 590)`, "far in 0.9"},
		{"below the first again", `scrollTo(0, 510)`, "far out 0.1"},
		{"clipped by what scrolls it", `one.disconnect(); scrollTo(0, 0); one = watch(document.getElementById("in"))`, "in out 0"},
		{"scrolled in it", `box.scrollTop = 75`, "in in 0.5"},
		{"in a root of its own", `one.disconnect(); one = watch(document.getElementById("in"), { root: box, threshold: 1 })`, "in out 0.5"},
		{"wholly in it", `box.scrollTop = 100`, "in in 1"},
		{"a root that does not hold it", `one.disconnect(); one = watch(far, { root: box })`, "far out 0"},
		{"a margin of what scrolls", `one.disconnect(); box.scrollTop = 0; one = watch(document.getElementById("in"), { scrollMargin: "75px" })`, "in in 0.5"},
	})
}

//nolint:lll // a script is one line of its table
func TestAnIntersectionObserverFollowsThePage(t *testing.T) {
	run(t, watching).walks([]step{
		{"in view", `var one = watch(box)`, "box in 1"},
		{"hidden", `box.style.display = "none"`, "box out 0"},
		{"shown", `box.style.display = ""`, "box in 1"},
		{"taken out", `window.held = box; held.remove()`, "box out 0"},
		{"put back", `document.body.prepend(held)`, "box in 1"},
		{"pushed away", `held.style.marginTop = "900px"`, "box out 0"},
		{"of no size in view", `held.style.cssText = "margin: 0; height: 0"`, "box in 1"},
		{"never in the page", `one.disconnect(); one = watch(Object.assign(document.createElement("p"), { id: "new" }))`, "new out 0"},
	})
}

//nolint:lll // a script is one line of its table
func TestAFixedElementIsNotClippedByWhatScrollsAroundIt(t *testing.T) {
	run(t, watching).walks([]step{
		{"fixed", `document.getElementById("in").style.cssText = "position: fixed; top: 300px; margin: 0"; var one = watch(document.getElementById("in"))`, "in in 1"},
		{"absolute, the box not placed", `one.disconnect(); document.getElementById("in").style.position = "absolute"; one = watch(document.getElementById("in"))`, "in in 1"},
		{"absolute, in a box that is", `box.style.position = "relative"`, "in out 0"},
	})
}

//nolint:lll // a script is one line of its table
func TestAnIntersectionEntrySaysWhereEverythingIs(t *testing.T) {
	s := run(t, watching)
	s.tells(`scrollTo(0, 550)`)
	got := s.tells(`new IntersectionObserver(([e], by) => told.push([place(e.boundingClientRect), place(e.intersectionRect),
		place(e.rootBounds), e.target === far, e.time > 0, e.isVisible, e instanceof IntersectionObserverEntry,
		e.boundingClientRect instanceof DOMRectReadOnly, by.takeRecords().length].join("|")), { rootMargin: "10px" }).observe(far)`)
	const want = "0 550 100 650|0 550 100 610|-10 -10 810 610|true|true|false|true|true|0"
	if got != want {
		t.Errorf("the entry says %q, want %q", got, want)
	}
}

//nolint:lll // a script is one line of its table
func TestAnIntersectionObserverReadsItsOptions(t *testing.T) {
	s := run(t, watching)
	const refused = `((options) => { try { new IntersectionObserver(() => {}, options); return "taken" } catch (e) { return e.name } })`
	for _, c := range []struct{ name, script, want string }{
		{"by default", `(o => [o.root, o.rootMargin, o.scrollMargin, o.thresholds, o.delay, o.trackVisibility].join("|"))(new IntersectionObserver(() => {}))`, "|0px 0px 0px 0px|0px 0px 0px 0px|0|0|false"},
		{"given", `(o => [o.root === box, o.rootMargin, o.thresholds].join("|"))(new IntersectionObserver(() => {}, { root: box, rootMargin: "10% 20px", threshold: [1, 0.5] }))`, "true|10% 20px 10% 20px|0.5,1"},
		{"units", `new IntersectionObserver(() => {}, { rootMargin: "10cm" }).rootMargin`, "377px 377px 377px 377px"},
		{"thresholds are frozen", `Object.isFrozen(new IntersectionObserver(() => {}).thresholds)`, "true"},
		{"a margin of em", refused + `({ rootMargin: "2em" })`, "SyntaxError"},
		{"a margin of no unit", refused + `({ rootMargin: "1" })`, "SyntaxError"},
		{"five margins", refused + `({ rootMargin: "1px 1px 1px 1px 1px" })`, "SyntaxError"},
		{"a threshold over 1", refused + `({ threshold: [1.1] })`, "RangeError"},
		{"a threshold that is no number", refused + `({ threshold: ["foo"] })`, "TypeError"},
		{"a root that is no element", refused + `({ root: {} })`, "TypeError"},
		{"a target that is no element", `(() => { try { new IntersectionObserver(() => {}).observe("foo") } catch (e) { return e.name } })()`, "TypeError"},
		{"a box there is not", `(() => { try { new ResizeObserver(() => {}).observe(box, { box: "x" }) } catch (e) { return e.name } })()`, "TypeError"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAResizeObserverTellsEachSize(t *testing.T) {
	run(t, watching).walks([]step{
		{"at first", `var one = size(far)`, "far 0 0 100 100"},
		{"at rest", ``, ""},
		{"moved", `far.style.marginTop = "20px"`, ""},
		{"scrolled", `scrollTo(0, 50)`, ""},
		{"turned", `far.style.transform = "scale(2)"`, ""},
		{"wider", `far.style.width = "120.5px"`, "far 0 0 120.5 100"},
		{"a padding, its content as it was", `far.style.padding = "3px 5px"`, ""},
		{"with it", `far.style.height = "50px"`, "far 5 3 120.5 50"},
		{"hidden", `far.style.display = "none"`, "far 0 0 0 0"},
		{"shown", `far.style.display = ""`, "far 5 3 120.5 50"},
		{"let go", `one.unobserve(far); far.style.width = "10px"`, ""},
		{"by its border box", `one = size(far, { box: "border-box" })`, "far 5 3 10 50"},
		{"which a padding changes", `far.style.padding = "0"`, "far 0 0 10 50"},
	})
}

//nolint:lll // a script is one line of its table
func TestAResizeObserverMayResizeWhatItWatches(t *testing.T) {
	s := run(t, watching+`<script>
		var errors = [];
		addEventListener("error", (e) => errors.push(e.message));
		var inner = document.getElementById("in");
	</script>`)
	first := s.tells(`new ResizeObserver(([e]) => { told.push("box " + e.contentRect.width); inner.style.width = e.contentRect.width / 2 + "px" }).observe(box);
		size(inner); 0`)
	if first != "box 100, in 0 0 50 50" {
		t.Errorf("at first they are told %q", first)
	}
	s.eval(`box.style.width = "80px"; 0`)
	s.rt.Frame()
	s.layout()
	s.rt.Frame()
	if got := s.eval(`told.splice(0).join(", ")`); got != "box 80, in 0 0 40 50" {
		t.Errorf("what a callback resized under its target is told %q in the same frame", got)
	}

	s.tells(`new ResizeObserver(() => { if (box.offsetHeight < 104) box.style.height = box.offsetHeight + 1 + "px" }).observe(box)`)
	if got := s.eval(`box.offsetHeight + " " + (errors[0] || "none")`); got != "103 ResizeObserver loop completed with undelivered notifications." {
		t.Errorf("a target that resizes itself is %q", got)
	}
}

//nolint:lll // a script is one line of its table
func TestTheSizesOfAResizeEntry(t *testing.T) {
	s := run(t, watching)
	s.eval(`box.style.cssText = "border: 2px solid; padding: 5px; writing-mode: vertical-rl; width: 60px; height: 40px; overflow: hidden"; 0`)
	got := s.tells(`new ResizeObserver(([e]) => told.push(["borderBoxSize", "contentBoxSize", "devicePixelContentBoxSize"].map((name) =>
		e[name][0].inlineSize + "x" + e[name][0].blockSize).join(" ") + " " + Object.isFrozen(e.borderBoxSize) + " " +
		(e instanceof ResizeObserverEntry) + " " + (e.borderBoxSize[0] instanceof ResizeObserverSize))).observe(box)`)
	if want := "54x74 40x60 40x60 true true true"; got != want {
		t.Errorf("the entry has %q, want %q", got, want)
	}
}

func TestAnInlineElementHasNoSizeToObserve(t *testing.T) {
	s := run(t, watching+`<span id="word">inline</span>`)
	s.walks([]step{
		{"inline", `size(word)`, "word 0 0 0 0"},
		{"block", `word.style.cssText = "display: block; width: 30px; height: 20px"`, "word 0 0 30 20"},
	})
}

func TestAnObserverLetsGoOfWhatNothingHolds(t *testing.T) {
	s := run(t, watching)
	s.tells(`var one = watch(far); (() => { for (let i = 0; i < 50; i++) one.observe(document.createElement("p")) })()`)
	if got := s.rt.Watched(); got != 51 {
		t.Fatalf("%d elements are watched, want 51", got)
	}
	s.frames("the elements nothing holds to be let go of", func() bool {
		s.eval(`new Array(1e6).fill(0).length`)
		s.rt.Sweep()
		return s.rt.Watched() == 1
	})
	if got := s.tells(`scrollTo(0, 600)`); got != "far in 1" {
		t.Errorf("the one of the page is told %q", got)
	}
}

//nolint:lll // a script is one line of its table
func TestWhatClipsOneWayLeavesTheOther(t *testing.T) {
	run(t, watching).walks([]step{
		{"beside what clips down", `box.style.cssText = "position: relative; overflow: visible clip"; document.getElementById("in").style.cssText = "position: absolute; margin: 0; left: 100%; top: 0"; var one = watch(document.getElementById("in"))`, "in in 1"},
		{"under it", `document.getElementById("in").style.top = "75px"`, ""},
		{"told of its half", `one.disconnect(); one = watch(document.getElementById("in"))`, "in in 0.5"},
		{"beside what clips across", `one.disconnect(); box.style.overflow = "clip visible"; document.getElementById("in").style.left = "150%"; one = watch(document.getElementById("in"))`, "in out 0"},
	})
}

func TestMarginsThatMeetLeaveALine(t *testing.T) {
	s := run(t, watching)
	got := s.tells(`for (let i = 0; i < 100; i++) {
		const rootMargin = -100 * (1 - i / 100) + "% 0px " + -100 * (i / 100) + "%";
		const seen = ([e]) => { if (!e.isIntersecting) told.push(rootMargin) };
		new IntersectionObserver(seen, { rootMargin }).observe(document.documentElement);
	}`)
	if got != "" {
		t.Errorf("the page is out of a root of no height at %s", got)
	}
	if got = s.tells(`watch(far, { rootMargin: "-60% 0px" })`); got != "far out 0" {
		t.Errorf("a root turned inside out tells %q", got)
	}
}

func TestAResizeObserverSeesAShadowTreeUnderItsHost(t *testing.T) {
	s := run(t, watching+`<script>
		var errors = [];
		addEventListener("error", (e) => errors.push(e.message));
	</script>`)
	got := s.tells(`new ResizeObserver(() => {
		const child = box.attachShadow({ mode: "open" }).appendChild(document.createElement("div"));
		child.id = "child";
		size(child);
	}).observe(box)`)
	if got != "child 0 0 0 0" {
		t.Errorf("what a callback puts in its target's shadow tree is told %q", got)
	}
	if said := s.eval(`errors.join()`); said != "" {
		t.Errorf("the page hears %q", said)
	}
}

// TestAStillPageIsLookedAtForNothing counts what a look allocates: the
// style of what clips a target costs its whole cascade, so it is asked
// once, until something is restyled.
func TestAStillPageIsLookedAtForNothing(t *testing.T) {
	s := run(t, watching+`<span id="word">inline</span>`)
	s.tells(`watch(document.getElementById("in")); size(box); size(word)`)
	const looks, most = 20, 10
	if made := testing.AllocsPerRun(looks, func() { s.rt.ViewMoved() }); made > most {
		t.Errorf("a look at a still page allocates %.0f times, want %d at most", made, most)
	}
}

// TestAFrameNeverAsksForTheWindow holds what a frame may read: the
// window's place comes from the system, which takes its time to answer.
func TestAFrameNeverAsksForTheWindow(t *testing.T) {
	asked, ratio := 0, float32(1)
	s := &scripted{t: t, answers: map[string]dom.Response{}}
	s.start(watching+`<script>
		size(box);
		const sharp = matchMedia("(min-resolution: 2dppx)");
		sharp.onchange = (e) => told.push("sharp " + e.matches);
		new ResizeObserver(([e]) => told.push("pixels " + e.devicePixelContentBoxSize[0].inlineSize))
			.observe(box, { box: "device-pixel-content-box" });
	</script>`, dom.Host{
		Window: func() dom.Window {
			asked++
			return dom.Window{Width: 900, Height: 700}
		},
		Ratio: func() float32 { return ratio },
	})
	s.tells(``)

	ratio = 2
	if !s.rt.ViewMoved() {
		t.Error("a sharper window is no move of the view")
	}
	if got := s.tells(``); got != "sharp true, pixels 200" {
		t.Errorf("a sharper window tells %q", got)
	}

	if asked != 0 {
		t.Errorf("the frames asked for the window %d times", asked)
	}
}
