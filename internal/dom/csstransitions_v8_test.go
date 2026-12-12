//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

const transitions = `<!DOCTYPE html><style>
	#d { width: 0px; height: 10px; transition: width 100s linear }
	#d.wide { width: 200px }
</style><body><div id="d"></div>`

func TestATransitionIsListedAndSeekedAsACSSTransition(t *testing.T) {
	s := run(t, transitions)
	s.layout()
	s.eval(`document.getElementById("d").className = "wide"`)
	s.layout()

	listed := s.eval(`(() => { const d = document.getElementById("d");
		const [transition] = document.getAnimations();
		transition.currentTime = 25000; window.transition = transition;
		return [d.getAnimations().length, transition instanceof CSSTransition, transition instanceof Animation,
			transition.transitionProperty, transition.effect.target === d, transition.currentTime,
			d.getAnimations()[0] === transition].join() })()`)
	s.layout()
	quarter := s.eval(widthOfD)

	if want := "1,true,true,width,true,25000,true"; listed != want {
		t.Errorf("a transition listed:\n got %s\nwant %s", listed, want)
	}
	if quarter != "50" {
		t.Errorf("a quarter of the way is %s wide, want 50", quarter)
	}
	s.quiet()
}
