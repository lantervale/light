package webdom //nolint:testpackage // turns the parser's tree itself, which Parse keeps to itself

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// TestATurnedPageSaysWhatTheParserMade holds the two trees of a page against
// each other, node by node. LIGHT_TURN_PAGES names a folder of pages to read as
// well as these.
func TestATurnedPageSaysWhatTheParserMade(t *testing.T) {
	pages := map[string]string{
		"nothing":      "",
		"a whole page": `<!doctype html><html lang=en><head><title>a &amp; b</title><body class="x y" id=top>text`,
		"an old doctype": `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN"
			"http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd"><p>`,
		"a system one": `<!DOCTYPE html SYSTEM "about:legacy-compat"><p>`,
		"comments":     `<!-- first --><!doctype html><p>a<!-- in -->b</p><!-- last -->`,
		"a drawing": `<svg viewBox="0 0 1 1" xmlns:xlink="http://www.w3.org/1999/xlink"><title>t</title>
			<linearGradient id=g /><use xlink:href="#g" xml:lang=en />
			<foreignObject><div>x</div></foreignObject></svg>`,
		"mathematics": `<math definitionurl=u><mi mathvariant=bold>x</mi>
			<annotation-xml encoding="text/html"><p>y</annotation-xml></math>`,
		"a bare table": `<table><tr><td>1<td>2</table><table><col><tr><td>3</table>`,
		"own names":    `<x-card data-A=1 onclick="go()" style="color: red; --own: 1"><marquee>m</marquee></x-card>`,
		"raw texts": `<style>p > a { }</style><script>if (a < b) { }</script><textarea><b></textarea>
			<noscript><p>no</p></noscript>`,
		"templates":        `<template><tr><td>1</td></tr><template>2</template></template><p>after`,
		"empty values":     `<input disabled value="" class="" id="" style="">`,
		"a name twice":     `<p id=one id=two class=a class=b>`,
		"links among text": `<p>a <a href=x>b</a> <b>c<i>d</b>e</i>`,
	}
	for name, markup := range pages {
		t.Run(name, func(t *testing.T) { sameWhenTurned(t, markup) })
	}

	kept, err := filepath.Glob("../dom/testdata/*.html")
	if err != nil || len(kept) == 0 {
		t.Fatalf("no pages of internal/dom: %v", err)
	}
	for _, file := range append(kept, pagesUnder(t, os.Getenv("LIGHT_TURN_PAGES"))...) {
		markup, failed := os.ReadFile(file)
		if failed != nil {
			t.Fatal(failed)
		}
		t.Run(filepath.Base(file), func(t *testing.T) { sameWhenTurned(t, string(markup)) })
	}
}

func pagesUnder(t *testing.T, folder string) []string {
	t.Helper()
	if folder == "" {
		return nil
	}

	var pages []string
	err := filepath.WalkDir(folder, func(path string, _ os.DirEntry, err error) error {
		if filepath.Ext(path) == ".html" {
			pages = append(pages, path)
		}

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return pages
}

func sameWhenTurned(t *testing.T, markup string) {
	t.Helper()
	root, err := html.ParseWithOptions(strings.NewReader(markup), html.ParseOptionEnableScripting(true))
	if err != nil {
		t.Fatal(err)
	}

	want := saidByTheParser(root)
	got := saidByEmber(turned(root))

	for i := range max(len(want), len(got)) {
		if i >= len(want) || i >= len(got) || want[i] != got[i] {
			t.Fatalf("node %d of %d is\n     %s\nwant %s", i, len(want), at(got, i), at(want, i))
		}
	}
}

func at(lines []string, i int) string {
	if i < len(lines) {
		return lines[i]
	}

	return "none"
}

// saidByTheParser is a line for each node of the parser's tree, in the order of the
// page: its depth, what it is, and its attributes, of those written twice the first.
func saidByTheParser(root *html.Node) []string {
	kinds := map[html.NodeType]Kind{ //nolint:exhaustive // the parser's trees have no others
		html.ElementNode: KindElement, html.TextNode: KindText, html.CommentNode: KindComment,
		html.DoctypeNode: KindDoctype, html.DocumentNode: KindDocument,
	}
	spaces := map[string]string{"": NamespaceHTML, "svg": NamespaceSVG, "math": NamespaceMathML}
	prefixes := map[string]string{"xlink": xlinkAddress, "xml": xmlAddress, "xmlns": xmlnsAddress}

	var lines []string
	var walk func(n *html.Node, depth int)
	walk = func(n *html.Node, depth int) {
		space, name, text := "", n.Data, ""
		switch n.Type { //nolint:exhaustive // the others have their name alone
		case html.ElementNode:
			space = spaces[n.Namespace]
		case html.TextNode, html.CommentNode:
			name, text = "", n.Data
		case html.DocumentNode:
			name = ""
		}
		line := said(depth, int(kinds[n.Type]), space, name, text)
		met := map[[2]string]bool{}
		for _, a := range n.Attr {
			key := [2]string{a.Namespace, a.Key}
			if met[key] {
				continue
			}
			met[key] = true
			written := a.Key
			if a.Namespace != "" {
				written = a.Namespace + ":" + a.Key
			}
			line += attribute(prefixes[a.Namespace], a.Namespace, written, a.Val)
		}
		lines = append(lines, line)

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, depth+1)
		}
	}
	walk(root, 0)

	return lines
}

// saidByEmber is the same of the nodes it was turned into.
func saidByEmber(root *Node) []string {
	var lines []string
	var walk func(n *Node, depth int)
	walk = func(n *Node, depth int) {
		line := said(depth, int(KindOf(n)), NamespaceOf(n), TagName(n), Text(n))
		for a := range AttributesOf(n) {
			line += attribute(a.Namespace, a.Prefix, a.Name, a.Value)
		}
		lines = append(lines, line)

		holds := n
		if content := ContentOf(n); content != nil {
			holds = content
		}
		for c := FirstChild(holds); c != nil; c = NextSibling(c) {
			walk(c, depth+1)
		}
	}
	walk(root, 0)

	return lines
}

func said(depth, kind int, namespace, name, text string) string {
	return fmt.Sprintf("%s%d {%s}%s %q", strings.Repeat(" ", depth), kind, namespace, name, text)
}

func attribute(namespace, prefix, name, value string) string {
	return fmt.Sprintf(" {%s|%s}%s=%q", namespace, prefix, name, value)
}

func firstOf(t *testing.T, markup string) *Node {
	t.Helper()
	nodes, err := ParseFragment(markup, Within{Name: "body"}, true)
	if err != nil {
		t.Fatal(err)
	}

	return nodes[0]
}

func TestWhatATemplateHoldsIsItsContent(t *testing.T) {
	template := firstOf(t, `<template><p>in</p><template>deeper</template></template>`)

	content := ContentOf(template)
	if FirstChild(template) != nil || content == nil {
		t.Fatal("what the template holds is its child")
	}
	inner := LastChild(content)
	if got := ContentOf(inner); got == nil || got.Text() != "deeper" {
		t.Errorf("the template in it holds %v", got)
	}
}

func TestOfAnAttributeWrittenTwiceTheFirstCounts(t *testing.T) {
	n := firstOf(t, `<p id=one class=a id=two class=b title=x title=y>`)

	if title, _ := Attr(n, "title"); n.ID() != "one" || !n.HasClass("a") || n.HasClass("b") || title != "x" {
		t.Errorf("it is %s", saidByEmber(n)[0])
	}
}

func TestAPageIsReadUpToSoManyElements(t *testing.T) {
	const page = `<title>t</title><div><p>1</p><script></script><p>2<b>3</b> on</p><p>4</p></div><p>5</p>after`

	for most, want := range map[int]string{
		4:  "123 on|b",
		5:  "123 on4|p",
		6:  "whole",
		-1: "whole",
	} {
		root, last, err := ParseUpTo(page, true, most)
		if err != nil {
			t.Fatal(err)
		}
		got := "whole"
		if last != nil {
			got = LastChild(LastChild(root)).Text() + "|" + TagName(last)
		}
		if got != want {
			t.Errorf("up to %d elements it is %q, want %q", most, got, want)
		}
	}
}
