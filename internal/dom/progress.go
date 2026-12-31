package dom

import (
	"strings"
	"sync"
	"time"
)

// progressEvery is how long a browser leaves between two progress events of a request.
const progressEvery = 50 * time.Millisecond

// moved is how far a request is: how much of its body has gone, and what there is of its answer, whose
// head is nil before its headers came.
type moved struct {
	sent int64
	head *Response
	read []byte
}

// moves are what a request on its way has sent and read, and what of it the page was told: written by
// the goroutines of the request, told between frames.
type moves struct {
	r  *Runtime
	id int
	mu sync.Mutex
	at moved
	// due is whether the page is about to be told, as it was last at last.
	due  bool
	last time.Time
	// toldSent, toldHead and toldRead are what it was told: the loop's own.
	toldSent int64
	toldHead bool
	toldRead int
}

func (m *moves) sending(sent int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.at.sent = sent
	m.tellSoon()
}

func (m *moves) reading(head Response, read []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.at.head, m.at.read = &head, read
	m.tellSoon()
}

// tellSoon has the page told at the next frame, once progressEvery has passed since it last was.
func (m *moves) tellSoon() {
	if m.due {
		return
	}

	m.due = true
	tell := func() { m.r.land(m.tell) }
	if wait := progressEvery - time.Since(m.last); wait > 0 {
		time.AfterFunc(wait, tell)
		return
	}
	tell()
}

// now is how far the request is, which the page is about to be told.
func (m *moves) now() moved {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.due, m.last = false, time.Now()
	return m.at
}

// tell tells the page what moved. A listener may call the request off.
func (m *moves) tell() {
	at := m.now()
	m.tellSent(at.sent)
	if _, asked := m.r.requests[m.id]; !asked || at.head == nil || (m.toldHead && len(at.read) == m.toldRead) {
		return
	}

	head, more := at.head, at.read[m.toldRead:]
	m.toldHead, m.toldRead = true, len(at.read)
	m.r.answering = more
	m.r.enter("reading", m.id, head.Status, head.StatusText, head.Address, lowered(head.Header), len(more))
	m.r.answering = nil
}

// tellSent tells the page how much of the request's body has gone.
func (m *moves) tellSent(sent int64) {
	if _, asked := m.r.requests[m.id]; !asked || sent == m.toldSent {
		return
	}

	m.toldSent = sent
	m.r.enter("sending", m.id, float64(sent))
}

// lowered are the headers of an answer by the names a script reads them by.
func lowered(header map[string]string) map[string]string {
	out := make(map[string]string, len(header))
	for name, value := range header {
		out[strings.ToLower(name)] = value
	}
	return out
}
