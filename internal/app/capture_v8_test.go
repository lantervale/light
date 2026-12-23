//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the pointer is moved in the screen's window and heard in its page

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
)

// A slider listens to its own thumb and captures the pointer, so that it
// follows it anywhere: over the page, over light's header, in a frame.
const slider = `<body style="margin: 0"><div id="thumb" style="width: 40px; height: 40px">t</div>
	<p id="apart" style="margin: 100px 0 0; height: 40px">apart</p><script>
	var seen = [];
	const thumb = document.getElementById("thumb");
	thumb.onpointerdown = (e) => thumb.setPointerCapture(e.pointerId);
	for (const type of ["gotpointercapture", "pointermove", "pointerup", "lostpointercapture"]) {
		thumb.addEventListener(type, () => seen.push(type));
	}</script>`

func TestASliderThatCapturesThePointerFollowsItOffTheSlider(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", slider)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })

	s.pressAt(s.inPage("thumb"))
	s.pointerHeard()

	s.moveTo(s.inPage("apart"))
	if got := s.pointerHeard(); got != `"gotpointercapture,pointermove"` {
		t.Errorf("dragged over the page, the slider heard %s", got)
	}

	s.moveTo(geom.V2(400, 5))
	if got := s.pointerHeard(); got != `"pointermove"` {
		t.Errorf("dragged over the header, the slider heard %s", got)
	}

	s.release()
	if got := s.pointerHeard(); got != `"pointerup,lostpointercapture"` {
		t.Errorf("let go over the header, the slider heard %s", got)
	}

	s.moveTo(s.inPage("apart"))
	if got := s.pointerHeard(); got != `""` {
		t.Errorf("once let go, the slider heard %s", got)
	}
}

func TestASliderInAFrameFollowsThePointerOverThePageRoundIt(t *testing.T) {
	const page = `<body style="margin: 0"><iframe id="f" src="/in" width="200" height="60" style="border: 0"></iframe>
		<p id="round" style="height: 60px">round</p><script>var seen = [];
		addEventListener("pointermove", () => seen.push("the page's"));</script>`
	inside := strings.Replace(slider, `var seen = [];`, `const seen = parent.seen;`, 1)
	srv, _ := answers(t, map[string]answer{
		"/":   typed("text/html", page),
		"/in": typed("text/html", inside),
	})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the frame is there", func() bool {
		return s.session().scripts != nil && s.pageSays(`Boolean(f.contentDocument.getElementById("thumb"))`) == "true"
	})

	corner := s.inPage("f").Sub(geom.V2(100, 30))
	s.pressAt(corner.Add(geom.V2(20, 20)))
	s.pointerHeard()

	s.moveTo(s.inPage("round"))
	if got := s.pointerHeard(); got != `"gotpointercapture,pointermove"` {
		t.Errorf("dragged off the frame, they heard %s", got)
	}
}
