package webdom_test

import (
	"strings"
	"testing"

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
		nodes, err := webdom.ParseFragment(`<td>words</td>`, webdom.Within{Name: within}, true)
		if err != nil || len(nodes) != 1 {
			t.Fatalf("in a %s, %d nodes, %v", within, len(nodes), err)
		}
		if got := webdom.TagName(nodes[0]); got != want {
			t.Errorf("in a %s a cell is %q, want %q", within, got, want)
		}
	}
}

func TestAFragmentIsParsedInTheNamespaceOfWhatHoldsIt(t *testing.T) {
	for _, c := range []struct{ namespace, within, markup, name, of string }{
		{webdom.NamespaceSVG, "g", "<clippath/>", "clipPath", webdom.NamespaceSVG},
		{webdom.NamespaceSVG, "g", "<p>", "p", webdom.NamespaceHTML},
		{webdom.NamespaceSVG, "foreignObject", "<circle/>", "circle", webdom.NamespaceHTML},
		{webdom.NamespaceMathML, "math", "<mi>x</mi>", "mi", webdom.NamespaceMathML},
		{webdom.NamespaceHTML, "div", "<circle/>", "circle", webdom.NamespaceHTML},
		{"urn:own", "own", "<circle/>", "circle", webdom.NamespaceHTML},
		{webdom.NamespaceHTML, "head", "<b>", "b", webdom.NamespaceHTML},
	} {
		within := webdom.WithinOf(webdom.NewElementNS(c.namespace, c.within))

		nodes, err := webdom.ParseFragment(c.markup, within, true)

		if err != nil || len(nodes) != 1 {
			t.Fatalf("%s in %v: %d nodes, %v", c.markup, within, len(nodes), err)
		}
		if name, of := webdom.TagName(nodes[0]), webdom.NamespaceOf(nodes[0]); name != c.name || of != c.of {
			t.Errorf("%s in %v is a %s of %s", c.markup, within, name, of)
		}
	}
}

func TestAFragmentInAForeignElementIsNotReadByTheNameHTMLHasForIt(t *testing.T) {
	names := []string{
		"template", "html", "head", "body", "frameset", "form",
		"table", "caption", "colgroup", "tbody", "thead", "tfoot", "tr", "td",
	}
	for _, namespace := range []string{webdom.NamespaceSVG, webdom.NamespaceMathML} {
		for _, name := range names {
			within := webdom.Within{Name: name, Namespace: namespace}

			nodes, err := webdom.ParseFragment("<b></b>words<td></td>", within, true)

			if err != nil || len(nodes) != 3 {
				t.Errorf("in %v: %d nodes, %v", within, len(nodes), err)
				continue
			}
			bold, words, cell := nodes[0], nodes[1], nodes[2]
			if webdom.NamespaceOf(bold) != webdom.NamespaceHTML || webdom.Text(words) != "words" {
				t.Errorf("in %v: %q of %q, then %q", within, webdom.TagName(bold), webdom.NamespaceOf(bold), webdom.Text(words))
			}
			if webdom.TagName(cell) != "td" || webdom.NamespaceOf(cell) != namespace {
				t.Errorf("in %v: the cell is %q of %q", within, webdom.TagName(cell), webdom.NamespaceOf(cell))
			}
		}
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

func TestAnElementIsKnownByItsNameAndNamespace(t *testing.T) {
	for _, c := range []struct {
		space, tag string
		html, svg  bool
	}{
		{webdom.NamespaceHTML, "title", true, false},
		{webdom.NamespaceHTML, "TITLE", false, false},
		{webdom.NamespaceSVG, "title", false, true},
		{webdom.NamespaceMathML, "title", false, false},
		{"", "title", false, false},
	} {
		n := webdom.NewElementNS(c.space, c.tag)
		if html, svg := webdom.IsHTML(n, webdom.Title), webdom.IsSVG(n, webdom.Title); html != c.html || svg != c.svg {
			t.Errorf("%s of %q is HTML's title %v, SVG's %v", c.tag, c.space, html, svg)
		}
	}
}
