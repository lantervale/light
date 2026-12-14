package app

import (
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

// systemOpens are what the system hands light to open: files from the
// Finder or the Dock, links from other programs.
type systemOpens struct {
	files world.Reader[platform.FilesOpened]
	links world.Reader[platform.LinkOpened]
}

// readSystemOpens opens, in the window in front, each file the system
// handed, as the person chose it, and each link of the web, each in a
// tab of its own, and raises that window: one left in the Dock would
// show none of them.
func (p *Profile) readSystemOpens(w *world.World) {
	if len(p.screens) == 0 {
		return
	}
	for opened := range p.systemOpens.files.Read(w) {
		s := p.front()
		for _, path := range opened.Paths {
			address := s.chooseFile(path)
			s.openBeside(address, ahead)
		}
		s.win.Raise()
	}
	for opened := range p.systemOpens.links.Read(w) {
		if !onTheWeb(opened.URL) {
			continue
		}
		s := p.front()
		s.openBeside(opened.URL, ahead)
		s.win.Raise()
	}
}

// front is the screen of the window in front: the one with the focus,
// else the newest. There is one at least.
func (p *Profile) front() *Screen {
	for _, s := range p.screens {
		if s.win.Focused() {
			return s
		}
	}
	return p.screens[len(p.screens)-1]
}
