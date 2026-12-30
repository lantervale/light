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
