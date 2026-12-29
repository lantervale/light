package app

import "github.com/lantervale/ember/input"

// lendKeys gives the shown page of the web the keyboard while nothing of
// light's own has it, as when the page opens or a card closes: ui hands
// the keys to an iframe's page only while the iframe has the focus. What
// was pressed last in the developer tools keeps them, so that text
// selected there is copied.
func (s *Screen) lendKeys() {
	tools, open := s.doc.BoxOf(s.tools.Node())
	switch in := s.win.Input(); {
	case !open:
		s.inTools = false
	case in.Pressed(input.MouseLeft):
		s.inTools = tools.Contains(in.Mouse())
	}

	if s.host == nil || s.inTools || s.overlaid() || s.doc.FocusedElement() != nil {
		return
	}
	s.doc.Focus(s.host)
}

// leaveAddress has the address field let go of the keyboard, once what
// was typed there opens a page.
func (s *Screen) leaveAddress() {
	if s.doc.Focused(s.address) {
		s.doc.Blur()
	}
}
