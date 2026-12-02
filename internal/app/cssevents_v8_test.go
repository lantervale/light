//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // drives the Screen through its unexported parts

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// eventsSite is a page whose box transitions and animates once its
// scripts run, its title the CSS events it heard, sorted.
func eventsSite(t *testing.T) *httptest.Server {
	t.Helper()
	page := `<title>none</title><style>
		#box { width: 10px; height: 10px; transition: width 0.05s }
		#box.wide { width: 40px }
		#spin.on { animation: spin 0.05s }
		@keyframes spin { from { opacity: 0 } }
	</style><div id="box"></div><div id="spin"></div><script>
		const heard = [];
		const tell = (e) => {
			const what = e.propertyName || e.animationName;
			heard.push(e.type + ":" + what + ":" + (e instanceof TransitionEvent || e instanceof AnimationEvent));
			document.title = heard.slice().sort().join(" ");
		};
		for (const type of ["transitionrun", "transitionstart", "transitionend", "animationstart", "animationend"]) {
			document.addEventListener(type, tell);
		}
		requestAnimationFrame(() => {
			document.getElementById("box").className = "wide";
			document.getElementById("spin").className = "on";
		});
	</script>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(page))
	}))
	t.Cleanup(srv.Close)

	return srv
}

func TestAPageHearsItsTransitionsAndAnimations(t *testing.T) {
	srv := eventsSite(t)
	s := show(t)
	s.visit(srv.URL + "/")
	want := "animationend:spin:true animationstart:spin:true " +
		"transitionend:width:true transitionrun:width:true transitionstart:width:true"

	s.until("the page heard its CSS events", func() bool {
		time.Sleep(2 * time.Millisecond)
		return s.title(srv.URL+"/") == want
	})
}
