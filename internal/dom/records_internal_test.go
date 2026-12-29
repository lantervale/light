package dom

import (
	"testing"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// kinOfTwo are two documents that share what they know of nodes.
func kinOfTwo() (*Runtime, *Runtime) {
	shared := newNumbers()

	return &Runtime{handles: newHandles(shared)}, &Runtime{handles: newHandles(shared)}
}

func TestANodeNothingIsKnownOfHasNoRecord(t *testing.T) {
	r, _ := kinOfTwo()
	n := webdom.NewElementNS(webdom.NamespaceHTML, "script")

	r.note(n, func(k *nodeRecord) { k.loose = false })
	if webdom.RecordOf(n) != nil {
		t.Error("a note that says nothing is kept")
	}

	number := r.ref(n)
	r.force(n, true)
	r.release(number)
	if !about(n).forced || r.number(n) != 0 {
		t.Errorf("a node no script holds any more is known as %+v", about(n))
	}

	r.force(n, false)
	if webdom.RecordOf(n) != nil {
		t.Errorf("with its last note gone a node is known as %+v", about(n))
	}
}

func TestANodeHasOneNumberForAKin(t *testing.T) {
	first, second := kinOfTwo()
	text := webdom.NewOfKind(webdom.KindText, "", "words")
	element := webdom.NewElementNS(webdom.NamespaceHTML, "p")

	number := first.ref(text)

	if number >= 0 || second.ref(text) != number {
		t.Errorf("a text is %d to one, %d to its kin", number, second.ref(text))
	}
	if first.ref(element) <= 0 || first.ref(nil) != 0 {
		t.Errorf("an element is %d, none is %d", first.ref(element), first.ref(nil))
	}
	if second.keeper(text) != first {
		t.Error("the node is kept by the one that asked for its number last")
	}
}

func TestADocumentOfOnesScriptsIsNoDocumentOfItsKins(t *testing.T) {
	first, second := kinOfTwo()
	document := webdom.NewOfKind(webdom.KindDocument, "", "")
	inside := webdom.NewElementNS(webdom.NamespaceHTML, "p")

	first.note(document, func(k *nodeRecord) { k.document = &made{xml: true} })
	first.note(inside, func(k *nodeRecord) { k.owner = document })

	if first.documentOf(document) == nil || first.ownerOf(inside) != document {
		t.Error("the one whose script made the document does not know it")
	}
	if second.documentOf(document) != nil || second.ownerOf(inside) != nil {
		t.Error("its kin takes the document for one of its own scripts'")
	}
}

func TestWhatOneAloneKnewGoesWithItAndTheRestStays(t *testing.T) {
	first, second := kinOfTwo()
	loader := &web.Loader{Frame: &web.Frame{}, Scripts: true}
	first.tree = loader.Local("https://site.test/", "", web.Links{}).Tree
	held := webdom.NewElementNS(webdom.NamespaceHTML, "script")
	alone := webdom.NewElementNS(webdom.NamespaceHTML, "script")
	others := webdom.NewElementNS(webdom.NamespaceHTML, "script")
	webdom.Append(held, alone)
	webdom.Append(held, others)
	first.ref(held)
	first.neverRuns(held)
	first.neverRuns(alone)
	second.neverRuns(others)

	first.unnoted()

	if !about(held).ran || !about(others).ran {
		t.Error("what a kin holds, or knew itself, was let go of")
	}
	if webdom.RecordOf(alone) != nil {
		t.Error("what the one that closed knew alone stays")
	}
}

func TestADocumentCountsItsNodesWhereverTheyAre(t *testing.T) {
	r, _ := kinOfTwo()
	r.tree = &web.Tree{}
	document := webdom.NewOfKind(webdom.KindDocument, "", "")
	r.note(document, func(k *nodeRecord) { k.document = &made{} })
	inside := webdom.NewElementNS(webdom.NamespaceHTML, "p")
	elsewhere := webdom.NewElementNS(webdom.NamespaceHTML, "p")
	webdom.Append(document, inside)
	for _, n := range []*webdom.Node{inside, elsewhere} {
		r.note(n, func(k *nodeRecord) { k.owner = document })
	}

	if all, within := r.documentOf(document).nodes, r.ownWithin(document); all != 2 || within != 1 {
		t.Errorf("%d nodes are of the document, %d in it, want 2 and 1", all, within)
	}

	number := r.ref(inside)
	if within := r.ownWithin(document); within != 0 {
		t.Errorf("a node a script holds is counted among those free: %d", within)
	}
	r.release(number)
	r.note(elsewhere, func(k *nodeRecord) { k.owner = nil })
	if all, within := r.documentOf(document).nodes, r.ownWithin(document); all != 1 || within != 1 {
		t.Errorf("with one gone to the page %d are of it, %d in it, want 1 and 1", all, within)
	}

	drop(inside)
	if all := r.documentOf(document).nodes; all != 0 {
		t.Errorf("with none left %d are of it", all)
	}
}

func TestACopyOfADocumentCountsItsOwnNodes(t *testing.T) {
	r, _ := kinOfTwo()
	r.tree = &web.Tree{}
	copied := webdom.NewOfKind(webdom.KindDocument, "", "")
	webdom.Append(copied, webdom.NewElementNS(webdom.NamespaceHTML, "p"))

	if _, err := r.register(copied, made{nodes: 7, lingered: 7, xml: true}); err != nil {
		t.Fatal(err)
	}

	of := r.documentOf(copied)
	if of.nodes != 1 || of.lingered != 0 || !of.xml {
		t.Errorf("the copy is %+v, want one node of its own", *of)
	}
}

func TestWhatATemplateHoldsIsOfTheTreeOfTheTemplate(t *testing.T) {
	r, _ := kinOfTwo()
	loader := &web.Loader{Frame: &web.Frame{}, Scripts: true}
	r.tree = loader.Local("https://site.test/", "", web.Links{}).Tree
	top := webdom.NewElementNS(webdom.NamespaceHTML, "div")
	outer, inner := r.tree.Element("template", ""), r.tree.Element("template", "")
	webdom.Append(top, outer)
	webdom.Append(r.tree.Content(outer), inner)
	alone := webdom.NewElementNS(webdom.NamespaceHTML, "p")

	outside := outsideTemplates(map[*webdom.Node]*Runtime{r.tree.Content(inner): r, r.tree.Content(outer): r, alone: r})

	if len(outside) != 2 || outside[top] != r || outside[alone] != r {
		t.Errorf("the trees are %v, want the one of the outer template and the one alone", outside)
	}
}
