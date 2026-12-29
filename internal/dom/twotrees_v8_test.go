//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// trees compares a page as its scripts read it with what ui has of it.
type trees struct {
	s *scripted
	// apart are the differences found: each kind of them, with where it was
	// first seen.
	apart map[string]string
	// after is what was last done to the page.
	after string
}

func (c *trees) differf(kind string, n *webdom.Node, format string, args ...any) {
	if _, known := c.apart[kind]; known {
		return
	}
	where := "<" + webdom.TagName(n) + ">"
	if webdom.IsText(n) {
		where = "text " + strconv.Quote(webdom.Text(n))
	}
	if webdom.Parent(n) != nil {
		where += " in <" + webdom.TagName(webdom.Parent(n)) + ">"
	}

	c.apart[kind] = fmt.Sprintf("%s: %s, after %s", where, fmt.Sprintf(format, args...), c.after)
}

// compare looks at the whole page.
func (c *trees) compare(after string) {
	c.after = after
	c.under(c.s.page.Tree.Root())
	c.order()
}

// order compares the order of the document: what both have comes in the
// same one, whatever holds it.
func (c *trees) order() {
	tree := c.s.page.Tree
	places := map[*webdom.Node]int{}
	for n := range tree.Root().Descendants() {
		places[n] = len(places)
	}

	last := -1
	c.s.page.Doc.HTML().Walk(func(u *ui.Node) bool {
		n := tree.Of(u)
		place, known := places[n]
		if !known {
			return true
		}
		if place < last {
			c.differf("order", n, "ui has it after what the page has it before")
		}
		last = place
		return true
	})
}

// under looks at the elements of the page that n holds.
func (c *trees) under(n *webdom.Node) {
	for k := webdom.FirstChild(n); k != nil; k = webdom.NextSibling(k) {
		if webdom.KindOf(k) != webdom.KindElement {
			continue
		}

		c.element(k)
	}
}

func (c *trees) element(n *webdom.Node) {
	tree := c.s.page.Tree
	u := tree.Node(n)
	if u == nil {
		c.differf("left out: "+webdom.TagName(n), n, "ui has none")
		return
	}
	if back := tree.Of(u); back != n {
		c.differf("not found back", n, "ui's element is not known as its own")
	}
	if u.TagName() != webdom.TagName(n) {
		c.differf("tag name", n, "ui's is %q", u.TagName())
	}
	c.attributes(n, u)

	c.children(n, u)
	c.under(n)
}

// attributes compares those of n with those of ui's element, each by its namespace and its
// name as written.
func (c *trees) attributes(n *webdom.Node, u *ui.Node) {
	type key struct{ namespace, name string }

	written := map[key]string{}
	for a := range webdom.AttributesOf(n) {
		written[key{a.Namespace, a.Name}] = a.Value
	}

	for a := range dom.AttributesOf(u) {
		at := key{a.Namespace, a.Name}
		value, has := written[at]
		switch {
		case !has:
			c.differf("attribute added: "+a.Name, n, "ui has %s=%q", a.Name, a.Value)
		case value != a.Value:
			c.differf("attribute changed: "+a.Name, n, "%s=%q is %q in ui", a.Name, value, a.Value)
		}
		delete(written, at)
	}
	for at, value := range written {
		c.differf("attribute lost: "+at.name, n, "%s=%q", at.name, value)
	}
}

// children compares what n holds with what ui's element holds, comments and their like too:
// the same nodes, in the same order.
func (c *trees) children(n *html.Node, u *ui.Node) {
	tree := c.s.page.Tree
	var want []*ui.Node
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		shown := tree.Node(k)
		if k.Type != html.ElementNode {
			c.said(k, shown)
		}
		if shown != nil {
			want = append(want, shown)
		}
	}

	var got []*ui.Node
	for k := dom.FirstChild(u); k != nil; k = dom.NextSibling(k) {
		got = append(got, k)
	}
	if slices.Equal(got, want) {
		return
	}

	for _, k := range got {
		if !slices.Contains(want, k) {
			c.differf("added under "+webdom.TagName(n)+": "+k.TagName(), n, "ui holds a <%s> the page does not have there", k.TagName())
		}
	}
	for _, k := range want {
		if slices.Contains(got, k) {
			continue
		}
		c.differf("elsewhere under "+webdom.TagName(n)+": "+k.TagName(), n, "ui does not hold its <%s> there", k.TagName())
	}
}

// said compares a node that is no element with what ui has of it: what it is, and what it
// says.
func (c *trees) said(k *html.Node, shown *ui.Node) {
	kind := webdom.KindOf(k)
	kinds := map[webdom.Kind]dom.Kind{
		webdom.KindText: dom.KindText, webdom.KindCDATA: dom.KindCDATA, webdom.KindComment: dom.KindComment,
		webdom.KindInstruction: dom.KindInstruction,
	}

	switch {
	case shown == nil:
		c.differf(fmt.Sprintf("kind %d left out of %s", kind, k.Parent.Data), k, "ui has none")
	case dom.KindOf(shown) != kinds[kind]:
		c.differf(fmt.Sprintf("kind %d changed", kind), k, "ui's is %d", dom.KindOf(shown))
	case shown.Text() != webdom.Text(k):
		c.differf(fmt.Sprintf("kind %d says otherwise", kind), k, "ui's is %q", shown.Text())
	}
}

// check fails for a difference that is not known, and for one that is known
// and was not found.
func (c *trees) check(t *testing.T, known []string) {
	t.Helper()
	for _, kind := range slices.Sorted(maps.Keys(c.apart)) {
		if !slices.Contains(known, kind) {
			t.Errorf("new: %s | %s", kind, c.apart[kind])
			continue
		}

		t.Logf("%s | %s", kind, c.apart[kind])
	}

	for _, kind := range known {
		if _, found := c.apart[kind]; !found {
			t.Errorf("gone: %s", kind)
		}
	}
}

// changedPage changes itself, one change picked at random at a time
// (wander), from a number the test gives.
//
//go:embed testdata/twotrees.html
var changedPage string

func TestTheTwoTreesAfterALoad(t *testing.T) {
	s := run(t, changedPage)
	c := &trees{s: s, apart: map[string]string{}}

	c.compare("the load")

	c.check(t, nil)
}

func TestTheTwoTreesAfterManyChanges(t *testing.T) {
	c := &trees{apart: map[string]string{}}
	for seed := 1; seed <= 6; seed++ {
		c.s = run(t, changedPage)
		c.s.eval("state = " + strconv.Itoa(seed*7919))

		for step := range 1500 {
			change := c.s.eval("wander()")
			c.compare(fmt.Sprintf("%s (seed %d, step %d)", change, seed, step))
		}
	}

	c.check(t, nil)
}

func TestTheTwoTreesAfterOneChange(t *testing.T) {
	for _, change := range []struct {
		name  string
		act   string
		known []string
	}{
		{
			name:  "a row in a table with no tbody",
			act:   `one("", "<table></table>"); root().querySelector("table").append(document.createElement("tr"))`,
			known: nil,
		},
		{
			name: "a row before a table's row",
			act: `
				one("", "<table></table>");
				const t = root().querySelector("table");
				t.append(document.createElement("tr"));
				t.insertBefore(document.createElement("tr"), t.firstChild)
			`,
			known: nil,
		},
		{
			name: "a caption before a table's row",
			act: `
				one("", "<table></table>");
				const t = root().querySelector("table");
				t.append(document.createElement("tr"));
				t.insertBefore(document.createElement("caption"), t.firstChild)
			`,
			known: nil,
		},
		{
			name: "a row taken out of its table",
			act: `
				one("", "<table></table>");
				const t = root().querySelector("table");
				t.append(document.createElement("tr"));
				t.firstChild.remove()
			`,
			known: nil,
		},
		{
			name: "a row moved from its tbody to its table",
			act: `
				one("", "<table><tr></table>");
				const t = root().querySelector("table");
				t.append(t.querySelector("tr"))
			`,
			known: nil,
		},
		{
			name: "cells in a tbody",
			act: `
				one("", "<table><tbody></tbody></table>");
				root().querySelector("tbody").append(document.createElement("td"))
			`,
			known: nil,
		},
		{
			name:  "another body",
			act:   `const b = document.createElement("body"); b.innerHTML = "<p>new</p>"; document.body.replaceWith(b)`,
			known: nil,
		},
		{
			name: "another html",
			act: `
				const h = document.createElement("html");
				h.innerHTML = "<head></head><body>new</body>";
				document.documentElement.replaceWith(h)
			`,
			known: nil,
		},
		{
			name:  "a body in the body",
			act:   `document.body.append(document.createElement("body"))`,
			known: []string{"left out: body"},
		},
		{
			name: "elements in the html element",
			act: `
				document.documentElement.append(document.createElement("p"));
				document.documentElement.insertBefore(document.createElement("div"), document.body)
			`,
			known: nil,
		},
		{
			name:  "details opened",
			act:   `one("", "<details><summary>s</summary>x</details>"); root().querySelector("details").open = true`,
			known: nil,
		},
		{
			name:  "a dialog shown",
			act:   `one("", "<dialog>x</dialog>"); root().querySelector("dialog").showModal()`,
			known: nil,
		},
		{
			name: "form values",
			act: `
				one("", "<select><option>1<option>2</select><input value=a>" +
					"<textarea>a</textarea>");
				root().querySelector("select").value = "2";
				root().querySelector("input").value = "b";
				root().querySelector("textarea").value = "b"
			`,
			known: nil,
		},
		{
			name: "elements of other namespaces",
			act: `
				root().append(document.createElementNS("http://www.w3.org/1999/xhtml", "BIG"),
					document.createElementNS("urn:x", "Foo:Bar"),
					document.createElementNS(null, "p"))
			`,
			known: nil,
		},
		{
			name: "attributes with a namespace",
			act: `
				root().setAttributeNS("http://www.w3.org/1999/xlink", "xlink:href", "z");
				root().setAttributeNS("urn:x", "y:w", "z")
			`,
			known: nil,
		},
		{
			name:  "a shadow root",
			act:   `root().attachShadow({ mode: "open" }).innerHTML = "<b>dark</b>"`,
			known: nil,
		},
		{
			name: "comments and instructions",
			act: `
				const said = document.createComment("one");
				document.body.prepend(said);
				said.data = "two";
				const told = document.createProcessingInstruction("sort", "by name");
				document.body.insertBefore(told, said);
				document.body.firstElementChild.append(said);
				document.documentElement.append(document.createComment("last"))
			`,
			known: nil,
		},
		{
			name:  "what an svg holds",
			act:   `one("", "<svg><g></g></svg>")`,
			known: nil,
		},
	} {
		t.Run(change.name, func(t *testing.T) {
			s := run(t, changedPage)
			loaded := &trees{s: s, apart: map[string]string{}}
			loaded.compare("the load")
			c := &trees{s: s, apart: map[string]string{}}

			s.eval("(() => {" + change.act + "; return 1; })()")
			s.rt.Frame()
			s.layout()
			c.compare("it")

			maps.DeleteFunc(c.apart, func(kind, _ string) bool {
				_, before := loaded.apart[kind]
				return before
			})
			c.check(t, change.known)
		})
	}
}

func TestTheTwoTreesOfALongPage(t *testing.T) {
	s := run(t, "<!DOCTYPE html><body>"+strings.Repeat("<i>x</i>", web.Elements+1))
	c := &trees{s: s, apart: map[string]string{}}

	c.compare("the load")

	c.check(t, []string{"left out: i"})
}
