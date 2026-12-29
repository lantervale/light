package webdom

import "github.com/lantervale/ember/dom"

// kept is what light keeps on a node, in the one place ember has for it: the page the
// node was last shown in, what the page's scripts know of it, and the prefix an element
// was written or made with, as ember knows it by its local name. held is whether light
// holds a table cell on one line, as a page in quirks mode has it.
type kept struct {
	page, record any
	prefix       string
	held         bool
}

// Prefix is the prefix SetPrefix gave the element n, "" for none.
func Prefix(n *Node) string {
	if k, _ := dom.RefOf(n).(*kept); k != nil {
		return k.prefix
	}

	return ""
}

// SetPrefix keeps on the element n the prefix it is written with, "" for none.
func SetPrefix(n *Node, prefix string) {
	if prefix != Prefix(n) {
		keep(n, func(k *kept) { k.prefix = prefix })
	}
}

// Held reports whether SetHeld said so of n last.
func Held(n *Node) bool {
	k, _ := dom.RefOf(n).(*kept)

	return k != nil && k.held
}

// SetHeld keeps on the table cell n whether light holds it on one line.
func SetHeld(n *Node, held bool) {
	if held != Held(n) {
		keep(n, func(k *kept) { k.held = held })
	}
}

// PageOf is what SetPage kept on n, nil for nothing.
func PageOf(n *Node) any {
	if k, _ := dom.RefOf(n).(*kept); k != nil {
		return k.page
	}

	return nil
}

// SetPage keeps on n what shows it, nil for nothing any more.
func SetPage(n *Node, page any) { keep(n, func(k *kept) { k.page = page }) }

// RecordOf is what SetRecord kept on n, nil for nothing.
func RecordOf(n *Node) any {
	if k, _ := dom.RefOf(n).(*kept); k != nil {
		return k.record
	}

	return nil
}

// SetRecord keeps on n what the page's scripts know of it, nil for nothing any more.
func SetRecord(n *Node, record any) { keep(n, func(k *kept) { k.record = record }) }

func keep(n *Node, change func(k *kept)) {
	k, _ := dom.RefOf(n).(*kept)
	if k == nil {
		k = &kept{}
	}
	change(k)

	if *k == (kept{}) {
		dom.SetRef(n, nil)
		return
	}
	dom.SetRef(n, k)
}
