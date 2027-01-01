//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// underPolicy shows a page whose policy lets its inline scripts run, and no text become code.
func underPolicy(t *testing.T, body string) *shown {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Security-Policy", "script-src 'unsafe-inline'")
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	s := show(t)
	s.visit(server.URL + "/")

	return s
}

// What light compiles of its own runs on, and nothing of the page's gets in through it.
func TestAPageTurnsNoTextIntoCodeThroughLightsOwnUses(t *testing.T) {
	s := underPolicy(t, `<!DOCTYPE html><p id="out"></p><button id="good" onclick="told.push('handler ran')"></button>
		<button id="bad" onclick="this is no code"></button><script>
		const real = window.eval, told = [], tries = (where) => {
			try { told.push(where + " " + real("'GOT IN'")); } catch (e) { told.push(where + " " + e.name); }
		};
		const own = window.Function;
		window.Function = function (...given) { tries("own Function"); return own(...given); };
		window.eval = new Proxy(real, { apply(to, self, given) { tries("own eval"); return to(...given); } });
		window.onerror = () => { tries("onerror"); return true; };
		document.getElementById("good").click();
		document.getElementById("bad").click();
		Object.defineProperty(document, "toString", { get() { tries("toString"); } });
		tries("after");
		setTimeout(() => { tries("later"); document.getElementById("out").textContent = told.join(", "); }, 20);
		</script>`)
	s.until("the page told", func() bool { return s.pageText("out") != "" })

	equal(t, "the page told", strings.Split(s.pageText("out"), ", "),
		[]string{"handler ran", "onerror EvalError", "after EvalError", "later EvalError"})
}
