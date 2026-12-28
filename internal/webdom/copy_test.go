package webdom_test

import (
	"slices"
	"testing"

	"github.com/lantervale/light/internal/webdom"
)

func TestACopyIsAsItsNodeAndHoldsNothing(t *testing.T) {
	box := parsed(t, `<div id="box"><svg id="a" xlink:href="#b"><title>x</title></svg></div>`)
	svg := webdom.FirstChild(box)

	made := webdom.CopyOf(svg)

	if webdom.KindOf(made) != webdom.KindElement || webdom.TagName(made) != "svg" ||
		webdom.NamespaceOf(made) != webdom.NamespaceSVG || webdom.AtomOf(made) != webdom.AtomOf(svg) {
		t.Errorf("the copy is a %s of %q", webdom.TagName(made), webdom.NamespaceOf(made))
	}
	if webdom.Parent(made) != nil || webdom.FirstChild(made) != nil || webdom.NextSibling(made) != nil {
		t.Error("the copy is in a node, or holds one")
	}
	want := slices.Collect(webdom.AttributesOf(svg))
	if got := slices.Collect(webdom.AttributesOf(made)); !slices.Equal(got, want) {
		t.Errorf("the copy has the attributes %v, want %v", got, want)
	}

	webdom.SetAttr(made, "id", "other")

	if id, _ := webdom.Attr(svg, "id"); id != "a" {
		t.Errorf("a change of the copy gave its node the id %q", id)
	}
}

func TestACopyKeepsTheKindAndTheWords(t *testing.T) {
	for _, n := range []*webdom.Node{
		webdom.NewOfKind(webdom.KindInstruction, "xml-stylesheet", `href="a"`),
		webdom.NewOfKind(webdom.KindCDATA, "", "a < b"),
		webdom.NewOfKind(webdom.KindDoctype, "html", ""),
	} {
		made := webdom.CopyOf(n)
		if webdom.KindOf(made) != webdom.KindOf(n) || webdom.TagName(made) != webdom.TagName(n) ||
			webdom.Text(made) != webdom.Text(n) {
			t.Errorf("the copy of a node of kind %d is of kind %d, named %q, and says %q", webdom.KindOf(n),
				webdom.KindOf(made), webdom.TagName(made), webdom.Text(made))
		}
	}
}
