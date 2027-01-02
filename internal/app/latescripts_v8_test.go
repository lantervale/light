//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"net/http"
	"testing"
	"time"
)

// heldBack answers as transport does, a path of held only once its channel is closed or its request left.
func heldBack(transport http.RoundTripper, held map[string]chan struct{}, left chan<- string) http.RoundTripper {
	return roundTrip(func(r *http.Request) (*http.Response, error) {
		until := held[r.URL.Path]
		if until == nil {
			return transport.RoundTrip(r)
		}

		select {
		case <-until:
			return transport.RoundTrip(r)
		case <-r.Context().Done():
			left <- r.URL.Path
			return nil, r.Context().Err()
		}
	})
}

// lateScripts is a page with scripts it does not wait for, and what each of them says.
func lateScripts() map[string]answer {
	says := func(name string) answer {
		return typed("text/javascript", `log.push("`+name+` " + document.readyState);`)
	}

	return map[string]answer{
		"site.test/": page(`<title>Late</title><script>window.log = [];
			document.addEventListener("DOMContentLoaded", () => log.push("ready"));
			addEventListener("load", () => log.push("load"));</script>
			<script defer src="/first.js"></script>
			<script defer src="/second.js"></script>
			<script defer src="/gone.js" onerror="log.push('gone')"></script>
			<script async src="/soon.js" onload="log.push('soon load')"></script>
			<script async src="/last.js"></script>
			<p id="p">text</p><script>log.push("inline " + document.readyState);</script>`),
		"site.test/first.js":  says("first"),
		"site.test/second.js": says("second"),
		"site.test/soon.js":   says("soon"),
		"site.test/last.js":   says("last"),
		"site.test/left":      page(`<title>Left</title><p>elsewhere</p><script>window.here = 1;</script>`),
	}
}

// As Chrome 159 (light#751): an async script runs as it came, one marked defer in its turn, the page is ready
// after those and loaded after all.
func TestAPageShowsBeforeTheScriptsItDoesNotWaitFor(t *testing.T) {
	_, transport := framingOf(t, lateScripts())
	held := map[string]chan struct{}{"/first.js": make(chan struct{}), "/soon.js": make(chan struct{}),
		"/last.js": make(chan struct{})}
	s := showWith(t, Options{Transport: heldBack(transport, held, make(chan string, 9)), Downloads: t.TempDir()})
	s.visit("https://site.test/")

	s.becomes("", `log.join()`, "inline loading")
	s.becomes("", `document.readyState + " " + (p.offsetHeight > 0)`, "interactive true")

	close(held["/soon.js"])
	s.becomes("", `log.join()`, "inline loading,soon interactive,soon load")

	close(held["/first.js"])
	s.becomes("", `log.slice(3).join()`, "first interactive,second interactive,gone,ready")

	close(held["/last.js"])
	s.becomes("", `log.slice(7).join()`, "last interactive,load")
}

func TestAPageThatIsLeftAsksForItsLateScriptsNoMore(t *testing.T) {
	_, transport := framingOf(t, lateScripts())
	held := map[string]chan struct{}{"/last.js": make(chan struct{})}
	left := make(chan string, 9)
	s := showWith(t, Options{Transport: heldBack(transport, held, left), Downloads: t.TempDir()})
	s.visit("https://site.test/")
	s.becomes("", `String(log.includes("ready"))`, "true")

	s.visit("https://site.test/left")
	s.becomes("", `document.title`, "Left")

	select {
	case path := <-left:
		equal(t, "the script let go", []string{path}, []string{"/last.js"})
	case <-time.After(10 * time.Second):
		t.Fatal("the page that was left still asks for its script")
	}
}
