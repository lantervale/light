package app

import (
	"mime"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"

	"github.com/lantervale/light/pkg/content"
)

// pageSave is a page asked to be saved through the system's Save dialog,
// kept as it was when asked until the person answers.
type pageSave struct {
	address string
	media   string
	source  []byte
}

// savePage asks the system where to save the shown page, a page of the
// web, offering its title as the name and the downloads' folder as the
// place: it is saved once the person answers (answered). Off macOS,
// where ember shows no Save dialog yet, it goes to the downloads.
func (s *Screen) savePage() {
	page := s.sourceShown()
	if page == nil {
		return
	}
	named := mime.FormatMediaType("attachment", map[string]string{"filename": page.Title})
	name := content.SaveName(named, page.Address, page.Media)
	if s.system != macOS {
		s.saves.Write(page.Address, name, page.Media, []byte(page.Source))
		return
	}
	dialog := platform.NewSaveDialog(
		platform.SuggestedName(name),
		platform.StartIn(s.downloadsDir()),
	)
	s.savesAsked[dialog] = pageSave{address: page.Address, media: page.Media, source: []byte(page.Source)}
	s.win.Ask(dialog)
}

// readAnswers gives each answer of the system's dialogs to the screen of
// the window it was asked over.
func (p *Profile) readAnswers(w *world.World) {
	for answer := range p.answers.Read(w) {
		for _, s := range p.screens {
			if s.win == answer.Window {
				s.answered(answer)
			}
		}
	}
}

// answered opens the files the person chose in an Open dialog, or the
// recording they chose for the Performance tab, and saves the page asked
// for where they chose, a download of its own: nothing when they
// cancelled.
func (s *Screen) answered(answer platform.DialogAnswered) {
	if answer.Dialog == s.profileAsked {
		s.profileAsked = nil
		s.openProfile(answer.Paths)
		return
	}
	if s.filesAsked[answer.Dialog] {
		delete(s.filesAsked, answer.Dialog)
		s.openFiles(answer.Paths)
		return
	}
	save, asked := s.savesAsked[answer.Dialog]
	if !asked {
		return
	}
	delete(s.savesAsked, answer.Dialog)
	if len(answer.Paths) == 0 {
		return
	}
	s.saves.WriteTo(save.address, answer.Paths[0], save.media, save.source)
}
