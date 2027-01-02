package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/lantervale/ember/world"
)

// justBefore is a system that runs just before the driver's: once the page at address waits for its picture it lets
// the picture go, and goes on when it has come, so that no frame has laid it out as the driver looks.
type justBefore struct {
	shown   *shown
	address string
	letGo   func()
}

func (j *justBefore) Update(world.Frame) {
	page := j.shown.session().pages[j.address]
	if page == nil || page.Doc == nil || !page.PicturesLoading() {
		return
	}

	j.letGo()
	for began := time.Now(); page.PicturesLoading() && time.Since(began) < waitAtMost; {
		time.Sleep(time.Millisecond)
	}
}

// asAnswered is a system that runs just after the driver's: wide is how wide the picture of the page at address is
// laid out in the frame in which the driver answers.
type asAnswered struct {
	shown   *shown
	driver  *Driver
	address string
	wide    float32
}

func (a *asAnswered) Update(world.Frame) {
	page := a.shown.session().pages[a.address]
	if a.wide != 0 || a.driver.current != nil || page == nil || page.Doc == nil {
		return
	}

	box, _ := page.Doc.BoxOf(page.Doc.ByID("pic"))
	a.wide = box.W
}

func TestANavigationEndsOnceAPictureThatCameBetweenTwoFramesIsLaidOut(t *testing.T) {
	pic := picture(t, 30, 20)
	held := make(chan struct{})
	letGo := sync.OnceFunc(func() { close(held) })
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/pic.png" {
			<-held
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pic)

			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<body style="margin: 0"><img id="pic" src="/pic.png">`))
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(letGo)
	s := showWith(t, Options{Downloads: t.TempDir()})
	s.world.AddSystems(&justBefore{shown: s, address: srv.URL + "/", letGo: letGo})
	driver, err := Drive(context.Background(), s.Profile, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = driver.Close() })
	answered := &asAnswered{shown: s, driver: driver, address: srv.URL + "/"}
	s.world.AddSystems(driver, answered)
	d := &driven{shown: s, driver: driver}

	d.begin("{}")
	d.open(srv.URL + "/")

	if answered.wide != 30 {
		t.Fatalf("Navigate To answered with the picture laid out %v wide, want 30", answered.wide)
	}
}
