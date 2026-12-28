package webdom_test

import (
	"strings"
	"testing"

	"golang.org/x/net/html/atom"

	"github.com/lantervale/light/internal/webdom"
)

func TestANodeSaysWhatItIs(t *testing.T) {
	for _, c := range []struct {
		name             string
		node             *webdom.Node
		kind             webdom.Kind
		tag, space, text string
	}{
		{"an element", webdom.NewElementNS(webdom.NamespaceHTML, "p"), webdom.KindElement, "p", webdom.NamespaceHTML, ""},
		{"one of SVG", webdom.NewElementNS(webdom.NamespaceSVG, "linearGradient"), webdom.KindElement, "linearGradient",
			webdom.NamespaceSVG, ""},
		{"one of MathML", webdom.NewElementNS(webdom.NamespaceMathML, "mi"), webdom.KindElement, "mi",
			webdom.NamespaceMathML, ""},
		{"one of another", webdom.NewElementNS("urn:x", "item"), webdom.KindElement, "item", "urn:x", ""},
		{"one of none", webdom.NewElementNS("", "item"), webdom.KindElement, "item", "", ""},
		{"a text", webdom.NewOfKind(webdom.KindText, "", "words"), webdom.KindText, "", "", "words"},
		{"a CDATA section", webdom.NewOfKind(webdom.KindCDATA, "", "a < b"), webdom.KindCDATA, "", "", "a < b"},
		{"a comment", webdom.NewOfKind(webdom.KindComment, "", "note"), webdom.KindComment, "", "", "note"},
		{"an instruction", webdom.NewOfKind(webdom.KindInstruction, "xml-stylesheet", `href="a"`),
			webdom.KindInstruction, "xml-stylesheet", "", `href="a"`},
		{"a doctype", webdom.NewOfKind(webdom.KindDoctype, "html", ""), webdom.KindDoctype, "html", "", ""},
		{"a document", webdom.NewOfKind(webdom.KindDocument, "", ""), webdom.KindDocument, "", "", ""},
	} {
		if got := webdom.KindOf(c.node); got != c.kind {
			t.Errorf("%s is of kind %d, want %d", c.name, got, c.kind)
		}
		if got := webdom.TagName(c.node); got != c.tag {
			t.Errorf("%s is named %q, want %q", c.name, got, c.tag)
		}
		if got := webdom.NamespaceOf(c.node); got != c.space {
			t.Errorf("%s is of the namespace %q, want %q", c.name, got, c.space)
		}
		if got := webdom.Text(c.node); got != c.text {
			t.Errorf("%s has the text %q, want %q", c.name, got, c.text)
		}
	}
}

func TestAParsedElementIsKnownByItsAtomInSVGToo(t *testing.T) {
	made := webdom.NewParsedElement(webdom.NamespaceSVG, "title")
	parsed := webdom.FirstChild(parsed(t, `<svg><title>words</title></svg>`))

	if webdom.AtomOf(made) != atom.Title || webdom.AtomOf(parsed) != atom.Title {
		t.Errorf("a title of SVG is the atom %v made, %v parsed", webdom.AtomOf(made), webdom.AtomOf(parsed))
	}
	if got := webdom.AtomOf(webdom.NewParsedElement("urn:x", "title")); got != 0 {
		t.Errorf("a title of another namespace is the atom %v", got)
	}
}

func TestATextIsBothKindsOfText(t *testing.T) {
	for _, c := range []struct {
		kind webdom.Kind
		text bool
	}{
		{webdom.KindText, true}, {webdom.KindCDATA, true}, {webdom.KindComment, false}, {webdom.KindDocument, false},
	} {
		if got := webdom.IsText(webdom.NewOfKind(c.kind, "", "x")); got != c.text {
			t.Errorf("a node of kind %d is a text: %v, want %v", c.kind, got, c.text)
		}
	}
}

// line is the tags of what parent holds, in order, read forwards, and then
// backwards.
func line(parent *webdom.Node) string {
	var onwards, back []string
	for n := webdom.FirstChild(parent); n != nil; n = webdom.NextSibling(n) {
		onwards = append(onwards, webdom.TagName(n))
	}
	for n := webdom.LastChild(parent); n != nil; n = webdom.PreviousSibling(n) {
		back = append(back, webdom.TagName(n))
	}

	return strings.Join(onwards, " ") + " | " + strings.Join(back, " ")
}

func TestNodesArePlacedWhereTheyAreSaidToBe(t *testing.T) {
	parent := webdom.NewElementNS(webdom.NamespaceHTML, "table")
	a := webdom.NewElementNS(webdom.NamespaceHTML, "a")
	b := webdom.NewElementNS(webdom.NamespaceHTML, "b")
	c := webdom.NewElementNS(webdom.NamespaceHTML, "c")

	webdom.Append(parent, a)
	webdom.Append(parent, c)
	webdom.InsertBefore(parent, b, c)
	if got := line(parent); got != "a b c | c b a" {
		t.Errorf("the table holds %s", got)
	}

	webdom.Remove(b)
	if got := line(parent); got != "a c | c a" {
		t.Errorf("without b the table holds %s", got)
	}
	if webdom.Parent(b) != nil || webdom.Parent(a) != parent {
		t.Error("a node taken out still has a parent, or one that stayed has none")
	}

	webdom.InsertBefore(parent, b, nil)
	if got := line(parent); got != "a c b | b c a" {
		t.Errorf("with b put before none the table holds %s", got)
	}

	webdom.Append(parent, a)
	if got := line(parent); got != "c b a | a b c" {
		t.Errorf("with a moved to its end the table holds %s", got)
	}
}

func TestANodePutBeforeItselfStaysWhereItIs(t *testing.T) {
	parent := webdom.NewElementNS(webdom.NamespaceHTML, "table")
	a := webdom.NewElementNS(webdom.NamespaceHTML, "a")
	b := webdom.NewElementNS(webdom.NamespaceHTML, "b")
	webdom.Append(parent, a)
	webdom.Append(parent, b)

	webdom.InsertBefore(parent, a, a)
	if webdom.NextSibling(a) == a {
		t.Fatal("the node is the one after itself")
	}
	webdom.InsertBefore(parent, b, b)

	if got := line(parent); got != "a b | b a" {
		t.Errorf("the table holds %s", got)
	}
}

func TestAPageIsParsedWithItsScriptsRunningOrNot(t *testing.T) {
	for _, scripts := range []bool{true, false} {
		page, err := webdom.Parse(`<!DOCTYPE html><noscript><p>words</p></noscript>`, scripts)
		if err != nil {
			t.Fatal(err)
		}

		html := webdom.LastChild(page)
		head := webdom.FirstChild(html)
		if scripts {
			held := webdom.FirstChild(webdom.FirstChild(head))
			if !webdom.IsText(held) || webdom.Text(held) != "<p>words</p>" {
				t.Errorf("with scripts, the noscript holds %q", webdom.Text(held))
			}
			continue
		}
		if got := line(webdom.LastChild(html)); got != "p | p" {
			t.Errorf("without scripts, the body holds %s", got)
		}
	}
}

func TestAFragmentIsParsedAsWhatAnElementHolds(t *testing.T) {
	for within, want := range map[string]string{"tr": "td", "div": ""} {
		nodes, err := webdom.ParseFragment(`<td>words</td>`, within, true)
		if err != nil || len(nodes) != 1 {
			t.Fatalf("in a %s, %d nodes, %v", within, len(nodes), err)
		}
		if got := webdom.TagName(nodes[0]); got != want {
			t.Errorf("in a %s a cell is %q, want %q", within, got, want)
		}
	}
}

func TestANodeIsWrittenAsItsMarkup(t *testing.T) {
	const markup = `<svg viewBox="0 0 4 4"><path d="M0 0h4"></path><text>a &lt; b</text></svg>`
	var out strings.Builder

	if err := webdom.Render(&out, parsed(t, markup)); err != nil || out.String() != markup {
		t.Errorf("the svg is written %s, %v\nwant %s", out.String(), err, markup)
	}
}

func TestANodeWithNoParentIsRemovedAsNothing(t *testing.T) {
	alone := webdom.NewElementNS(webdom.NamespaceHTML, "p")

	webdom.Remove(alone)

	if webdom.Parent(alone) != nil {
		t.Error("a node alone has a parent")
	}
}

func TestSetTextGivesATextItsWords(t *testing.T) {
	words := webdom.NewOfKind(webdom.KindText, "", "one")

	webdom.SetText(words, "two")

	if got := webdom.Text(words); got != "two" {
		t.Errorf("the text is %q", got)
	}
}

func TestAnElementOfHTMLIsKnownByItsAtom(t *testing.T) {
	for _, c := range []struct {
		space, tag string
		want       atom.Atom
	}{
		{webdom.NamespaceHTML, "table", atom.Table}, {webdom.NamespaceHTML, "own-thing", 0},
		{webdom.NamespaceSVG, "svg", atom.Svg}, {webdom.NamespaceSVG, "circle", 0}, {"", "table", 0},
		{webdom.NamespaceSVG, "title", 0},
	} {
		if got := webdom.AtomOf(webdom.NewElementNS(c.space, c.tag)); got != c.want {
			t.Errorf("%s of %q is the atom %v, want %v", c.tag, c.space, got, c.want)
		}
	}
}
