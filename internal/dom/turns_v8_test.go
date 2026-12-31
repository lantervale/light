//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/dom"
)

// TestPromisesRunAfterEachCallbackAsInChrome has the answers of Chrome 159: a callback says a capital,
// and what its promise does the small one. Those of an event that a script sends wait for that script.
func TestPromisesRunAfterEachCallbackAsInChrome(t *testing.T) {
	for name, c := range map[string]struct{ script, want string }{
		"timers": {
			`setTimeout(() => { say("A"); p("a"); }, 20); setTimeout(() => { say("B"); p("b"); }, 20)`,
			"A a B b",
		},
		"a chain of promises": {
			`setTimeout(async () => { say("A"); await 0; say("a1"); await 0; say("a2"); }, 20);
				setTimeout(() => say("B"), 20)`,
			"A a1 a2 B",
		},
		"a timer cleared by a promise": {
			`let t; setTimeout(() => { say("A"); Promise.resolve().then(() => clearTimeout(t)); }, 20);
				t = setTimeout(() => say("B"), 20)`,
			"A",
		},
		"intervals": {
			`let n = 0; const i = setInterval(() => { say("I" + n); p("i" + n);
				if (++n === 2) clearInterval(i); }, 15); setTimeout(() => { say("T"); p("t"); }, 100)`,
			"I0 i0 I1 i1 T t",
		},
		"listeners of a script's event": {
			`on(target, "x", "A"); on(target, "x", "B");
				setTimeout(() => { target.dispatchEvent(new Event("x")); say("after"); p("t"); }, 5)`,
			"A B after a b t",
		},
		"listeners of click()": {
			`on(button, "click", "A"); on(button, "click", "B"); setTimeout(() => { button.click();
				say("after"); }, 5)`,
			"A B after a b",
		},
		"a message": {
			`const c = new MessageChannel(); on(c.port1, "message", "A"); on(c.port1, "message", "B");
				c.port1.start(); c.port2.postMessage(1); c.port2.postMessage(2)`,
			"A a B b A a B b",
		},
		"a message of the window": {
			`on(window, "message", "A"); on(window, "message", "B"); postMessage(1, "*")`,
			"A a B b",
		},
		"an event down and up": {
			`on(document.body, "toggle", "C", true); on(details, "toggle", "A"); on(details, "toggle", "B");
				details.open = true`,
			"C c A a B b",
		},
		"a picture": {
			`const i = new Image(); on(i, "error", "A"); on(i, "error", "B"); i.src = "data:image/png,none"`,
			"A a B b",
		},
		"stopped by a promise": {
			`const c = new MessageChannel(); c.port1.addEventListener("message", (e) => { say("A");
				Promise.resolve().then(() => e.stopImmediatePropagation()); }); on(c.port1, "message", "B");
				c.port1.start(); c.port2.postMessage(1)`,
			"A",
		},
		"removed by a promise": {
			`const c = new MessageChannel(); const b = () => say("B");
				c.port1.addEventListener("message", () => { say("A");
				Promise.resolve().then(() => c.port1.removeEventListener("message", b)); });
				c.port1.addEventListener("message", b); c.port1.start(); c.port2.postMessage(1)`,
			"A",
		},
		"one that throws": {
			`setTimeout(() => { p("a"); say("A"); throw 1; }, 20); setTimeout(() => say("B"), 20)`,
			"A a B",
		},
		"a mutation": {
			`new MutationObserver(() => { say("M"); p("m"); }).observe(button, { attributes: true });
				setTimeout(() => { button.title = "1"; say("A"); }, 20); setTimeout(() => { say("B"); }, 20)`,
			"A M m B",
		},
		"queueMicrotask": {
			`setTimeout(() => { queueMicrotask(() => { say("a"); queueMicrotask(() => say("a2")); });
				say("A"); }, 20); setTimeout(() => say("B"), 20)`,
			"A a a2 B",
		},
		"an abort": {
			`const a = new AbortController(); on(a.signal, "abort", "A"); on(a.signal, "abort", "B");
				setTimeout(() => { a.abort(); say("after"); }, 5)`,
			"A B after a b",
		},
		"a text dragged": {
			`const t = new DataTransfer(); t.setData("text/plain", "x"); for (const c of ["A", "B"])
				t.items[0].getAsString(() => { say(c); p(c.toLowerCase()); })`,
			"A a B b",
		},
		"a timeout signal": {
			`const s = AbortSignal.timeout(10); on(s, "abort", "A"); on(s, "abort", "B")`,
			"A a B b",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<button id="button"></button><details id="details">d</details><script>
				addEventListener("error", (event) => event.preventDefault());
				const log = [];
				const say = (what) => log.push(what);
				const p = (what) => Promise.resolve().then(() => say(what));
				const on = (from, type, what, down) => from.addEventListener(type, () => {
					say(what);
					p(what.toLowerCase());
				}, down);
				const target = new EventTarget();
				let over = false;
				setTimeout(() => { over = true; }, 160);
			</script>`)

			s.eval(`(() => { ` + c.script + ` })(); 0`)
			s.until(`over`)

			assert.Equal(t, c.want, s.eval(`log.join(" ")`))
		})
	}
}

// TestPromisesOfAFrameCallbackRunBeforeTheNext: by the standard.
func TestPromisesOfAFrameCallbackRunBeforeTheNext(t *testing.T) {
	s := run(t, `<script>
		const log = [];
		for (const name of ["A", "B"]) {
			requestAnimationFrame(async () => {
				log.push(name);
				await 0;
				log.push(name.toLowerCase());
			});
		}
	</script>`)

	s.rt.Frame()

	assert.Equal(t, "A a B b", s.eval(`log.join(" ")`))
}

// TestPromisesRunBetweenTheListenersThatLightCalls is of what comes to a page from outside its scripts,
// by the standard's rule for a callback.
func TestPromisesRunBetweenTheListenersThatLightCalls(t *testing.T) {
	for name, tell := range map[string]func(s *scripted){
		"another window's message": func(s *scripted) {
			s.rt.Message(dom.Posted{Text: `"hello"`}, "https://other.test", 1)
		},
		"another document's broadcast": func(s *scripted) {
			s.rt.Broadcast("news", "https://other.test", dom.Posted{Text: `"hello"`})
			s.rt.Frame()
		},
		"a form its reader sends": func(s *scripted) {
			s.page.Tree.Submit(s.byID("form"), s.byID("go"))
			s.rt.Frame()
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<form id="form"><button id="go">Go</button></form><script>
				const log = [];
				const channel = new BroadcastChannel("news");
				const hears = [[window, "message"], [channel, "message"], [form, "submit"]];
				for (const [target, type] of hears) {
					for (const name of ["A", "B"]) {
						target.addEventListener(type, async (event) => {
							event.preventDefault();
							log.push(name);
							await 0;
							log.push(name.toLowerCase());
						});
					}
				}
			</script>`)

			tell(s)

			assert.Equal(t, "A a B b", s.eval(`log.join(" ")`))
		})
	}
}

func TestPromisesRunBetweenTheListenersOfThePagesOwnEvents(t *testing.T) {
	for _, event := range []string{"error", "DOMContentLoaded", "load"} {
		t.Run(event, func(t *testing.T) {
			s := run(t, `<script>
				const log = [];
				for (const name of ["A", "B"]) {
					addEventListener("`+event+`", async (event) => {
						event.preventDefault();
						log.push(name);
						await 0;
						log.push(name.toLowerCase());
					});
				}
			</script><script>throw new Error("of the page")</script>`)

			assert.Equal(t, "A a B b", s.eval(`log.join(" ")`))
		})
	}
}

// TestAStoppedScriptLeavesTheNextAsTheyWere: the engine stops a script that never ends without running what
// it has in a finally, light's own with it.
func TestAStoppedScriptLeavesTheNextAsTheyWere(t *testing.T) {
	for name, stopped := range map[string]string{
		"a timer":           `setTimeout(() => { for (;;) {} }, 0)`,
		"a script":          `</script><script>for (;;) {}</script><script>`,
		"an error listener": `onerror = () => { onerror = null; for (;;) {} }; setTimeout(() => { throw 1; }, 0)`,
		"a promise":         `setTimeout(() => { Promise.resolve().then(() => { for (;;) {} }); }, 0)`,
	} {
		t.Run(name, func(t *testing.T) {
			s := &scripted{t: t}
			s.start(`<script>const log = [];</script><script>`+stopped+`</script>`, dom.Host{Budget: shortBudget})
			s.frames("it is stopped", func() bool { return strings.Contains(s.said(), "stopped") })

			s.eval(`(() => {
				addEventListener("error", (event) => { event.preventDefault(); log.push("error"); });
				for (const name of ["A", "B"]) {
					setTimeout(async () => {
						log.push(name);
						await 0;
						log.push(name.toLowerCase());
					}, 0);
				}
				setTimeout(() => { throw 2; }, 0);
				const target = new EventTarget();
				for (const name of ["C", "D"]) {
					target.addEventListener("x", async () => {
						log.push(name);
						await 0;
						log.push(name.toLowerCase());
					});
				}
				target.dispatchEvent(new Event("x"));
			})(); 0`)
			s.until(`log.includes("error")`)

			assert.Equal(t, "C D c d A a B b error", s.eval(`log.join(" ")`))
		})
	}
}
