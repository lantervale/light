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

// Picture is what opens a blob for a page's pictures, in the place of a
// frame: a page asks for each address once, whatever shows it.
type Picture struct{}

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
	// served are the frames that came for the address while it stood.
	served []any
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
		if !slices.Contains(e.served, frame) {
			e.served = append(e.served, frame)
		}
		return e.blob, true
	}
	if !slices.Contains(e.promised, frame) {
		return Blob{}, false
	}
	s.keepPromise(address, frame)

	return e.blob, true
}

// Read is the blob at address for the document by to read now: none for a
// document of another origin, nor for an address that was revoked.
func (s *Store) Read(by Party, address string) (Blob, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	e := s.held[plain(address)]
	if e == nil || e.revoked || !e.owner.lets(by) {
		return Blob{}, false
	}
	return e.blob, true
}

// Settled drops what is still promised to frame, which has gone where its
// element asked.
func (s *Store) Settled(frame any) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for address, e := range s.held {
		if slices.Contains(e.promised, frame) {
			s.keepPromise(address, frame)
		}
	}
}

// keepPromise takes frame from those address is promised to, and drops the
// blob after the last.
func (s *Store) keepPromise(address string, frame any) {
	e := s.held[address]
	e.promised = slices.DeleteFunc(e.promised, func(promised any) bool { return promised == frame })
	if len(e.promised) == 0 {
		s.drop(address)
	}
}

// Frames reports whether a frame may be on its way to address: it stands
// for something, of a type a frame shows.
func (s *Store) Frames(address string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	e := s.held[address]
	if e == nil || e.revoked {
		return false
	}
	kind, _, _ := strings.Cut(e.blob.Type, "/")

	return !slices.Contains([]string{"image", "audio", "video", "font"}, kind)
}

// Revoke has address stand for nothing, but for those of frames, which name
// it, that have not come for it yet.
func (s *Store) Revoke(by Party, address string, frames []any) {
	s.mu.Lock()
	defer s.mu.Unlock()

	e := s.held[address]
	if e == nil || e.revoked || !e.owner.lets(by) {
		return
	}

	toCome := slices.DeleteFunc(frames, func(frame any) bool { return slices.Contains(e.served, frame) })
	if len(toCome) == 0 {
		s.drop(address)
		return
	}
	e.revoked, e.promised, e.served = true, toCome, nil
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

// Size is how many bytes the tab keeps.
func (s *Store) Size() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.size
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
