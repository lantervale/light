package webdom

import "github.com/lantervale/ember/dom"

// kept is what light keeps on a node, in the one place ember has for it: the page the
// node was last shown in, and what the page's scripts know of it.
type kept struct{ page, record any }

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
