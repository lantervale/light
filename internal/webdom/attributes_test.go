package webdom_test

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/lantervale/light/internal/webdom"
)

const (
	xlink = "http://www.w3.org/1999/xlink"
	xml   = "http://www.w3.org/XML/1998/namespace"
)

// parsed is the first element HTML's parser makes of markup.
func parsed(t *testing.T, markup string) *webdom.Node {
	t.Helper()
	nodes, err := html.ParseFragment(strings.NewReader(markup), webdom.NewElementNS(webdom.NamespaceHTML, "body"))
	if err != nil {
		t.Fatal(err)
	}

	return nodes[0]
}

func TestAttributesAreReadAsTheyWereWritten(t *testing.T) {
	use := webdom.FirstChild(parsed(t, `<svg><use ID="a" xlink:href="#b" xml:lang="en" x-own:c="d"></use></svg>`))

	got := slices.Collect(webdom.AttributesOf(use))

	want := []webdom.Attribute{
		{Name: "id", Value: "a"},
		{Namespace: xlink, Prefix: "xlink", Name: "xlink:href", Value: "#b"},
		{Namespace: xml, Prefix: "xml", Name: "xml:lang", Value: "en"},
		{Name: "x-own:c", Value: "d"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("the attributes are\n     %v\nwant %v", got, want)
	}
	for i, local := range []string{"id", "href", "lang", "x-own:c"} {
		if got[i].Local() != local {
			t.Errorf("%s has the local name %q, want %q", got[i].Name, got[i].Local(), local)
		}
	}
}

func TestReadingAttributesAllocatesNothing(t *testing.T) {
	n := parsed(t, `<p id="a" class="b c" title="d" data-e="f">text</p>`)
	found := 0

	allocated := testing.AllocsPerRun(100, func() {
		for a := range webdom.AttributesOf(n) {
			if a.Name == "title" {
				found++
			}
		}
	})

	if allocated != 0 || found == 0 {
		t.Errorf("reading four attributes allocates %v times, and finds the title %d times", allocated, found)
	}
}

func TestReadingAttributesWithAPrefixAllocatesNothing(t *testing.T) {
	use := webdom.FirstChild(parsed(t, `<svg><use xlink:href="#b" xlink:title="b" xml:lang="en"></use></svg>`))
	found := 0

	allocated := testing.AllocsPerRun(100, func() {
		for a := range webdom.AttributesOf(use) {
			if a.Name == "xlink:href" {
				found++
			}
		}
	})

	if allocated != 0 || found == 0 {
		t.Errorf("reading three attributes allocates %v times, and finds the link %d times", allocated, found)
	}
}

func TestAnAttributeOfNoNamespaceIsKnownByItsWholeName(t *testing.T) {
	n := parsed(t, `<p x-own:c="1">text</p>`)

	webdom.SetAttrNS(n, "", "x-own:c", "2")
	want := []webdom.Attribute{{Name: "x-own:c", Value: "2"}}
	if got := slices.Collect(webdom.AttributesOf(n)); !slices.Equal(got, want) {
		t.Errorf("the attributes are %v", got)
	}

	webdom.RemoveAttrNS(n, "", "x-own:c")
	if got := slices.Collect(webdom.AttributesOf(n)); len(got) != 0 {
		t.Errorf("taken off, the attribute leaves %v", got)
	}
}

func TestAnAttributeIsReplacedWhereItStandsUnderAnotherPrefix(t *testing.T) {
	n := webdom.NewElementNS("urn:x", "item")
	webdom.SetAttrNS(n, xlink, "xlink:href", "one")
	webdom.SetAttrNS(n, "", "size", "4")
	if value, has := webdom.AttrNS(n, xlink, "href"); !has || value != "one" {
		t.Errorf("the link is %q, %v", value, has)
	}

	webdom.ReplaceAttrNS(n, xlink, "l:href", "two")
	webdom.ReplaceAttrNS(n, "urn:y", "y:size", "5")

	want := []webdom.Attribute{
		{Namespace: xlink, Prefix: "l", Name: "l:href", Value: "two"},
		{Name: "size", Value: "4"},
	}
	if got := slices.Collect(webdom.AttributesOf(n)); !slices.Equal(got, want) {
		t.Errorf("the attributes are\n     %v\nwant %v", got, want)
	}
	if value, has := webdom.AttrNS(n, "urn:y", "size"); has {
		t.Errorf("a size of another namespace is %q", value)
	}
}

func TestAttributesAreGivenWholeInAnotherOrder(t *testing.T) {
	use := webdom.FirstChild(parsed(t, `<svg><use id="a" xlink:href="#b" class="k"></use></svg>`))
	backwards := slices.Collect(webdom.AttributesOf(use))
	slices.Reverse(backwards)

	webdom.SetAttributes(use, backwards)

	if got := slices.Collect(webdom.AttributesOf(use)); !slices.Equal(got, backwards) {
		t.Errorf("the attributes are\n     %v\nwant %v", got, backwards)
	}
	if value, has := webdom.AttrNS(use, xlink, "href"); !has || value != "#b" {
		t.Errorf("the link is %q, %v", value, has)
	}
}

func TestANodeThatIsNoElementHasNoAttributes(t *testing.T) {
	for _, kind := range []webdom.Kind{webdom.KindInstruction, webdom.KindText, webdom.KindDocument} {
		n := webdom.NewOfKind(kind, "name", "text")
		for a := range webdom.AttributesOf(n) {
			t.Errorf("a node of kind %d has the attribute %v", kind, a)
		}
		if value, has := webdom.Attr(n, "name"); has {
			t.Errorf("a node of kind %d has a name, %q", kind, value)
		}
	}
}

func TestADoctypesIdentifiersAreItsAttributes(t *testing.T) {
	doctype := webdom.NewOfKind(webdom.KindDoctype, "html", "")

	webdom.SetAttr(doctype, "system", "about:legacy-compat")

	if _, has := webdom.Attr(doctype, "public"); has {
		t.Error("a doctype has a public identifier that was not written")
	}
	if value, has := webdom.Attr(doctype, "system"); !has || value != "about:legacy-compat" {
		t.Errorf("the doctype's system identifier is %q, %v", value, has)
	}
}

func TestAttributesAreSetAndTakenOffByTheNameTheyAreWrittenWith(t *testing.T) {
	use := webdom.FirstChild(parsed(t, `<svg><use id="a" xlink:href="#b"></use></svg>`))

	webdom.SetAttr(use, "xlink:href", "#c")
	webdom.SetAttr(use, "class", "k")
	webdom.RemoveAttr(use, "id")

	want := []webdom.Attribute{
		{Namespace: xlink, Prefix: "xlink", Name: "xlink:href", Value: "#c"},
		{Name: "class", Value: "k"},
	}
	if got := slices.Collect(webdom.AttributesOf(use)); !slices.Equal(got, want) {
		t.Errorf("the attributes are\n     %v\nwant %v", got, want)
	}
	if value, has := webdom.Attr(use, "xlink:href"); !has || value != "#c" {
		t.Errorf("xlink:href is %q, %v", value, has)
	}
	if value, has := webdom.Attr(use, "href"); has {
		t.Errorf("href is %q, of the attribute with a prefix", value)
	}
}

func TestAttributesOfANamespaceAreKnownByTheirLocalName(t *testing.T) {
	n := webdom.NewElementNS("urn:x", "item")

	webdom.SetAttrNS(n, xlink, "xlink:href", "one")
	webdom.SetAttrNS(n, xlink, "other:href", "two")
	webdom.SetAttrNS(n, "urn:y", "y:size", "3")
	webdom.SetAttrNS(n, "", "size", "4")

	want := []webdom.Attribute{
		{Namespace: xlink, Prefix: "xlink", Name: "xlink:href", Value: "two"},
		{Namespace: "urn:y", Prefix: "y", Name: "y:size", Value: "3"},
		{Name: "size", Value: "4"},
	}
	if got := slices.Collect(webdom.AttributesOf(n)); !slices.Equal(got, want) {
		t.Errorf("the attributes are\n     %v\nwant %v", got, want)
	}

	webdom.RemoveAttrNS(n, "urn:y", "size")
	webdom.RemoveAttrNS(n, xlink, "none")
	if got := slices.Collect(webdom.AttributesOf(n)); !slices.Equal(got, []webdom.Attribute{want[0], want[2]}) {
		t.Errorf("without y:size the attributes are %v", got)
	}
}
