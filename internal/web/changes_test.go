package web_test

import (
	"testing"

	"golang.org/x/net/html"

	"github.com/lantervale/light/internal/webdom"
)

func TestATreeCountsWhatChangesIt(t *testing.T) {
	tree := treeOf(`<div id="box" class="a" lang="en">text</div>`)
	box := tree.ByID("box")
	added := tree.Element("p", "")

	for _, c := range []struct {
		name    string
		change  func()
		changes bool
	}{
		{"a read", func() { tree.Attr(box, "class") }, false},
		{"a search", func() { tree.ByID("box") }, false},
		{"an insertion", func() { tree.Insert(box, added, nil) }, true},
		{"a removal", func() { tree.Remove(added) }, true},
		{"a removal of what is nowhere", func() { tree.Remove(added) }, false},
		{"a text", func() { tree.SetData(webdom.FirstChild(box), "other") }, true},
		{"an attribute", func() { tree.SetAttr(box, "class", "b") }, true},
		{"an attribute removed", func() { tree.RemoveAttr(box, "class") }, true},
		{"an attribute of a namespace", func() { tree.SetAttrNS(box, "", "", "title", "x") }, true},
		{"one replaced", func() { tree.ReplaceAttrNS(box, "", "", "title", "y") }, true},
		{"one of a namespace removed", func() { tree.RemoveAttrNS(box, "", "title") }, true},
	} {
		before := tree.Changes()
		c.change()
		if changed := tree.Changes() != before; changed != c.changes {
			t.Errorf("%s: the tree counts a change is %v, want %v", c.name, changed, c.changes)
		}
	}
	if !webdom.IsText(webdom.FirstChild(box)) || webdom.FirstChild(box).Data != "other" {
		t.Errorf("the box holds %q, want its new text", webdom.FirstChild(box).Data)
	}
}
