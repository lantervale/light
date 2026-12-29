package app

import (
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
	weight int64
	// since is when it was kept, among those of the window.
	since int
}

// keepAnswer keeps the answer that page, which just landed, was made of, for the step tab
// stands on, or forgets what the step had.
func (s *Screen) keepAnswer(tab *tabs.Tab, page *web.Page) {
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
	if kept.answer != nil {
		kept.weight = int64(len(kept.answer.Body))
	}
	session.answers[tab.At()] = kept
}

// answersForm reports whether the page held for address answered a form: a link there, or the
// address typed, asks for the page as if there were none.
func (session *session) answersForm(address string) bool {
	page := session.pages[shownBy(address)]

	return page != nil && page.Posted()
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

	if kept != nil && kept.answer != nil {
		session.answered[address] = kept.answer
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

// letGoOfAnswers forgets the answers kept the longest while held, what the pages left and the
// answers weigh, is more than leftPagesLimit. A tab keeps that of the page it shows.
func (s *Screen) letGoOfAnswers(held int64) {
	for held > s.leftPagesLimit() {
		session, step := s.oldestAnswer()
		if session == nil {
			return
		}
		kept := session.answers[step]
		held -= kept.weight
		kept.answer, kept.weight = nil, 0
	}
}

func (s *Screen) oldestAnswer() (*session, int) {
	var of *session
	at := 0
	for tab, session := range s.sessions {
		for step, kept := range session.answers {
			if step == tab.At() || kept.answer == nil {
				continue
			}
			if of == nil || kept.since < of.answers[at].since {
				of, at = session, step
			}
		}
	}

	return of, at
}

// answersWeight is what the answers kept for the tabs weigh.
func (s *Screen) answersWeight() int64 {
	weight := int64(0)
	for _, session := range s.sessions {
		for _, kept := range session.answers {
			weight += kept.weight
		}
	}

	return weight
}
