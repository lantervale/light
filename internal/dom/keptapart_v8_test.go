//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strconv"
	"strings"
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

// letsGo waits until scripts hold fewer nodes than below.
func (s *scripted) letsGo(what string, below int) {
	s.t.Helper()
	s.frames(what+" to be let go of", func() bool {
		s.eval(`Array.from({ length: 40 }, () => new Array(1e5).fill({})).length`) // more than the young may hold
		s.rt.Sweep()

		return s.rt.Nodes() < below
	})
}

// collected has the engine collect before any sweep comes.
func (s *scripted) collected() {
	s.t.Helper()
	s.eval(`(() => { gone = new WeakRef({}); })()`)
	for range 400 {
		s.eval(`Array.from({ length: 40 }, () => new Array(1e5).fill({})).length`) // more than the young may hold
		if s.eval(`String(gone.deref() === undefined)`) == "true" {
			return
		}
	}
	s.t.Fatal("nothing was collected")
}

// TestATreeIsHeldByANodePutInItSinceTheLastSweep holds a tree by a node that came into it after a
// sweep, a new one and one of another tree.
func TestATreeIsHeldByANodePutInItSinceTheLastSweep(t *testing.T) {
	const trees = `
		window.away = document.createElement("div");
		away.innerHTML = "<p><button></button></p>";
		leave(away, "x");
		away.firstChild.mark = "p";
		window.other = document.createElement("div");
		other.innerHTML = "<b></b>";
		other.firstChild.mark = "b";`

	for name, comes := range map[string]string{
		"a new one": `document.createElement("i")`,
		"another's": `other.firstChild`,
	} {
		t.Run(name, func(t *testing.T) {
			s := swept(t, trees)
			s.eval(`(() => { window.within = ` + comes + `; away.firstChild.append(within); away = other = null; })()`)
			s.collected()
			s.sweeps()

			if got := s.eval(`found(within.parentNode.parentNode)`); got != "x x" {
				t.Errorf("the top of the tree is %q, want x x", got)
			}
			s.quiet()
		})
	}
}

// TestNoTreeAScriptHoldsLosesAnything has a script build, join, part and drop trees by chance, holding
// a few nodes, with sweeps and collections in between: each node it can still reach has what it put on it.
func TestNoTreeAScriptHoldsLosesAnything(t *testing.T) {
	for seed := range 6 {
		t.Run(strconv.Itoa(seed), func(t *testing.T) {
			s := swept(t, strings.Replace(chancePage, "SEED", strconv.Itoa(seed+1), 1))
			s.playByChance(60)
			s.quiet()
		})
	}
}

// chancePage is a script that builds, joins, parts and drops trees by chance (act), holds a few of
// their nodes, and counts those it can reach that lost what it put on them (lost).
const chancePage = `
	let state = SEED;
	const chance = (n) => { state = (state * 48271) % 2147483647; return state % n; };
	window.holds = Array.from({ length: 5 }, () => null);
	const put = (node) => { node.mark = "own"; node.setAttribute("data-marked", ""); return node; };
	const make = () => {
		const made = put(document.createElement("div"));
		if (chance(3)) made.innerHTML = "<p><b></b><i></i></p>";
		if (chance(3)) for (const one of made.querySelectorAll("*")) put(one);
		if (chance(4) === 0) put(made.attachShadow({ mode: "open" }).appendChild(document.createElement("u")));
		return made;
	};
	const topOf = (node) => { while (node.parentNode) node = node.parentNode; return node; };
	const anyOf = (node) => {
		const all = [topOf(node), ...topOf(node).querySelectorAll("*")].filter((one) => one instanceof Element);
		return all[chance(all.length)];
	};
	window.act = () => {
		for (let n = 0; n < 4; n++) {
			const at = chance(5), from = holds[at], to = holds[chance(5)];
			const what = chance(8);
			if (!from || what === 0) holds[at] = make();
			else if (what === 1) holds[at] = put(anyOf(from));
			else if (what === 2 && to && topOf(to) !== topOf(from)) anyOf(to).append(topOf(from));
			else if (what === 3 && to && topOf(to) !== topOf(from)) anyOf(to).append(put(anyOf(from)));
			else if (what === 4) from.remove();
			else if (what === 5) { holds[at] = put(document.createElement("em")); anyOf(from).append(holds[at]); }
			else if (what === 6 && to && topOf(to) !== topOf(from)) { anyOf(to).append(from); holds[chance(5)] = null; }
			else holds[at] = null;
		}
	};
	window.lost = () => {
		let count = 0;
		for (const held of holds.filter(Boolean)) {
			const top = topOf(held);
			for (const one of [top, ...top.querySelectorAll("*")]) {
				if (one instanceof Element && one.hasAttribute("data-marked") && one.mark !== "own") count++;
				const inside = one.shadowRoot && one.shadowRoot.firstChild;
				if (inside && inside.mark !== "own") count++;
			}
		}
		return count;
	};`

func (s *scripted) playByChance(steps int) {
	s.t.Helper()
	for step := range steps {
		s.eval(`act()`)
		if step%2 == 1 {
			s.collected()
		}
		if step%5 == 2 {
			s.rt.Sweep()
		}
		if step%10 != 9 {
			continue
		}
		if got := s.eval(`String(lost())`); got != "0" {
			s.t.Fatalf("step %d: %s nodes have lost what the script put on them", step, got)
		}
	}
}

// TestANodeAPageFrozeIsSweptAsAnyOther has a page let nothing be added to a node.
func TestANodeAPageFrozeIsSweptAsAnyOther(t *testing.T) {
	s := swept(t, `
		window.away = document.createElement("div");
		away.innerHTML = "<p><button></button></p>";
		leave(away.querySelector("button"), "x");
		Object.freeze(away.firstChild)`)
	s.sweeps()

	if got := s.eval(`away.querySelector("button").mark`); got != "x" {
		t.Errorf("a node beside it is %q, want x", got)
	}
	s.quiet()
}

// TestATreePutInThePageHasNoTiesLeft puts a tree in the page with an object made since the last sweep,
// then takes most of it out and drops it.
func TestATreePutInThePageHasNoTiesLeft(t *testing.T) {
	s := swept(t, `
		window.away = document.createElement("div");
		away.innerHTML = "<section></section><p></p>";
		for (let i = 0; i < 300; i++) away.lastChild.append(document.createElement("b"));`)

	s.eval(`(() => { away.firstChild.mark = 1; $("host").append(away); away = null; })()`)
	s.sweeps()
	s.eval(`$("host").querySelector("p").remove()`)
	s.letsGo("what left the page", 80)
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
	s.letsGo("the dialogs", 60)

	t.Logf("2000 dialogs were at most %d objects at once, and are %d", most, s.rt.Nodes())
	got := s.eval(`kept.querySelector("button").mark === kept && kept.shadowRoot.firstChild.mark === kept`)
	if got != "true" {
		t.Errorf("the dialog it keeps knows itself: %s", got)
	}
	s.quiet()
}

func TestEachKindOfTreeAPageDropsIsLetGoOf(t *testing.T) {
	const build = `const top = document.createElement("div"); top.innerHTML = "<p><b></b></p>";`

	for name, each := range map[string]string{
		"with a shadow tree": build + `const root = top.attachShadow({ mode: "open" }); root.innerHTML = "<p></p>";
			root.firstChild.addEventListener("poke", () => top.append("a"));`,
		"a template": `const top = document.createElement("template"); top.innerHTML = "<p></p>";
			top.content.firstChild.mark = top;`,
		"a parsed document": `const parsed = new DOMParser().parseFromString("<p></p>", "text/html");
			parsed.querySelector("p").addEventListener("poke", () => parsed.title);`,
		"shown and taken out": build + `document.body.append(top); top.querySelector("b").mark = top; top.remove();`,
	} {
		t.Run(name, func(t *testing.T) {
			s := swept(t, `for (let i = 0; i < 200; i++) { `+each+` }`)
			s.letsGo("the trees", 80)
			s.quiet()
		})
	}
}
