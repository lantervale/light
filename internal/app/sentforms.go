package app

import (
	"errors"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/tabs"
)

// keptAnswer is the answer of a form sent with a POST, kept in memory alone for the step of a
// tab's history that shows it: Back and Forward make the page of it again, and send nothing.
type keptAnswer struct {
	// address is where the step stood: another page may stand there since.
	address string
	// answer is nil once it is let go of, and for one its site would have stored nowhere.
	answer *fetch.Answer
	// form is what was sent, for the reader to have it sent again; nil once it is let go of.
	form *web.Submission
	// named is whether a script gave the step a state or an address of its own: Reload then asks
	// for the page there, as Chrome does, and the form is of no more use.
	named  bool
	weight int64
	// since is when it was kept, among those of the window.
	since int
}

// weigh has kept know its own weight: that of its answer, and of the form.
func (kept *keptAnswer) weigh() {
	kept.weight = 0
	if kept.answer != nil {
		kept.weight += int64(len(kept.answer.Body))
	}
	if kept.form != nil {
		kept.weight += int64(len(kept.form.Form.Body))
	}
}

// lighten lets go of the answer, then of the form.
func (kept *keptAnswer) lighten() {
	if kept.answer != nil {
		kept.answer = nil
	} else {
		kept.form = nil
	}
	kept.weigh()
}

// keepAnswer keeps the answer that page, which just landed, was made of, and the form that was
// sent for it, for the step tab stands on, or forgets what the step had.
func (s *Screen) keepAnswer(tab *tabs.Tab, page *web.Page, sent *web.Submission) {
	session := s.sessionOf(tab)
	if tab.Current() != page.Address {
		return
	}
	if !page.Posted() {
		delete(session.answers, tab.At())
		return
	}

	if session.answers == nil {
		session.answers = map[int]*keptAnswer{}
	}
	s.answersKept++
	kept := &keptAnswer{
		address: tab.Current(),
		answer:  page.SentAnswer(),
		since:   s.answersKept,
	}
	if sent != nil {
		form := *sent
		form.Address, form.Target = page.Address, ""
		kept.form = &form
	}
	kept.weigh()
	session.answers[tab.At()] = kept
}

// answersForm reports whether the page held for address answered a form: a link there, or the
// address typed, asks for the page as if there were none.
func (session *session) answersForm(address string) bool {
	page := session.pages[shownBy(address)]

	return page != nil && (page.Posted() || errors.Is(page.Err, errAnswerGone))
}

// forgetHandedOver forgets the form, or the answer, that a move to address was given for the
// load it begins, which has it by now. Where none began, as the tab waited for that address
// already, a later load would send that form, which no one asked for.
func (session *session) forgetHandedOver(address string) {
	delete(session.posts, address)
	delete(session.answered, address)
}

// recall readies the page of the step that tab is about to stand on: that of the answer of a
// form where the step had one, and no other page of the same address.
func (session *session) recall(ahead *tabs.Tab) {
	address := ahead.Current()
	kept := session.answerOf(ahead)
	if page := session.pages[address]; page != nil {
		if kept.isOf(page) {
			return
		}
		delete(session.pages, address)
	}

	switch {
	case kept == nil:
	case kept.answer == nil && kept.named:
		delete(session.answers, ahead.At())
	case kept.answer == nil:
		session.pages[address] = &web.Page{Address: address, Err: errAnswerGone}
	default:
		session.answered[address] = kept
	}
}

// isOf reports whether page is what a step with that answer shows, or one with none.
func (kept *keptAnswer) isOf(page *web.Page) bool {
	if kept == nil || !page.Posted() {
		return kept == nil && !page.Posted()
	}

	return kept.answer == nil || page.SentAnswer() == kept.answer
}

// visited has tab take a step to address, and forgets the answers of the steps that were ahead.
func (session *session) visited(tab *tabs.Tab, address string) {
	from := tab.At()
	tab.Visit(address)
	if tab.At() != from {
		session.cutAnswers(from)
	}
}

// carryAnswer gives the step that tab just took within its page, for a place in it, a frame of
// it or a name its script gave it, the answer that the page is made of, which the step from had.
func (session *session) carryAnswer(tab *tabs.Tab, from int) {
	if from == tab.At() {
		return
	}
	session.cutAnswers(from)

	if kept := session.answers[from]; kept != nil {
		carried := *kept
		carried.address = tab.Current()
		session.answers[tab.At()] = &carried
	}
}

// renameAnswer follows a script that gave the step tab stands on another address.
func (session *session) renameAnswer(tab *tabs.Tab) {
	if kept := session.answers[tab.At()]; kept != nil {
		kept.address = tab.Current()
	}
}

// nameAnswer notes that a script named the step that tab stands on (history.pushState).
func (session *session) nameAnswer(tab *tabs.Tab) {
	if kept := session.answers[tab.At()]; kept != nil {
		kept.named, kept.form = true, nil
		kept.weigh()
	}
}

func (session *session) cutAnswers(from int) {
	for step := range session.answers {
		if step > from {
			delete(session.answers, step)
		}
	}
}

// answerOf is the answer kept for the step tab stands on, nil for none.
func (session *session) answerOf(tab *tabs.Tab) *keptAnswer {
	kept := session.answers[tab.At()]
	if kept == nil || kept.address != tab.Current() {
		return nil
	}

	return kept
}

// letGoOfAnswers forgets the answers kept the longest, and then their forms, while the pages
// left, which weigh pages, and what is kept of forms are more than leftPagesLimit together. A
// tab keeps those of the page it shows.
func (s *Screen) letGoOfAnswers(pages int64) {
	for pages+s.answersWeight() > s.leftPagesLimit() {
		session, oldest := s.oldestAnswer()
		if session == nil {
			return
		}

		answer, form := oldest.answer, oldest.form
		for _, kept := range session.answers {
			if kept.answer == answer && kept.form == form {
				kept.lighten()
			}
		}
	}
}

func (s *Screen) oldestAnswer() (*session, *keptAnswer) {
	var (
		of     *session
		oldest *keptAnswer
	)
	for tab, session := range s.sessions {
		shown := session.answers[tab.At()]
		for _, kept := range session.answers {
			if kept.weight == 0 || kept.shares(shown) {
				continue
			}
			if oldest == nil || kept.goesBefore(oldest) {
				of, oldest = session, kept
			}
		}
	}

	return of, oldest
}

// shares reports whether kept has the answer or the form of other: steps within one page do.
func (kept *keptAnswer) shares(other *keptAnswer) bool {
	if other == nil {
		return false
	}

	return kept.answer != nil && kept.answer == other.answer || kept.form != nil && kept.form == other.form
}

// goesBefore reports whether kept is let go of before other: answers before forms, which are
// what is left of others, and the older first.
func (kept *keptAnswer) goesBefore(other *keptAnswer) bool {
	if (kept.answer != nil) != (other.answer != nil) {
		return kept.answer != nil
	}

	return kept.since < other.since
}

// answersWeight is what the answers and the forms kept for the tabs weigh, each once however
// many steps share it.
func (s *Screen) answersWeight() int64 {
	weight := int64(0)
	for _, session := range s.sessions {
		counted := map[[2]any]bool{}
		for _, kept := range session.answers {
			one := [2]any{kept.answer, kept.form}
			if !counted[one] {
				counted[one] = true
				weight += kept.weight
			}
		}
	}

	return weight
}
