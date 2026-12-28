//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// A page that loads its pictures ahead, as many do, waits for each before it
// shows the next.
func TestAPageLoadsItsPicturesAheadOfShowingThem(t *testing.T) {
	const square = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12"><rect width="24" height="12"/></svg>`
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<p id="heard"></p><script>
			const heard = document.getElementById("heard"), says = (text) => { heard.textContent += text + " "; };
			const ahead = (addresses) => {
				const [src, ...rest] = addresses;
				if (!src) return says("done");
				const img = new Image();
				img.onload = () => { says(src + ":" + img.naturalWidth + "x" + img.naturalHeight); ahead(rest); };
				img.onerror = () => { says(src + ":error"); ahead(rest); };
				img.src = src;
				says(img.complete);
			};
			ahead(["one.svg", "gone.svg", "two.svg"]);</script>`),
		"/one.svg": typed("image/svg+xml", square),
		"/two.svg": typed("image/svg+xml", square),
	})
	s := show(t)

	s.visit(srv.URL + "/")
	s.until("it loaded them all", func() bool { return strings.HasSuffix(s.pageText("heard"), "done ") })

	assert.Equal(t, "false one.svg:24x12 false gone.svg:error false two.svg:24x12 done ", s.pageText("heard"))
}

// loadsPictures is a page with a way to load a picture out of it, one that has
// come already, and one that comes when the test lets it.
func loadsPictures(t *testing.T) (*shown, func()) {
	t.Helper()
	const sized = `<svg xmlns="http://www.w3.org/2000/svg" width="W" height="12"><rect width="W" height="12"/></svg>`
	held := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		width, picture := strings.CutPrefix(r.URL.Path, "/wide-")
		if !picture {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<img id="there" src="/wide-24"><p id="heard"></p><script>
				const says = (text) => { document.getElementById("heard").textContent += text + " "; };
			</script>`))
			return
		}
		if width == "99" {
			<-held
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write([]byte(strings.ReplaceAll(sized, "W", width)))
	}))
	t.Cleanup(srv.Close)

	s := show(t)
	s.visit(srv.URL + "/")
	s.until("its picture came", func() bool { return s.within("", `there.naturalWidth`) == "24" })

	return s, sync.OnceFunc(func() { close(held) })
}

func TestAPictureThatHasComeAlreadyLoadsAfterTheScript(t *testing.T) {
	s, release := loadsPictures(t)
	defer release()

	s.within("", `(() => {
		const img = new Image();
		img.src = "/wide-24";
		says("script");
		img.onload = () => says("load " + img.naturalWidth);
		Promise.resolve().then(() => says("microtask"));
	})()`)
	s.until("it was told", func() bool { return strings.Contains(s.pageText("heard"), "load") })

	assert.Equal(t, "script microtask load 24 ", s.pageText("heard"))
}

func TestAnImageGivenAnotherSrcTellsOfTheLastAlone(t *testing.T) {
	s, release := loadsPictures(t)
	defer release()

	s.within("", `(() => {
		const img = window.changed = new Image();
		img.onload = () => says("load " + img.naturalWidth);
		img.onerror = () => says("error");
		img.src = "/wide-99";
		img.src = "/wide-36";
	})()`)
	s.until("the second was told", func() bool { return s.pageText("heard") != "" })
	release()
	s.until("the first came too", func() bool {
		width := s.within("", `(window.late ??= Object.assign(new Image(), { src: "/wide-99" })).naturalWidth`)
		return width == "99"
	})

	assert.Equal(t, "load 36 ", s.pageText("heard"))
	assert.Equal(t, "36", s.within("", `changed.naturalWidth`))
}
