//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

const thrownName = `const thrown = (act) => { try { act(); return "none" } catch (e) { return e.name } };`

// TestTheDocumentTakesWhatIsAppendedToItself holds the answers Chrome 159 gives.
func TestTheDocumentTakesWhatIsAppendedToItself(t *testing.T) {
	for _, way := range []string{"append", "prepend"} {
		s := run(t, `<!DOCTYPE html><body><p id="held">held</p>`)
		for _, c := range []struct{ name, script, want string }{
			{
				"a comment",
				`(() => {
					const c = document.createComment("c");
					document.` + way + `(c);
					return c.parentNode === document;
				})()`,
				"true",
			},
			{"a text", `thrown(() => document.` + way + `("text"))`, "HierarchyRequestError"},
			{"a second element", `thrown(() => document.` + way + `(document.createElement("p")))`, "HierarchyRequestError"},
			{
				"an element of the page",
				`thrown(() => document.` + way + `(held)) + held.parentNode.nodeName`,
				"HierarchyRequestErrorBODY",
			},
			{"nothing", `thrown(() => document.` + way + `())`, "none"},
		} {
			if got := s.eval(`(() => { ` + thrownName + ` return ` + c.script + ` })()`); got != c.want {
				t.Errorf("%s of %s: %q, want %q", way, c.name, got, c.want)
			}
		}
	}
}

// TestAnObserverKeepsTheOldValueWhenAnyOfItsTargetsAsks holds the answers Chrome 159 gives.
func TestAnObserverKeepsTheOldValueWhenAnyOfItsTargetsAsks(t *testing.T) {
	const page = `<!DOCTYPE html><body><div id="outer"><p id="inner" title="before">before</p></div>`
	for _, c := range []struct{ name, script, want string }{
		{
			"the outer asks, and is watched last",
			`told([inner, { attributes: true }], [outer, { subtree: true, attributeOldValue: true }])`,
			"before",
		},
		{
			"the outer asks, and is watched first",
			`told([outer, { subtree: true, attributeOldValue: true }], [inner, { attributes: true }])`,
			"before",
		},
		{
			"the inner asks",
			`told([outer, { subtree: true, attributes: true }], [inner, { attributeOldValue: true }])`,
			"before",
		},
		{"none asks", `told([outer, { subtree: true, attributes: true }], [inner, { attributes: true }])`, ""},
		{
			"one asks for the attribute, one for the text",
			`told(
				[outer, { subtree: true, attributes: true, characterDataOldValue: true }],
				[inner, { attributes: true }],
			)`,
			",before",
		},
		{
			"a text's",
			`told(
				[outer, { subtree: true, characterData: true }],
				[inner, { subtree: true, characterDataOldValue: true }],
			)`,
			"before",
		},
	} {
		s := run(t, page)
		got := s.eval(`(() => {
			const told = (...watched) => {
				const observer = new MutationObserver(() => {});
				for (const [target, options] of watched) observer.observe(target, options);
				inner.title = "after";
				inner.firstChild.data = "after";
				return observer.takeRecords().map((record) => record.oldValue).join();
			};
			return ` + c.script + ` })()`)
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
