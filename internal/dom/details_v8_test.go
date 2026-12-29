//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestADetailsTellsWhenItOpens has scripts open a details, or make one that is open, in each way
// they can. Chrome 158 told the same of each.
func TestADetailsTellsWhenItOpens(t *testing.T) {
	const page = `<!DOCTYPE html><body><details id="d" open><summary>s</summary></details><script>
		const heard = [], kept = [];
		let told = false;
		d.addEventListener("toggle", () => { told = true; }, { once: true });
		const hear = (details) => {
			details.addEventListener("toggle", (e) => heard.push(e.oldState + ">" + e.newState + " " + e.isTrusted));
			kept.push(details);
			return details;
		};
		const fresh = () => hear(document.createElement("details"));
		const holding = (made, markup) => { made.innerHTML = markup; return made; };
		const open = "<p></p><details open></details>";
	</script>`

	for _, c := range []struct{ name, script, want string }{
		{"its property", `fresh().open = true`, "closed>open true"},
		{"three changes at once", `const n = fresh(); n.open = true; n.open = false; n.open = true`, "closed>open true"},
		{"opened and closed at once", `const n = fresh(); n.open = true; n.open = false`, "closed>closed true"},
		{"another value of its attribute", `hear(d).setAttribute("open", "again")`, ""},
		{"an attribute of a node", `fresh().setAttributeNode(document.createAttribute("open"))`, "closed>open true"},
		{"with no namespace said", `fresh().setAttributeNS(null, "open", "")`, "closed>open true"},
		{"a copy", `hear(d.cloneNode(true))`, "closed>open true"},
		{"markup", `hear(holding(document.createElement("div"), open).lastChild)`, "closed>open true"},
		{"markup in a template", `hear(holding(document.createElement("template"), open).content.lastChild)`,
			"closed>open true"},
		{"markup beside", `d.insertAdjacentHTML("afterend", open); hear(d.nextSibling.nextSibling)`, "closed>open true"},
		{"a parsed document", `hear(new DOMParser().parseFromString(open, "text/html").querySelector("details"))`,
			"closed>open true"},
		{"none for one closed", `hear(holding(document.createElement("div"), "<details></details>").firstChild)`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, page)
			s.frames("what the page itself has open is told", func() bool { return s.eval(`String(told)`) == "true" })

			s.eval(`(() => { ` + c.script + `; setTimeout(() => { window.later = true; }, 0); })()`)

			s.frames("a later task", func() bool { return s.eval(`String(window.later)`) == "true" })
			assert.Equal(t, c.want, s.eval(`heard.join()`))
			s.quiet()
		})
	}
}

// TestADetailsClosesTheOtherOfItsName has scripts bring about two open details of one name, in
// each way they can. Chrome 158 left the same open, and told the same, of each. It tells of three
// too, from closed to closed: light has closed that one before a script runs.
func TestADetailsClosesTheOtherOfItsName(t *testing.T) {
	const page = `<!DOCTYPE html><body><details id="a" name="g"></details><details id="b" name="g" open></details>` +
		`<details id="c" name="G" open></details><details id="e" name="" open></details>` +
		`<details id="f" name="" open></details>` +
		`<details id="two" name="m" open></details><details id="three" name="m" open></details><div id="host"></div><script>
		const heard = [];
		const watch = (root) => {
			new MutationObserver((all) => {
				for (const m of all) {
					const now = m.target.getAttribute(m.attributeName);
					heard.push([m.target.id, m.attributeName, m.oldValue, ">", now].join(" "));
				}
			}).observe(root, { attributes: true, attributeOldValue: true, subtree: true });
			root.addEventListener("toggle", (e) => heard.push([e.target.id, e.oldState + ">" + e.newState].join(" ")), true);
		};
		watch(document);
		const ids = (all) => [...all].filter((d) => d.open).map((d) => d.id).join(" ");
		const opened = (id, name) => {
			const made = document.createElement("details");
			made.id = id;
			made.setAttribute("name", name);
			made.open = true;
			return made;
		};
		const pair = "<details id=x name=k open></details><details id=y name=k open></details>";
		const markup = (made, text) => { made.innerHTML = text; return made; };
		let seen = "";
	</script>`

	for _, c := range []struct{ name, script, want, heard string }{
		{"nothing", ``, "b c e f two", ""},
		{"its property", `a.open = true`, "a c e f two", "a open  > |b open  > |a closed>open|b open>closed"},
		{"an attribute of a node", `a.setAttributeNode(document.createAttribute("open"))`, "a c e f two",
			"a open  > |b open  > |a closed>open|b open>closed"},
		{"another value of an open one", `b.setAttribute("open", "again")`, "b c e f two", "b open  > again"},
		{"one after the other", `a.open = true; b.open = true`, "b c e f two",
			"a open  > |b open  > |b open  > |a open  > |b open>open|a closed>closed"},
		{"an open one takes the name", `c.setAttribute("name", "g")`, "b e f two", "c name G > g|c open  > |c open>closed"},
		{"another name, and back", `b.removeAttribute("name"); a.open = true; b.setAttribute("name", "g")`, "a c e f two",
			"b name g > g|a open  > |b name  > g|b open  > |a closed>open|b open>closed"},
		{"one put after", `document.body.append(opened("n", "g"))`, "b c e f two", "n open  > |n closed>closed"},
		{"one put before", `document.body.prepend(opened("n", "g"))`, "b c e f two", "n open  > |n closed>closed"},
		{"one put inside another node", `document.body.append(markup(document.createElement("div"), "<p>" + pair + "</p>"));`,
			"b c e f two x", "x closed>open|y closed>closed"},
		{"one in the place of the open one", `b.replaceWith(opened("n", "g"))`, "n c e f two", "n closed>open"},
		{"one moved", `document.body.prepend(b)`, "b c e f two", ""},
		{"markup with two", `host.innerHTML = pair`, "b c e f two x", "x closed>open|y closed>closed"},
		{"markup beside an open one", `host.innerHTML = "<details id=x name=g open></details>"`, "b c e f two",
			"x open  > |x closed>closed"},
		{"one inside the other", `host.innerHTML = "<details id=x name=k open><details id=y name=k></details></details>";
			host.querySelector("#y").open = true`,
			"b c e f two y", "y open  > |x open  > |y closed>open|x closed>closed"},
		{"in a template", `const made = markup(document.createElement("template"), pair).content;
			made.lastChild.open = true; seen = ids(made.children)`,
			"b c e f two", ""},
		{"in no page", `const made = markup(document.createElement("div"), pair); seen = ids(made.children);
			made.lastChild.open = true; seen += ids(made.children)`,
			"b c e f two", ""},
		{"in a shadow tree", `const root = host.attachShadow({ mode: "open" });
			root.innerHTML = "<details id=x name=g open></details><details id=y name=g></details>";
			root.lastChild.open = true; seen = ids(root.children); a.open = true; seen += ids(root.children)`,
			"a c e f two", "a open  > |b open  > |a closed>open|b open>closed"},
		{"in a declared shadow tree", `const inside = pair.replaceAll("=k", "=g");
			host.setHTMLUnsafe("<div><template shadowrootmode=open>" + inside + "</template></div>");
			seen = ids(host.firstChild.shadowRoot.children)`, "b c e f two", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, page)
			s.frames("what the page itself has open is told", func() bool { return s.eval(`String(heard.length)`) == "5" })
			assert.Equal(t, "b closed>open|c closed>open|e closed>open|f closed>open|two closed>open",
				s.eval(`heard.splice(0).join("|")`))

			s.eval(`(() => {
				` + c.script + `;
				window.now = ids(document.querySelectorAll("details"));
				setTimeout(() => { window.later = true; }, 20);
			})()`)

			assert.Equal(t, c.want, s.eval(`now`), "at once")
			s.frames("a later task", func() bool { return s.eval(`String(window.later)`) == "true" })
			assert.Equal(t, c.want, s.eval(`ids(document.querySelectorAll("details"))`), "and a frame later")
			assert.Equal(t, c.heard, s.eval(`heard.join("|")`))
			assert.Equal(t, seenIn[c.name], s.eval(`seen`))
			s.quiet()
		})
	}
}

// TestAScriptsClickOnASummaryOpensItsDetails clicks by a script. Chrome 158 opened the same.
func TestAScriptsClickOnASummaryOpensItsDetails(t *testing.T) {
	const page = `<!DOCTYPE html><body><details id="d"><summary id="s"><b id="b">more</b><input id="i"></summary>` +
		`<summary id="second"></summary><p id="p"></p></details><summary id="alone"></summary>`

	for _, c := range []struct{ name, script, want string }{
		{"on it", `s.click()`, "true"},
		{"twice", `s.click(); s.click()`, "false"},
		{"on what it holds", `b.click()`, "true"},
		{"on a field in it", `i.click()`, "false"},
		{"by an event", `b.dispatchEvent(new MouseEvent("click", { bubbles: true }))`, "true"},
		{"by one that does not bubble", `b.dispatchEvent(new MouseEvent("click"))`, "false"},
		{"which the page prevents", `d.addEventListener("click", (e) => e.preventDefault()); s.click()`, "false"},
		{"on a second summary", `second.click()`, "false"},
		{"on what it shows", `p.click()`, "false"},
		{"on a summary of no details", `alone.click()`, "false"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, page)

			assert.Equal(t, c.want, s.eval(`(() => { `+c.script+`; return String(d.open); })()`))
			s.quiet()
		})
	}
}

// seenIn are the ids of those open in a tree that is not the page's.
var seenIn = map[string]string{ //nolint:gochecknoglobals // a table of the test above
	"in a template":             "y",
	"in no page":                "xy",
	"in a shadow tree":          "yy",
	"in a declared shadow tree": "x",
}
