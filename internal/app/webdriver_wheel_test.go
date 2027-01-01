package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"fmt"
	"testing"

	"github.com/lantervale/light/pkg/webdriver"
)

func TestATurnOfTheWheelGlidesWhereWebDriversScrollsAtOnce(t *testing.T) {
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<body style="margin: 0"><div style="height: 5000px"></div>`),
	})
	d := drive(t)
	d.begin("{}")
	d.open(srv.URL + "/")
	d.frame()
	page := d.session().pages[srv.URL+"/"].Doc
	at := func() float32 { return page.Scroll(page.HTML()).Y }
	turn := func(notches int) (float32, float32) {
		d.ok("POST", "/{s}/light/wheel", fmt.Sprintf(`{"x":20,"y":20,"notches":%d}`, notches))
		begun := at()
		for range glide {
			d.frame()
		}

		return begun, at()
	}

	begun, notch := turn(1)
	if notch <= 0 || begun >= notch {
		t.Fatalf("a notch has the page at %v as it is answered and at %v in the end: it does not glide", begun, notch)
	}
	if _, ended := turn(2); !near(ended, 3*notch) {
		t.Errorf("two notches more have it at %v, want %v", ended, 3*notch)
	}
	if _, ended := turn(-3); !near(ended, 0) {
		t.Errorf("three notches up have it at %v, want its top", ended)
	}
	d.fails(webdriver.MoveTargetOutOfBounds, "POST", "/{s}/light/wheel", `{"x":-5,"y":20,"notches":1}`)
}
