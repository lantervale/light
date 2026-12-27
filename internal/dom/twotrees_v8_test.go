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

	"golang.org/x/net/html"

	"github.com/lantervale/ember/ui"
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

func (c *trees) differf(kind string, n *html.Node, format string, args ...any) {
	if _, known := c.apart[kind]; known {
		return
	}
	where := "<" + n.Data + ">"
	if n.Type == html.TextNode {
		where = "text " + strconv.Quote(n.Data)
	}
	if n.Parent != nil {
		where += " in <" + n.Parent.Data + ">"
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
	places := map[*html.Node]int{}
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
func (c *trees) under(n *html.Node) {
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		if k.Type != html.ElementNode {
			continue
		}

		c.element(k)
	}
}

func (c *trees) element(n *html.Node) {
	tree := c.s.page.Tree
	u := tree.Node(n)
	if u == nil || u.Parent() == tree.Head() {
		c.differf("left out: "+n.Data, n, "ui has none")
		return
	}
	if back := tree.Of(u); back != n {
		c.differf("not found back", n, "ui's element is not known as its own")
	}
	if u.TagName() != n.Data {
		c.differf("tag name", n, "ui's is %q", u.TagName())
	}
	c.attributes(n, u)

	if n.Namespace == "svg" || n.Data == "iframe" || n.Data == "canvas" {
		if n.FirstChild != nil && len(u.Children()) == 0 {
			c.differf("content left out: "+n.Data, n, "ui has none of what it holds")
		}
		return
	}

	c.children(n, u)
	c.under(n)
}

func (c *trees) attributes(n *html.Node, u *ui.Node) {
	written := map[string]bool{}
	for _, a := range n.Attr {
		name := a.Key
		if a.Namespace != "" {
			name = a.Namespace + ":" + name
		}
		written[name] = true

		got, has := u.Attr(name)
		switch {
		case !has && strings.TrimSpace(a.Val) == "":
			c.differf("empty attribute lost: "+name, n, "%s=%q", name, a.Val)
		case !has:
			c.differf("attribute lost: "+name, n, "%s=%q", name, a.Val)
		case got != a.Val:
			c.differf("attribute changed: "+name, n, "%s=%q is %q in ui", name, a.Val, got)
		}
	}

	for _, a := range u.Attrs() {
		if !written[a.Name] {
			c.differf("attribute added: "+a.Name, n, "ui has %s=%q", a.Name, a.Value)
		}
	}
	for _, name := range []string{"id", "class", "style"} {
		if got, _ := u.Attr(name); got != "" && !written[name] {
			c.differf("attribute added: "+name, n, "ui has %s=%q", name, got)
		}
	}
}

// children compares what n holds, but its comments, with what ui's element
// holds: the same nodes, in the same order.
func (c *trees) children(n *html.Node, u *ui.Node) {
	tree := c.s.page.Tree
	var want []*ui.Node
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		if k.Type != html.ElementNode && k.Type != html.TextNode {
			continue
		}

		shown := tree.Node(k)
		if k.Type == html.TextNode {
			c.text(k, shown)
		}
		if shown != nil && shown.Parent() != tree.Head() {
			want = append(want, shown)
		}
	}

	got := u.Children()
	if slices.Equal(got, want) {
		return
	}
	for _, k := range got {
		if !slices.Contains(want, k) {
			c.differf("added under "+n.Data+": "+k.TagName(), n, "ui holds a <%s> the page does not have there", k.TagName())
		}
	}
	for _, k := range want {
		if slices.Contains(got, k) {
			continue
		}
		c.differf("elsewhere under "+n.Data+": "+k.TagName(), n, "ui does not hold its <%s> there", k.TagName())
	}
}

func (c *trees) text(k *html.Node, shown *ui.Node) {
	switch {
	case shown == nil:
		c.differf("text left out of "+k.Parent.Data, k, "ui has none")
	case shown.Text() != k.Data:
		c.differf("text changed", k, "ui's is %q", shown.Text())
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

// knownAtLoad are the differences of changedPage as it loads.
func knownAtLoad() []string {
	return []string{
		"added under head: div",
		"elsewhere under html: div",
		"left out: script",
		"left out: style",
		"left out: title",
		"tag name",
		"text left out of html",
	}
}

func TestTheTwoTreesAfterALoad(t *testing.T) {
	s := run(t, changedPage)
	c := &trees{s: s, apart: map[string]string{}}

	c.compare("the load")

	c.check(t, knownAtLoad())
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

	c.check(t, append(knownAtLoad(),
		"added under table: tbody",
		"added under tbody: tr",
		"attribute changed: class",
		"attribute lost: autofocus",
		"attribute lost: href",
		"content left out: canvas",
		"content left out: iframe",
		"content left out: svg",
		"elsewhere under table: tr",
		"empty attribute lost: autofocus",
		"empty attribute lost: class",
		"empty attribute lost: href",
		"empty attribute lost: id",
		"empty attribute lost: style",
		"left out: audio",
		"left out: embed",
		"left out: link",
		"left out: meta",
		"left out: noscript",
		"left out: object",
		"left out: rect",
		"left out: template",
		"left out: video",
		"order",
	))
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
			known: []string{"added under table: tbody", "elsewhere under table: tr"},
		},
		{
			name: "a row before a table's row",
			act: `
				one("", "<table></table>");
				const t = root().querySelector("table");
				t.append(document.createElement("tr"));
				t.insertBefore(document.createElement("tr"), t.firstChild)
			`,
			known: []string{"added under table: tbody", "elsewhere under table: tr", "order"},
		},
		{
			name: "a caption before a table's row",
			act: `
				one("", "<table></table>");
				const t = root().querySelector("table");
				t.append(document.createElement("tr"));
				t.insertBefore(document.createElement("caption"), t.firstChild)
			`,
			known: []string{"added under table: tbody", "elsewhere under table: tr", "order"},
		},
		{
			name: "a row taken out of its table",
			act: `
				one("", "<table></table>");
				const t = root().querySelector("table");
				t.append(document.createElement("tr"));
				t.firstChild.remove()
			`,
			known: []string{"added under table: tbody"},
		},
		{
			name: "a row moved from its tbody to its table",
			act: `
				one("", "<table><tr></table>");
				const t = root().querySelector("table");
				t.append(t.querySelector("tr"))
			`,
			known: []string{"added under tbody: tr", "elsewhere under table: tr"},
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
			known: []string{"left out: body"},
		},
		{
			name: "another html",
			act: `
				const h = document.createElement("html");
				h.innerHTML = "<head></head><body>new</body>";
				document.documentElement.replaceWith(h)
			`,
			known: []string{"left out: html"},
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
			known: []string{"attribute lost: urn:x:y:w", "attribute lost: xlink:href"},
		},
		{
			name:  "a shadow root",
			act:   `root().attachShadow({ mode: "open" }).innerHTML = "<b>dark</b>"`,
			known: nil,
		},
		{
			name:  "what an svg holds",
			act:   `one("", "<svg><g></g></svg>")`,
			known: []string{"content left out: svg"},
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
	s := run(t, "<!DOCTYPE html><body>"+strings.Repeat("<i>x</i>", 9000))
	c := &trees{s: s, apart: map[string]string{}}

	c.compare("the load")

	c.check(t, []string{"elsewhere under html: div", "left out: i", "tag name", "text left out of i"})
}
