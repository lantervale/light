package app

import "github.com/lantervale/ember/ui"

// walk visits n and what it holds, in the page's order. It goes into no node visit answers
// false for.
func walk(n *ui.Node, visit func(*ui.Node) bool) {
	if !visit(n) {
		return
	}

	for _, child := range n.Children() {
		walk(child, visit)
	}
}

// focusIn is what has the focus of n and all it holds, nil when it is elsewhere.
func (s *Screen) focusIn(n *ui.Node) *ui.Node {
	focused := s.doc.FocusedElement()
	for at := focused; at != nil; at = at.Parent() {
		if at == n {
			return focused
		}
	}

	return nil
}
