// Package blobs keeps what the scripts of a tab's documents gave an
// address of its own, by URL.createObjectURL: blob: and the origin of the
// document that made it, then a name nobody can guess.
package blobs

import (
	"crypto/rand"
	"fmt"
	"slices"
	"strings"
	"sync"
)

const (
	scheme = "blob:"
	// opaque is the origin of a document that has none of its own.
	opaque = "null"
	// atMost is how many bytes a tab keeps: what a script gives an address
	// lies outside the memory its engine is held to.
	atMost = 256 << 20
)

// Blob is what an address stands for.
type Blob struct {
	Type string
	Data []byte
}

// Party is a document that makes or asks for a blob: the document itself,
// and its origin.
type Party struct {
	Document any
	Origin   string
}

// Store is the blobs of a tab.
type Store struct {
	mu   sync.Mutex
	held map[string]*entry
	size int
}

type entry struct {
	blob    Blob
	owner   Party
	revoked bool
	// promised are the frames that named the address before it was revoked,
	// and have not come for it yet.
	promised []any
}

// Is reports whether address is one of a blob.
func Is(address string) bool {
	address = strings.TrimSpace(address)
	return len(address) >= len(scheme) && strings.EqualFold(address[:len(scheme)], scheme)
}

// Keep gives b an address, for as long as the document that made it lasts.
// The address stands for nothing when the tab keeps too much already.
func (s *Store) Keep(by Party, b Blob) string {
	address := scheme + by.Origin + "/" + name()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.size+len(b.Data) > atMost {
		return address
	}
	if s.held == nil {
		s.held = map[string]*entry{}
	}
	s.held[address] = &entry{blob: b, owner: by}
	s.size += len(b.Data)

	return address
}

// Open is the blob at address for the document by, to show in frame: none
// for a document of another origin, nor for an address that was revoked
// before the frame named it.
func (s *Store) Open(by Party, address string, frame any) (Blob, bool) {
	address = plain(address)

	s.mu.Lock()
	defer s.mu.Unlock()

	e := s.held[address]
	if e == nil || !e.owner.lets(by) {
		return Blob{}, false
	}
	if !e.revoked {
		return e.blob, true
	}

	at := slices.Index(e.promised, frame)
	if at < 0 {
		return Blob{}, false
	}
	e.promised = slices.Delete(e.promised, at, at+1)
	if len(e.promised) == 0 {
		s.drop(address)
	}

	return e.blob, true
}

// Revoke has address stand for nothing, but for the frames that named it
// already and are still to show it.
func (s *Store) Revoke(by Party, address string, frames []any) {
	s.mu.Lock()
	defer s.mu.Unlock()

	e := s.held[address]
	if e == nil || e.revoked || !e.owner.lets(by) {
		return
	}
	if len(frames) == 0 {
		s.drop(address)
		return
	}
	e.revoked, e.promised = true, frames
}

// Forget drops what document made, as it goes.
func (s *Store) Forget(document any) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for address, e := range s.held {
		if e.owner.Document == document {
			s.drop(address)
		}
	}
}

func (s *Store) drop(address string) {
	s.size -= len(s.held[address].blob.Data)
	delete(s.held, address)
}

// lets reports whether by may use what p made: a document of its origin,
// or itself when it has none.
func (p Party) lets(by Party) bool {
	if p.Origin == opaque || p.Origin == "" {
		return p.Document == by.Document
	}
	return p.Origin == by.Origin
}

// plain is address without its fragment.
func plain(address string) string {
	address, _, _ = strings.Cut(strings.TrimSpace(address), "#")
	return address
}

func name() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
