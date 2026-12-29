package app //nolint:testpackage // walk and focusIn are not for others

import (
	"testing"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
)

func TestAWalkGoesPastWhatANodeItIsKeptOutOfHolds(t *testing.T) {
	card := html.Div(
		ui.ID("card"),
		html.P(ui.ID("closed"), html.Span(ui.ID("unseen"))),
		html.P(ui.ID("open"), html.Span(ui.ID("seen"))),
	)

	var visited []string
	walk(card, func(n *ui.Node) bool {
		visited = append(visited, n.ID())

		return n.ID() != "closed"
	})

	assert.Equal(t, []string{"card", "closed", "open", "seen"}, visited)
}

func TestTheFocusIsFoundOnAnElementAndInWhatHoldsIt(t *testing.T) {
	s := kept(t)
	search := s.node("search")
	s.doc.Focus(search)
	s.frame()

	assert.Same(t, search, s.focusIn(search))
	assert.Same(t, search, s.focusIn(s.node("page")))
	assert.Nil(t, s.focusIn(s.field))
}
