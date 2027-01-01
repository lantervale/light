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

// trying is a page's script that tries to have a text of its own run whenever something of its own is called.
const trying = `<!DOCTYPE html><p id="out"></p><button id="b"></button><script>
	const real = window.eval, own = window.Function, told = [], called = new Set(), apply = Reflect.apply;
	let busy = false;
	const tries = (where) => {
		if (busy) return;
		busy = true;
		try { real("told[told.length] = 'GOT IN'"); } catch (e) {}
		try { own("told[told.length] = 'GOT IN'")(); } catch (e) {}
		called.add(where);
		busy = false;
	};
	const wraps = (at, key) => {
		const was = at[key];
		Object.defineProperty(at, key, { configurable: true, writable: true, value: function (...given) {
			tries(key);
			return apply(was, this, given);
		} });
	};
	const seen = (at, key) => Object.defineProperty(at, key, { configurable: true, get() { tries(key); } });
	const click = (code) => {
		const button = document.getElementById("b");
		button.setAttribute("onclick", code);
		button.click();
	};
	</script>`

// waysIn are what a page may put in the place of what light, or the engine for it, may call.
var waysIn = map[string]string{
	"nothing of its own":              ``,
	"Function and eval":               `window.Function = (...given) => { tries("F"); return own(...given); }; window.eval = (text) => { tries("e"); return real(text); };`,
	"a let of light's own name":       `</script><script>let __lightShuts = () => tries("shuts"), __light = __lightShuts;`,
	"a name it locks":                 `for (const name of ["__lightShuts", "__light", "$_x"]) Object.defineProperty(window, name, { value: () => tries(name) });`,
	"Set.prototype.has":               `wraps(Set.prototype, "has");`,
	"Map.prototype.get":               `wraps(Map.prototype, "get"); wraps(WeakMap.prototype, "get");`,
	"the iterator of arrays":          `wraps(Array.prototype, Symbol.iterator);`,
	"an index of arrays":              `Object.defineProperty(Array.prototype, "1", { configurable: true, set() { tries("set 1"); }, get() { tries("get 1"); } });`,
	"Object.keys and defineProperty":  `const defines = Object.defineProperty; wraps(Object, "keys"); wraps(Object, "defineProperty");`,
	"Function.prototype":              `wraps(Function.prototype, "call"); wraps(Function.prototype, "apply"); wraps(Function.prototype, "toString"); seen(Function.prototype, "name");`,
	"Function.prototype.constructor":  `seen(Function.prototype, "constructor"); seen(Function.prototype, Symbol.species);`,
	"String.prototype":                `for (const key of ["toString", "valueOf", "replace", "split", "trim"]) wraps(String.prototype, key); seen(String.prototype, Symbol.toPrimitive);`,
	"Object.prototype":                `for (const key of ["value", "toString", "then", "code", "error"]) Object.defineProperty(Object.prototype, key, { configurable: true, get() { tries(key); }, set() { tries(key); } });`,
	"the proto of Function.prototype": `Object.setPrototypeOf(Function.prototype, new Proxy(Object.prototype, { get(to, key) { tries("trap"); return Reflect.get(to, key); }, has(to, key) { tries("has"); return key in to; } }));`,
	"the stack of an error":           `Error.prepareStackTrace = () => { tries("prepare"); return "x"; }; seen(Error, "stackTraceLimit");`,
	"onerror":                         `window.onerror = () => { tries("onerror"); return true; }; addEventListener("error", () => tries("error"));`,
}

// Between the moment the engine lets one text through and the text that light means, nothing of the page's runs;
// nor is what was let through left for the page where that text is no code.
func TestNoWayOfAPageHasItsTextRunByLight(t *testing.T) {
	for name, way := range waysIn {
		t.Run(name, func(t *testing.T) {
			s := underPolicy(t, trying+`<script>`+way+`</script>`)

			for _, line := range []string{
				`click("1")`,
				`click("this is no code")`,
				`tries("after")`,
				`1 + 1`,
				`this is no code`,
				`tries("after a line that is no code")`,
				`throw new Error("x")`,
				`tries("at the end")`,
			} {
				_, _ = s.session().scripts.rt.Evaluate(line)
			}
			got, err := s.session().scripts.rt.Evaluate(`[told.length, called.size > 0].join()`)

			if err != nil || got != `"0,true"` {
				t.Errorf("texts of the page's that ran, and whether it tried: %s %v", got, err)
			}
		})
	}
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

// As Chrome 159: a policy in a <meta> holds from there on, and what a script before it left behind too.
func TestAPolicyInTheHeadHoldsTextFromThereOn(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!DOCTYPE html><html><head><script>
			const told = [], tries = (where) => {
				try { told.push(where + " " + eval("'runs'")); } catch (e) { told.push(where + " " + e.name); }
			};
			tries("before");
			setTimeout(() => {
				tries("later");
				told.push("timer " + setTimeout("1", 0));
				document.getElementById("out").textContent = told.join(", ");
			}, 20);
			</script><meta http-equiv="Content-Security-Policy" content="script-src 'unsafe-inline'"><script>
			tries("after");
			</script></head><body><p id="out"></p>`))
	}))
	t.Cleanup(server.Close)
	s := show(t)
	s.visit(server.URL + "/")
	s.until("the page told", func() bool { return s.pageText("out") != "" })

	equal(t, "the page told", strings.Split(s.pageText("out"), ", "),
		[]string{"before runs", "after EvalError", "later EvalError", "timer 0"})
}
