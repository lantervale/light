// Package httpcache keeps in memory the answers of the web that say how
// long they are fresh, as RFC 9111 reads their headers.
package httpcache

import (
	"container/list"
	"net/http"
	"net/textproto"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lantervale/ember/caches"
)

// Key is what an answer is kept for. Top is the site of the tab's page
// and Asker the origin of the document that asked: an answer kept under
// one site says nothing to another, which could otherwise tell from the
// time it takes that the first was visited.
type Key struct{ Top, Asker, Address string }

// Cache keeps answers until they are stale, those used least lately
// leaving first past its size. It is safe for several goroutines.
type Cache struct {
	now func() time.Time

	mu    sync.Mutex
	most  int
	held  int
	byKey map[Key]*list.Element
	// used are the entries, the one used last first.
	used *list.List

	hits, misses, drops uint64
}

type entry struct {
	key   Key
	body  []byte
	until time.Time
}

// New is a Cache of most bytes, by the clock now.
func New(most int, now func() time.Time) *Cache {
	return &Cache{
		most:  most,
		now:   now,
		byKey: map[Key]*list.Element{},
		used:  list.New(),
	}
}

// Get is the answer kept for key, if it is still fresh. Its bytes are
// shared: they are not to be written to.
func (c *Cache) Get(key Key) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	at, ok := c.byKey[key]
	if !ok {
		c.misses++
		return nil, false
	}

	kept, _ := at.Value.(*entry)
	if !c.now().Before(kept.until) {
		c.drop(at)
		c.drops++
		c.misses++
		return nil, false
	}

	c.hits++
	c.used.MoveToFront(at)
	return kept.body, true
}

// Put keeps body for key as long as header, that of its answer, says it
// is fresh. It takes the place of what was kept for key, which goes even
// when this answer is not to be kept.
func (c *Cache) Put(key Key, header http.Header, body []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if before, ok := c.byKey[key]; ok {
		c.drop(before)
	}

	now := c.now()
	fresh := Fresh(header, now)
	if fresh <= 0 || len(body) > c.most {
		return
	}

	kept := &entry{key: key, body: body, until: now.Add(fresh)}
	c.byKey[key] = c.used.PushFront(kept)
	c.held += len(body)

	c.trim()
}

// SetLimit has the Cache hold most bytes from now on, 0 for none.
func (c *Cache) SetLimit(most int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.most = most
	c.trim()
}

func (c *Cache) trim() {
	for c.held > c.most {
		c.drop(c.used.Back())
		c.drops++
	}
}

// Name is what the Cache goes by among the caches of light and of ember: it keeps fonts alone.
const Name = "fonts"

// Stats is what the Cache holds against its limit, and what it did
// since it was last emptied: a drop is an answer gone stale, or one that
// left for want of room.
func (c *Cache) Stats() caches.Stats {
	c.mu.Lock()
	defer c.mu.Unlock()

	return caches.Stats{
		Name:       Name,
		Entries:    len(c.byKey),
		Bytes:      c.held,
		Limit:      c.most,
		LimitBytes: true,
		Hits:       c.hits,
		Misses:     c.misses,
		Drops:      c.drops,
	}
}

// Empty forgets every answer and starts the counts over.
func (c *Cache) Empty() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.held = 0
	c.byKey = map[Key]*list.Element{}
	c.used.Init()
	c.hits = 0
	c.misses = 0
	c.drops = 0
}

func (c *Cache) drop(at *list.Element) {
	gone, _ := at.Value.(*entry)
	c.used.Remove(at)
	delete(c.byKey, gone.key)
	c.held -= len(gone.body)
}

// lastModifiedShare is the part of an answer's age, since it was last
// modified, that it stays fresh for when it says nothing else: a tenth,
// as RFC 9111 suggests and Chrome does.
const lastModifiedShare = 10

// Fresh is how long an answer with that header, come at now, is fresh,
// zero for one that is not to be used again without asking.
func Fresh(header http.Header, now time.Time) time.Duration {
	if !sameForAll(header) {
		return 0
	}

	said := directives(header)
	if NoStore(header) {
		return 0
	}
	if _, asks := said["no-cache"]; asks {
		return 0
	}

	sent := now
	if date, err := http.ParseTime(header.Get("Date")); err == nil {
		sent = date
	}

	return lifetime(header, said, sent) - age(header)
}

// lifetime is how long the answer is fresh from when it was sent.
func lifetime(header http.Header, said map[string]string, sent time.Time) time.Duration {
	if text, ok := said["max-age"]; ok {
		return seconds(text)
	}

	if text := header.Get("Expires"); text != "" {
		expires, err := http.ParseTime(text)
		if err != nil {
			return 0
		}
		return expires.Sub(sent)
	}

	modified, err := http.ParseTime(header.Get("Last-Modified"))
	if err != nil {
		return 0
	}
	return sent.Sub(modified) / lastModifiedShare
}

// age is how long the answer was kept by the caches it came through.
func age(header http.Header) time.Duration {
	return seconds(header.Get("Age"))
}

// longest is the most a number of seconds says, past which it overflows
// a Duration: ten years.
const longest = 10 * 365 * 24 * 60 * 60

func seconds(text string) time.Duration {
	count, err := strconv.ParseUint(text, 10, 64)
	if err != nil {
		return 0
	}
	return time.Duration(min(count, longest)) * time.Second
}

// NoStore reports whether an answer of that header is to be stored nowhere.
func NoStore(header http.Header) bool {
	_, never := directives(header)["no-store"]

	return never
}

// directives are those of Cache-Control, their names in lower case, the
// first of a name standing.
func directives(header http.Header) map[string]string {
	said := map[string]string{}
	for _, line := range header.Values("Cache-Control") {
		for directive := range strings.SplitSeq(line, ",") {
			name, value, _ := strings.Cut(strings.TrimSpace(directive), "=")
			name = strings.ToLower(name)
			if _, before := said[name]; !before {
				said[name] = strings.Trim(value, `"`)
			}
		}
	}
	return said
}

// sameForAll reports whether the answer varies only with what every
// request of a Key says alike.
func sameForAll(header http.Header) bool {
	for _, line := range header.Values("Vary") {
		for name := range strings.SplitSeq(line, ",") {
			switch textproto.CanonicalMIMEHeaderKey(strings.TrimSpace(name)) {
			case "", "Accept", "Accept-Encoding", "Accept-Language", "Origin", "User-Agent":
			default:
				return false
			}
		}
	}
	return true
}
