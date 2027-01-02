//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"
)

const grows = `<!DOCTYPE html><style>#d { width: 80px; height: 10px }</style><body><div id="d"></div>`

const widthOfD = `document.getElementById("d").getBoundingClientRect().width`

func TestAnAnimationAScriptPausesShowsWhereItsTimeIs(t *testing.T) {
	s := run(t, grows)
	state := s.eval(`(() => { const d = document.getElementById("d");
		const fade = d.animate([{ width: "0px" }, { width: "200px" }], { duration: 100000, fill: "forwards" });
		fade.pause(); fade.currentTime = 25000; window.fade = fade;
		const timing = fade.effect.getComputedTiming();
		return [fade.playState, fade.currentTime, timing.progress, timing.activeDuration, timing.fill,
			d.getAnimations().length, document.getAnimations()[0] === fade, fade instanceof Animation,
			fade.effect instanceof KeyframeEffect, fade.effect.target === d].join() })()`)
	s.layout()
	quarter := s.eval(widthOfD)

	s.eval(`fade.cancel()`)
	s.layout()
	cancelled := s.eval(widthOfD)
	after := s.eval(`[fade.playState, fade.currentTime, document.getElementById("d").getAnimations().length].join()`)

	if want := "paused,25000,0.25,100000,forwards,1,true,true,true,true"; state != want {
		t.Errorf("a paused animation:\n got %s\nwant %s", state, want)
	}
	if quarter != "50" {
		t.Errorf("a quarter of the way is %s wide, want 50", quarter)
	}
	if cancelled != "80" {
		t.Errorf("cancelled, the element is %s wide, want its own 80", cancelled)
	}
	if want := "idle,,0"; after != want {
		t.Errorf("a cancelled animation: got %s, want %s", after, want)
	}
	s.quiet()
}

func TestAnAnimationsKeyframesAreReadAsScriptsWriteThem(t *testing.T) {
	s := run(t, grows)
	got := s.eval(`(() => { const d = document.getElementById("d"),
		thrown = (run) => { try { run(); return "none" } catch (e) { return e.name } };
		const frames = new KeyframeEffect(d, { opacity: [0, 0.5, 1], marginLeft: "4px" }).getKeyframes();
		return [frames.length, frames.map((f) => f.computedOffset).join(" "), frames[1].opacity, frames[2].marginLeft,
			frames[0].composite, thrown(() => d.animate([{ opacity: 0, offset: 0.8 }, { opacity: 1, offset: 0.2 }])),
			thrown(() => d.animate({ opacity: [0, 1] }, { duration: -1 })),
			thrown(() => d.animate({ opacity: [0, 1] }, { easing: "wobbly" })),
			new KeyframeEffect(d, null, 2000).getTiming().duration].join() })()`)

	if want := "3,0 0.5 1,0.5,4px,auto,TypeError,TypeError,TypeError,2000"; got != want {
		t.Errorf("keyframes and timing:\n got %s\nwant %s", got, want)
	}
	s.quiet()
}

func TestAnAnimationFinishesAndTellsOfIt(t *testing.T) {
	s := run(t, grows)
	s.eval(`(() => { const d = document.getElementById("d");
		const fade = d.animate({ width: ["0px", "100px"] }, { duration: 1000, fill: "forwards" });
		window.seen = []; fade.onfinish = (e) => seen.push("onfinish " + e.currentTime);
		fade.finished.then(() => seen.push("finished " + fade.playState)); fade.finish() })()`)
	s.frames("the finish told", func() bool { return s.eval(`seen.length`) == "2" })
	s.layout()
	filled := s.eval(widthOfD)

	if got, want := s.eval(`seen.sort().join()`), "finished finished,onfinish 1000"; got != want {
		t.Errorf("told %s, want %s", got, want)
	}
	if filled != "100" {
		t.Errorf("filled forwards, the element is %s wide, want 100", filled)
	}
	s.quiet()
}

// As Chrome 159: a list of animations is of the page as the script left it.
func TestATransitionJustBegunIsListed(t *testing.T) {
	s := run(t, `<!DOCTYPE html><style>
		#d { transition: opacity 100s, color 50s 1s; color: black; }
		#d.on { opacity: 0.5; color: red; }
		#d.none { transition: none; }
		</style><body><div id="d">text</div>`)
	got := s.eval(`(() => {
		const d = document.getElementById("d"), names = (of) => of.getAnimations().map((a) => a.transitionProperty).join(" ");
		const before = names(d);
		d.className = "on";
		const begun = names(d), first = d.getAnimations()[0];
		d.className = "on none";
		const stopped = names(d);
		d.className = "";
		return [before, begun, names(document), stopped, first instanceof CSSTransition].join();
	})()`)
	if want := ",color opacity,color opacity,,true"; got != want {
		t.Errorf("the transitions listed:\n got %s\nwant %s", got, want)
	}
	s.quiet()
}

const keyframed = `<!DOCTYPE html><style>
	@keyframes a { from { opacity: 0 } to { opacity: 1 } }
	@keyframes b { to { margin-left: 50px } }
	#d { animation: a 100s 2s linear 3 alternate both, missing 5s, b 50s; }
	</style><body><div id="d">d</div><script>
	const d = document.getElementById("d");
	const names = (of) => of.getAnimations().map((each) => each.animationName).join(" ");
	</script>`

// What each says is Chrome 159's.

func TestTheAnimationsOfKeyframesAreListed(t *testing.T) {
	s := run(t, keyframed)
	got := s.eval(`(() => {
		const [a] = d.getAnimations(), timing = a.effect.getTiming();
		return [names(d), names(document), a instanceof CSSAnimation, a === d.getAnimations()[0], a.playState,
			timing.delay, timing.duration, timing.iterations, timing.direction, timing.fill, timing.easing,
			a.effect.getComputedTiming().endTime, a.effect.target === d, a.effect instanceof KeyframeEffect].join();
	})()`)

	if want := "a b,a b,true,true,running,2000,100000,3,alternate,both,linear,302000,true,true"; got != want {
		t.Errorf("the animations listed:\n got %s\nwant %s", got, want)
	}
	s.quiet()
}

func TestAScriptMovesAnAnimationOfKeyframes(t *testing.T) {
	s := run(t, keyframed)
	got := s.eval(`(() => {
		const a = d.getAnimations()[0], told = [], opacity = () => getComputedStyle(d).opacity;
		a.pause();
		told.push(a.playState, getComputedStyle(d).animationPlayState);
		a.currentTime = 52000;
		told.push(a.currentTime, opacity());
		d.style.animationPlayState = "running";
		told.push(a.playState);
		d.style.animationDuration = "50s, 1s, 50s";
		told.push(a.effect.getTiming().duration, opacity());
		a.play();
		told.push(a.playState);
		a.finish();
		told.push(a.playState, opacity(), names(d));
		a.cancel();
		told.push(a.playState, opacity(), names(d));
		a.play();
		told.push(a.playState, names(d));
		return told.join();
	})()`)

	want := "paused,running, running, running,52000,0.5,paused,50000,1,running,finished,1,a b,idle,1,b,running,a b"
	if got != want {
		t.Errorf("the animation moved:\n got %s\nwant %s", got, want)
	}
	s.quiet()
}

func TestAnAnimationWhoseNameLeavesIsIdle(t *testing.T) {
	s := run(t, keyframed)
	got := s.eval(`(() => {
		const [a, b] = d.getAnimations();
		a.pause();
		d.style.animationName = "b";
		const left = [a.playState, names(d), b === d.getAnimations()[0]];
		d.style.display = "none";
		left.push(names(d), b.playState);
		d.style.display = "";
		left.push(b === d.getAnimations()[0]);
		return left.join();
	})()`)

	if want := "idle,b,true,,idle,false"; got != want {
		t.Errorf("once the name left:\n got %s\nwant %s", got, want)
	}
}

func TestASoughtTransitionStaysTheOneItWas(t *testing.T) {
	s := run(t, `<!DOCTYPE html><style>#d { transition: width 50s linear; width: 10px } #d.on { width: 20px }</style>
		<body><div id="d"></div>`)
	got := s.eval(`(() => {
		const d = document.getElementById("d");
		d.offsetWidth;
		d.className = "on";
		const [a] = d.getAnimations(), lost = [];
		for (let time = 100; time < 10000; time += 100) {
			a.currentTime = time;
			if (a.playState !== "running" || a !== d.getAnimations()[0]) lost.push(time);
		}
		return lost.join() || "none lost";
	})()`)

	if got != "none lost" {
		t.Errorf("sought to these it was another: %s", got)
	}
}

// A frame has the page restyled once for all the animations of @keyframes that a script moved, not once
// for each: each one moved changes a style.
func TestMovedAnimationsOfKeyframesHaveThePageRestyledOnceAFrame(t *testing.T) {
	s := run(t, `<!DOCTYPE html><style>
		@keyframes fade { to { opacity: 0.5 } }
		i { animation: fade 100s infinite; }
		</style><body>`+strings.Repeat("<i>i</i>", 100))
	s.layout()
	s.eval(`document.getAnimations().forEach((each) => { each.currentTime = 100; })`)
	s.rt.Frame()

	restyled := s.rt.Asked("restyled")
	seeks := s.rt.Asked("seekAnimation")
	s.rt.Frame()

	if *seeks != 100 {
		t.Errorf("a frame moved %d animations, want 100", *seeks)
	}
	if *restyled != 1 {
		t.Errorf("a frame had the page restyled %d times for its animations, want once", *restyled)
	}
	s.quiet()
}
