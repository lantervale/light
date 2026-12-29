package webdom_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lantervale/ember/dom"

	"github.com/lantervale/light/internal/webdom"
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
		markup, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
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
	root, err := webdom.Parse(markup, true)
	if err != nil {
		t.Fatal(err)
	}

	want := saidByTheDoor(root)
	got := saidByEmber(webdom.Turned(root))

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

// saidByTheDoor is a line for each node of the parser's tree, in the order of the
// page: its depth, what it is, and its attributes.
func saidByTheDoor(root *webdom.Node) []string {
	var lines []string
	var walk func(n *webdom.Node, depth int)
	walk = func(n *webdom.Node, depth int) {
		line := said(depth, int(webdom.KindOf(n)), webdom.NamespaceOf(n), webdom.TagName(n), webdom.Text(n))
		met := map[[2]string]bool{}
		for a := range webdom.AttributesOf(n) {
			key := [2]string{a.Namespace, a.Local()}
			if !met[key] {
				line += attribute(a.Namespace, a.Prefix, a.Name, a.Value)
			}
			met[key] = true
		}
		lines = append(lines, line)

		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			walk(c, depth+1)
		}
	}
	walk(root, 0)

	return lines
}

// saidByEmber is the same of ember's.
func saidByEmber(root *dom.Node) []string {
	kinds := map[dom.Kind]webdom.Kind{
		dom.KindElement: webdom.KindElement, dom.KindText: webdom.KindText, dom.KindComment: webdom.KindComment,
		dom.KindDoctype: webdom.KindDoctype, dom.KindDocument: webdom.KindDocument,
		dom.KindInstruction: webdom.KindInstruction, dom.KindCDATA: webdom.KindCDATA,
	}

	var lines []string
	var walk func(n *dom.Node, depth int)
	walk = func(n *dom.Node, depth int) {
		kind := kinds[dom.KindOf(n)]
		name, text := n.TagName(), ""
		switch kind {
		case webdom.KindText, webdom.KindCDATA, webdom.KindComment:
			name, text = "", n.Text()
		case webdom.KindInstruction:
			text = n.Text()
		case webdom.KindDocument:
			name = ""
		}
		line := said(depth, int(kind), dom.NamespaceOf(n), name, text)
		for a := range dom.AttributesOf(n) {
			line += attribute(a.Namespace, a.Prefix, a.Name, a.Value)
		}
		lines = append(lines, line)

		holds := n
		if content := dom.ContentOf(n); content != nil {
			holds = content
		}
		for c := dom.FirstChild(holds); c != nil; c = dom.NextSibling(c) {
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

func TestWhatATemplateHoldsIsItsContentWhenTurned(t *testing.T) {
	template := webdom.Turned(parsed(t, `<template><p>in</p><template>deeper</template></template>`))

	content := dom.ContentOf(template)
	if dom.FirstChild(template) != nil || content == nil {
		t.Fatal("what the template holds is its child")
	}
	inner := dom.LastChild(content)
	if got := dom.ContentOf(inner); got == nil || got.Text() != "deeper" {
		t.Errorf("the template in it holds %v", got)
	}
}

func TestOfAnAttributeWrittenTwiceTheFirstCountsWhenTurned(t *testing.T) {
	n := webdom.Turned(parsed(t, `<p id=one class=a id=two class=b title=x title=y>`))

	if title, _ := n.Attr("title"); n.ID() != "one" || !n.HasClass("a") || n.HasClass("b") || title != "x" {
		t.Errorf("it is %s", saidByEmber(n)[0])
	}
}

func TestATurnedInstructionAndCDATASayWhatTheyDid(t *testing.T) {
	holder := webdom.NewElementNS("urn:x", "item")
	webdom.Append(holder, webdom.NewOfKind(webdom.KindInstruction, "xml-stylesheet", `href="a.css"`))
	webdom.Append(holder, webdom.NewOfKind(webdom.KindCDATA, "", "a < b"))

	want := saidByTheDoor(holder)
	got := saidByEmber(webdom.Turned(holder))

	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("they are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
