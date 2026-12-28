//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

// observedPage is a page whose scripts say what observers are told: told
// runs a change with one observer for each target and options it is given,
// and gives the records of each.
const observedPage = `<!DOCTYPE html><body>` +
	`<div id="outer"><div id="mid"><p id="a">words</p><i id="b"></i></div></div>` +
	`<div id="aside"><u id="u"></u></div>
	<script>
	const [outer, mid, a, b, aside] = ["outer", "mid", "a", "b", "aside"].map((id) => document.getElementById(id));
	const words = a.firstChild;
	const name = (node) => (node ? node.id || node.nodeName : "");
	const names = (nodes) => Array.from(nodes, name).join();
	const line = (r) => r.type + " " + name(r.target) + " +" + names(r.addedNodes) + " -" + names(r.removedNodes) +
		" " + name(r.previousSibling) + "<>" + name(r.nextSibling) + (r.oldValue === null ? "" : " was " + r.oldValue);
	const told = (run, ...asked) => {
		const observers = asked.map(([target, options]) => {
			const observer = new MutationObserver(() => {});
			observer.observe(target, options);
			return observer;
		});
		run(...observers);
		return observers.map((observer) => observer.takeRecords().map(line).join("; ")).join(" | ");
	};
	</script>`

func TestObserversAreToldOfWhatTheyWatchAndOfWhatLeftIt(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{"observers of other targets and options",
			`told(() => { a.remove(); a.id = "z"; words.data = "new"; b.title = "t"; },
				[document, { childList: true, subtree: true }],
				[outer, { childList: true }],
				[mid, { childList: true }],
				[outer, { attributes: true, subtree: true, attributeFilter: ["id"] }],
				[mid, { characterData: true, characterDataOldValue: true, subtree: true }],
				[b, { attributes: true, attributeOldValue: true }])`,
			"childList mid + -z <>b |  | childList mid + -z <>b | attributes z + - <> | " +
				"characterData #text + - <> was words | attributes b + - <>"},
		{"a removal inside what was removed",
			`told(() => { mid.remove(); a.remove(); words.remove(); words.data = "late"; a.append(b); },
				[outer, { childList: true, characterData: true, subtree: true }],
				[document, { childList: true, subtree: true }],
				[mid, { childList: true }])`,
			"childList outer + -mid <>; childList mid + -a <>b; childList a + -#text <>; characterData #text + - <>; " +
				"childList mid + -b <>; childList a +b - <> | " +
				"childList outer + -mid <>; childList mid + -a <>b; childList a + -#text <>; " +
				"childList mid + -b <>; childList a +b - <> | " +
				"childList mid + -a <>b; childList mid + -b <>"},
		{"what left is followed where it was put",
			`told(() => { mid.remove(); aside.append(mid); a.title = "x"; mid.append(aside.firstChild); a.remove();
					b.title = "y"; },
				[outer, { childList: true, attributes: true, subtree: true }],
				[aside, { childList: true, subtree: true }])`,
			"childList outer + -mid <>; attributes a + - <>; childList mid +u - b<>; childList mid + -a <>b; " +
				"attributes b + - <> | " +
				"childList aside +mid - u<>; childList aside + -u <>mid; childList mid +u - b<>; childList mid + -a <>b"},
		{"what left and came back is told of once",
			`told(() => { a.remove(); outer.append(a); a.title = "x"; words.data = "back"; },
				[outer, { childList: true, attributes: true, characterData: true, subtree: true }])`,
			"childList mid + -a <>b; childList outer +a - mid<>; attributes a + - <>; characterData #text + - <>"},
		{"a target watched anew follows no more what had left it",
			`told((o) => { a.remove(); o.observe(mid, { attributes: true, subtree: true }); a.title = "x"; b.title = "y"; },
				[mid, { childList: true, attributes: true, subtree: true }])`,
			"childList mid + -a <>b; attributes b + - <>"},
		{"an observer that stopped follows nothing",
			`told((o) => { a.remove(); o.disconnect(); a.title = "x"; o.observe(outer, { childList: true, subtree: true });
					a.append("t"); b.remove(); },
				[outer, { childList: true, attributes: true, subtree: true }])`,
			"childList mid + -b <>"},
		{"what left is followed once the records are taken",
			`told((o) => { a.remove(); o.takeRecords(); a.title = "x"; },
				[outer, { childList: true, attributes: true, subtree: true }])`,
			"attributes a + - <>"},
		{"a child of the document, and a tree that is nowhere",
			`told(() => { const top = document.createElement("div"); top.append("t"); document.documentElement.remove(); },
				[document, { childList: true, subtree: true }],
				[outer, { childList: true, subtree: true }])`,
			"childList #document + -HTML html<> | "},
		{"every child, one by one",
			`told(() => { while (mid.lastChild) mid.removeChild(mid.lastChild); },
				[document, { childList: true, subtree: true }],
				[mid, { childList: true }],
				[aside, { childList: true, subtree: true }])`,
			"childList mid + -b a<>; childList mid + -a <> | childList mid + -b a<>; childList mid + -a <> | "},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, observedPage)
			if got := s.eval(c.script); got != c.want {
				t.Errorf("the observers are told\n     %s\nwant %s", got, c.want)
			}
			s.quiet()
		})
	}
}

func TestObserversWalkNoNodesByThePagesContains(t *testing.T) {
	const script = `(() => {
		const list = document.createElement("ul");
		for (let i = 0; i < 20; i++) list.append(document.createElement("li"));
		mid.append(list);

		let walks = 0;
		for (const prototype of [Node.prototype, Document.prototype]) {
			const contains = prototype.contains;
			prototype.contains = function (other) { walks++; return contains.call(this, other); };
		}

		const everything = { childList: true, subtree: true };
		const records = told(() => { while (list.firstChild) list.removeChild(list.firstChild); },
			[document, everything], [outer, everything], [document.body, everything], [mid, everything]);
		return walks + " walks, " + records.split(/; | [|] /).length + " records";
	})()`
	s := run(t, observedPage)

	got := s.eval(script)

	if want := "0 walks, 80 records"; got != want {
		t.Errorf("20 removals under four observers take %s, want %s", got, want)
	}
	s.quiet()
}
