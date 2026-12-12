package app

import (
	"net/url"
	"path/filepath"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"

	"github.com/lantervale/light/pkg/files"
)

// fetchable reports whether light fetches address: a page of the web,
// or a file of this machine.
func fetchable(address string) bool { return onTheWeb(address) || files.Is(address) }

// openFile asks the system which files to open, through its Open dialog:
// they open once the person answers (readOpened).
func (s *Screen) openFile() {
	dialog := platform.NewOpenDialog(platform.Multiple())
	s.filesAsked[dialog] = true
	s.win.Ask(dialog)
}

// readOpened gives each answer of an Open dialog to the screen of the
// window it was asked over.
func (p *Profile) readOpened(w *world.World) {
	for answer := range p.opened.Read(w) {
		for _, s := range p.screens {
			if s.win == answer.Window && s.filesAsked[answer.Dialog] {
				delete(s.filesAsked, answer.Dialog)
				s.openFiles(answer.Paths)
			}
		}
	}
}

// openFiles opens the files the person chose, the first in the shown
// tab and each other in a tab of its own beside it.
func (s *Screen) openFiles(paths []string) {
	for i, path := range paths {
		address := s.chooseFile(path)
		if i == 0 {
			s.Open(address)
			continue
		}
		s.openBeside(address, behind)
	}
}

// chooseFile lets the file at path and its folder be read, as the person
// chose it, and is its address.
func (s *Screen) chooseFile(path string) string {
	s.files.Choose(path)
	return files.Address(path)
}

// OpenTyped opens an address the person typed: a file of this machine
// is then theirs to open, and so is its folder.
func (s *Screen) OpenTyped(address string) {
	if files.Is(address) {
		if at, err := url.Parse(address); err == nil {
			s.chooseFile(filepath.FromSlash(at.Path))
		}
	}
	s.Open(address)
}
