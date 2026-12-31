//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAHandlerRunsWhereItWasFirstSet has the order in which Chrome 159 runs an on… handler among the
// listeners.
func TestAHandlerRunsWhereItWasFirstSet(t *testing.T) {
	const page = `<body><p id="p"></p><p id="w" onclick="ran.push('written')"></p><script>
		const ran = [];
		const say = (name) => () => { ran.push(name); };
		const listen = (target, name, type = "click") => target.addEventListener(type, say(name));
		const told = () => ran.splice(0).join(" ");
		const click = (element) => { element.click(); return told(); };
		const send = (target, type) => { target.dispatchEvent(new Event(type)); return told(); };
	</script>`
	for name, c := range map[string]struct{ script, want string }{
		"between two": {`listen(p, "A"); p.onclick = say("H"); listen(p, "B"); return click(p)`, "A H B"},
		"set anew, at its place": {
			`listen(p, "A"); p.onclick = say("H"); listen(p, "B"); p.onclick = say("H2"); return click(p)`,
			"A H2 B",
		},
		"taken away and set again": {
			`listen(p, "A"); p.onclick = say("H"); listen(p, "B"); p.onclick = null; p.onclick = say("H2"); return click(p)`,
			"A B H2",
		},
		"written": {`listen(w, "A"); return click(w)`, "written A"},
		"written, then its attribute set": {
			`listen(w, "A"); w.setAttribute("onclick", "ran.push('anew')"); return click(w)`,
			"anew A",
		},
		"written, then its property set": {`listen(w, "A"); w.onclick = say("H"); return click(w)`, "H A"},
		"written, taken off and set again": {
			`listen(w, "A"); w.removeAttribute("onclick"); w.setAttribute("onclick", "ran.push('again')"); return click(w)`,
			"A again",
		},
		"its attribute set later": {
			`listen(p, "A"); p.setAttribute("onclick", "ran.push('H')"); listen(p, "B"); return click(p)`,
			"A H B",
		},
		"its attribute set by its namespace": {
			`listen(p, "A"); p.setAttributeNS(null, "onclick", "ran.push('H')"); listen(p, "B"); return click(p)`,
			"A H B",
		},
		"among those that capture": {
			`p.addEventListener("click", say("C"), true); p.onclick = say("H"); p.addEventListener("click", say("D"), true);
				return click(p)`,
			"C D H",
		},
		"stopped by one before": {
			`p.addEventListener("click", (e) => { ran.push("A"); e.stopImmediatePropagation(); }); p.onclick = say("H");
				return click(p)`,
			"A",
		},
		"set while the event is sent": {
			`p.addEventListener("click", () => { ran.push("A"); p.onclick = say("H"); }); return click(p) + "," + click(p)`,
			"A,A H",
		},
		"taken away by one before": {
			`p.addEventListener("click", () => { ran.push("A"); p.onclick = null; }); p.onclick = say("H"); return click(p)`,
			"A",
		},
		"changed by one before": {
			`p.addEventListener("click", () => { ran.push("A"); p.onclick = say("H2"); }); p.onclick = say("H");
				return click(p)`,
			"A H2",
		},
		"its attribute taken off by one before": {
			`p.addEventListener("click", () => { ran.push("A"); p.removeAttribute("onclick"); });
				p.setAttribute("onclick", "ran.push('H')"); return click(p)`,
			"A",
		},
		"its attribute changed by one before": {
			`p.addEventListener("click", () => { ran.push("A"); p.setAttribute("onclick", "ran.push('H2')"); });
				p.setAttribute("onclick", "ran.push('H')"); return click(p)`,
			"A H2",
		},
		"taken away and set again by one before": {
			`p.addEventListener("click", () => { ran.push("A"); p.onclick = null; p.onclick = say("H2"); });
				p.onclick = say("H"); return click(p) + "," + click(p)`,
			"A,A",
		},
		"an image's": {
			`const i = new Image(); listen(i, "A", "error"); listen(i, "B", "error"); i.onerror = say("O");
				return send(i, "error")`,
			"A B O",
		},
		"a request's": {
			`const x = new XMLHttpRequest(); listen(x, "A", "load"); x.onload = say("H"); listen(x, "B", "load");
				return send(x, "load")`,
			"A H B",
		},
		"the window's": {
			`listen(window, "A", "hashchange"); window.onhashchange = say("H"); listen(window, "B", "hashchange");
				return send(window, "hashchange")`,
			"A H B",
		},
		"the window's, by its body": {
			`listen(window, "A", "hashchange"); document.body.setAttribute("onhashchange", "ran.push('H')");
				listen(window, "B", "hashchange"); return send(window, "hashchange")`,
			"A H B",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, page)

			assert.Equal(t, c.want, s.eval(`(() => { `+c.script+` })()`))
			s.quiet()
		})
	}
}

// TestABodysHandlerRunsWhereTheBodyWasWritten has the listeners of a script in the head come before
// what the body is written with, as in Chrome 159.
func TestABodysHandlerRunsWhereTheBodyWasWritten(t *testing.T) {
	const head = `<head><script>
		const ran = [];
		const say = (name) => () => { ran.push(name); };
		const listen = (name) => window.addEventListener("hashchange", say(name));
		const told = () => { window.dispatchEvent(new Event("hashchange")); return ran.splice(0).join(" "); };
		listen("A");
		listen("A2");
	</script></head>`
	const written = `<body onhashchange="ran.push('H')">`
	for name, c := range map[string]struct{ body, script, want string }{
		"written":                         {written, ``, "A A2 H B"},
		"written, then set":               {written, `window.onhashchange = say("H2");`, "A A2 H2 B"},
		"not written":                     {`<body>`, ``, "A A2 B"},
		"not written, then set":           {`<body>`, `listen("C"); window.onhashchange = say("H");`, "A A2 C H B"},
		"written, another listener after": {written, `listen("C");`, "A A2 H C B"},
		"taken off, then set": {
			written,
			`document.body.removeAttribute("onhashchange"); listen("C"); window.onhashchange = say("H2");`,
			"A A2 C H2 B",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, head+c.body)

			assert.Equal(t, c.want, s.eval(`(() => { `+c.script+` listen("B"); return told(); })()`))
			s.quiet()
		})
	}
}

// A script put in the head later runs once the body is there.
func TestABodysHandlerRunsBeforeTheListenersOfAScriptAddedLater(t *testing.T) {
	s := run(t, `<head></head><body onhashchange="ran.push('H')"><script>const ran = [];</script>`)

	order := s.eval(`(() => {
		const script = document.createElement("script");
		script.textContent = "window.addEventListener('hashchange', () => ran.push('A'))";
		document.head.append(script);
		window.dispatchEvent(new Event("hashchange"));
		return ran.join(" ");
	})()`)

	assert.Equal(t, "H A", order)
	s.quiet()
}

func TestADatabasesHandlerRunsWhereItWasFirstSet(t *testing.T) {
	s := run(t, `<script>
		const ran = [];
		const asked = indexedDB.open("order");
		asked.addEventListener("success", () => ran.push("A"));
		asked.onsuccess = () => ran.push("H");
		asked.addEventListener("success", () => ran.push("B"));
	</script>`)

	s.frames("the database", func() bool { return s.eval(`ran.length`) == "3" })
	assert.Equal(t, "A H B", s.eval(`ran.join(" ")`))
}

func TestADatabasesHandlerIsTakenAwayByAListenerBefore(t *testing.T) {
	s := run(t, `<script>
		const ran = [];
		const asked = indexedDB.open("taken");
		asked.addEventListener("success", () => { ran.push("A"); asked.onsuccess = null; });
		asked.onsuccess = () => ran.push("H");
		asked.addEventListener("success", () => ran.push("B"));
	</script>`)

	s.frames("the database", func() bool { return s.eval(`ran.includes("B")`) == "true" })
	assert.Equal(t, "A B", s.eval(`ran.join(" ")`))
}
