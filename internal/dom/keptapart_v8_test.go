//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

const keptPage = `<body><template id="held"><b>b</b></template><div id="host"></div><script>
	const $ = (id) => document.getElementById(id);
	const heard = [];
	const leave = (node, name) => {
		node.mark = name;
		node.addEventListener("poke", () => heard.push(name));
	};
	const found = (node) => {
		heard.length = 0;
		node.dispatchEvent(new Event("poke"));
		return node.mark + " " + heard.join();
	};
	let gone = null;
	const wait = () => { gone = new WeakRef(document.createElement("i")); };
</script>`

// swept is a page after a script, and after the sweeps that let go of what no
// script holds any more.
func swept(t *testing.T, script string) *scripted {
	t.Helper()
	s := &scripted{t: t}
	s.start(keptPage, dom.Host{Budget: waitAtMost})
	s.eval(`(() => { ` + script + ` })()`)
	s.sweeps()

	return s
}

func (s *scripted) sweeps() {
	s.t.Helper()
	s.eval(`wait()`)
	s.frames("a sweep", func() bool {
		s.eval(`new Array(1e6).fill(0).length`)
		s.rt.Sweep()

		return s.eval(`String(gone.deref() === undefined)`) == "true"
	})
	s.rt.Sweep()
}

func TestAScriptFindsWhatItPutOnANodeAfterASweep(t *testing.T) {
	for _, c := range []struct{ name, leave, node string }{
		{
			"of a tree it holds by the root",
			`window.away = document.createElement("div"); away.innerHTML = "<p><button></button></p>";
			leave(away.querySelector("button"), "x")`,
			`away.querySelector("button")`,
		},
		{
			"above the one it holds",
			`const top = document.createElement("div"); top.innerHTML = "<p><button></button></p>"; leave(top, "x");
			window.within = top.querySelector("button")`,
			`within.parentNode.parentNode`,
		},
		{
			"in a shadow tree of the page",
			`$("host").attachShadow({ mode: "open" }).innerHTML = "<button></button>";
			leave($("host").shadowRoot.firstChild, "x")`,
			`$("host").shadowRoot.firstChild`,
		},
		{
			"in a shadow tree out of the page",
			`window.away = document.createElement("div"); away.attachShadow({ mode: "open" }).innerHTML = "<button></button>";
			leave(away.shadowRoot.firstChild, "x")`,
			`away.shadowRoot.firstChild`,
		},
		{
			"that a template of the page holds",
			`leave($("held").content.firstChild, "x")`,
			`$("held").content.firstChild`,
		},
		{
			"of a document it parsed",
			`window.parsed = new DOMParser().parseFromString("<p>a</p>", "text/html"); leave(parsed.body.firstChild, "x")`,
			`parsed.body.firstChild`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := swept(t, c.leave)
			if got := s.eval(`found(` + c.node + `)`); got != "x x" {
				t.Errorf("it is %q, want x x", got)
			}
			s.quiet()
		})
	}
}

// TestANodeMovedAfterASweepIsHeldWhereItIsNow moves a node from one tree to another between two
// sweeps, and holds the second alone.
func TestANodeMovedAfterASweepIsHeldWhereItIsNow(t *testing.T) {
	s := swept(t, `
		window.first = document.createElement("div");
		window.second = document.createElement("div");
		first.innerHTML = "<p><button></button></p>";
		leave(first.querySelector("button"), "x")`)

	s.eval(`(() => { second.append(first.firstChild); first = null; })()`)
	s.sweeps()
	if got := s.eval(`found(second.querySelector("button"))`); got != "x x" {
		t.Errorf("in the second tree it is %q, want x x", got)
	}

	s.eval(`document.body.append(second)`)
	s.sweeps()
	s.eval(`(() => { second = null; })()`)
	s.sweeps()
	if got := s.eval(`found(document.querySelector("body > div:last-of-type button"))`); got != "x x" {
		t.Errorf("in the page it is %q, want x x", got)
	}
	s.quiet()
}

// TestANodeReachedAfterASweepHoldsItsTree holds a tree by a node no script had asked for before.
func TestANodeReachedAfterASweepHoldsItsTree(t *testing.T) {
	s := swept(t, `
		window.top1 = document.createElement("div");
		top1.innerHTML = "<p><b></b></p>";
		leave(top1, "x")`)

	s.eval(`(() => { window.within = top1.firstChild; top1 = null; })()`)
	s.sweeps()
	if got := s.eval(`found(within.parentNode)`); got != "x x" {
		t.Errorf("the top of it is %q, want x x", got)
	}
	s.quiet()
}

// TestATreeNoScriptHoldsIsLetGoOf has a page show dialogs and drop them, over and over: their nodes
// know each other, and their listeners know them. It keeps one.
func TestATreeNoScriptHoldsIsLetGoOf(t *testing.T) {
	s := swept(t, `
		window.dialog = () => {
			const top = document.createElement("div");
			top.innerHTML = "<p><button></button></p>";
			top.attachShadow({ mode: "open" }).innerHTML = "<b></b>";
			for (const node of [top, ...top.querySelectorAll("*"), top.shadowRoot.firstChild]) {
				node.mark = top;
				node.addEventListener("click", () => top.remove());
			}
			return top;
		};
		window.kept = dialog()`)

	most := 0
	for range 20 {
		s.eval(`(() => {
			for (let i = 0; i < 100; i++) {
				const shown = dialog();
				if (i % 2) document.body.append(shown);
				shown.querySelector("button").click();
			}
		})()`)
		s.rt.Frame()
		s.rt.Sweep()
		most = max(most, s.rt.Nodes())
	}
	s.frames("the dialogs to be let go of", func() bool {
		s.eval(`Array.from({ length: 40 }, () => new Array(1e5).fill({})).length`) // more than the young may hold
		s.rt.Sweep()

		return s.rt.Nodes() < 60
	})

	t.Logf("2000 dialogs were at most %d objects at once, and are %d", most, s.rt.Nodes())
	got := s.eval(`kept.querySelector("button").mark === kept && kept.shadowRoot.firstChild.mark === kept`)
	if got != "true" {
		t.Errorf("the dialog it keeps knows itself: %s", got)
	}
	s.quiet()
}
