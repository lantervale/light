//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestAPageHearsOfItsRejectionsAsInChrome has the answers of Chrome 159: the reason, whether the event has
// the promise, then cancelable, bubbles and isTrusted.
func TestAPageHearsOfItsRejectionsAsInChrome(t *testing.T) {
	for name, c := range map[string]struct{ script, want string }{
		"plain": {
			`last = Promise.reject(new Error("a"))`,
			"unhandledrejection(a true ctrue bfalse ttrue)",
		},
		"a value": {
			`last = Promise.reject(7)`,
			"unhandledrejection(7 true ctrue bfalse ttrue)",
		},
		"undefined": {
			`last = Promise.reject()`,
			"unhandledrejection(undefined true ctrue bfalse ttrue)",
		},
		"caught at once": {
			`last = Promise.reject(1); last.catch(() => {})`,
			"",
		},
		"caught in a microtask": {
			`last = Promise.reject(1);
				Promise.resolve().then(() => last.catch(() => said.push("caught")))`,
			"caught",
		},
		"caught in a timer": {
			`last = Promise.reject(1);
				setTimeout(() => last.catch(() => said.push("caught")), 0)`,
			"caught",
		},
		"caught later": {
			`last = Promise.reject(2);
				setTimeout(() => last.catch(() => said.push("caught")), 40)`,
			"unhandledrejection(2 true ctrue bfalse ttrue) caught rejectionhandled(2 true cfalse bfalse ttrue)",
		},
		"async function": {
			`last = (async () => { throw new Error("b"); })()`,
			"unhandledrejection(b true ctrue bfalse ttrue)",
		},
		"two, in order": {
			`Promise.reject("x"); Promise.reject("y")`,
			"unhandledrejection(x false ctrue bfalse ttrue) unhandledrejection(y false ctrue bfalse ttrue)",
		},
		"a chain": {
			`last = Promise.reject("c").then(() => {})`,
			"unhandledrejection(c true ctrue bfalse ttrue)",
		},
		"rejected in a timer": {
			`setTimeout(() => { last = Promise.reject("d"); said.push("T1"); }, 5);
				setTimeout(() => said.push("T2"), 5)`,
			"T1 T2 unhandledrejection(d true ctrue bfalse ttrue)",
		},
		"a listener that rejects": {
			`addEventListener("unhandledrejection", () => Promise.reject("again"), { once: true });
				Promise.reject("first")`,
			"unhandledrejection(first false ctrue bfalse ttrue) unhandledrejection(again false ctrue bfalse ttrue)",
		},
		"handled in the listener": {
			`last = Promise.reject("h"); addEventListener("unhandledrejection",
				(event) => event.promise.catch(() => said.push("caught")), { once: true })`,
			"unhandledrejection(h true ctrue bfalse ttrue) caught",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<script>
				const said = [];
				let last = null, over = false;
				const tell = (event) => {
					const { reason, promise, cancelable, bubbles, isTrusted } = event;
					const why = String(reason && reason.message || reason);
					const about = [why, promise === last, "c" + cancelable, "b" + bubbles, "t" + isTrusted];
					said.push(event.type + "(" + about.join(" ") + ")");
				};
				addEventListener("unhandledrejection", tell);
				addEventListener("rejectionhandled", tell);
				setTimeout(() => { over = true; }, 90);
			</script>`)

			s.eval(`(() => { ` + c.script + ` })(); 0`)
			s.until(`over`)

			assert.Equal(t, c.want, s.eval(`said.join(" ")`))
		})
	}
}

// until gives the page its frames until the expression is true.
func (s *scripted) until(expression string) {
	s.t.Helper()
	for s.eval(expression) != "true" {
		s.rt.Frame()
		s.layout()
		time.Sleep(time.Millisecond)
	}
}

func TestTheConsoleHearsOfARejectionUnlessThePageTakesIt(t *testing.T) {
	const lost = "error: Uncaught (in promise) Error: lost"
	for name, c := range map[string]struct{ script, want string }{
		"no listener":        {``, lost},
		"a listener":         {`addEventListener("unhandledrejection", () => {})`, lost},
		"one that prevents":  {`addEventListener("unhandledrejection", (event) => event.preventDefault())`, ""},
		"a handler of false": {`onunhandledrejection = () => false`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<script>
				let over = false;
				`+c.script+`;
				Promise.reject(new Error("lost"));
				setTimeout(() => { over = true; }, 20);
			</script>`)

			s.until(`over`)

			assert.Equal(t, c.want, s.said())
		})
	}
}

func TestARejectionEventIsMadeAsInChrome(t *testing.T) {
	s := run(t, ``)

	for script, want := range map[string]string{
		`PromiseRejectionEvent.length`: "2",
		`new PromiseRejectionEvent("x", { promise: Promise.resolve(1), reason: 3 }).reason`:              "3",
		`new PromiseRejectionEvent("x", { promise: Promise.resolve(1) }).cancelable`:                     "false",
		`(() => { try { new PromiseRejectionEvent("x"); } catch (error) { return error.name; } })()`:     "TypeError",
		`(() => { try { new PromiseRejectionEvent("x", {}); } catch (error) { return error.name; } })()`: "TypeError",
		`["onunhandledrejection" in window, "onrejectionhandled" in window].join()`:                      "true,true",
		`"onrejectionhandled" in document.body`:                                                          "true",
	} {
		assert.Equal(t, want, s.eval(script), script)
	}
}
