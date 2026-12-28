package app //nolint:testpackage // what the Tuning page says of a cache is checked on its own

import (
	"testing"

	"github.com/lantervale/ember/caches"
)

func TestWhatTheTuningPageSaysOfACache(t *testing.T) {
	shared := cacheKey{name: "parsed sheets", shared: true}
	perPage := cacheKey{name: "measured text"}
	faces := cacheKey{name: glyphsKept, shared: true}
	for name, c := range map[string]struct {
		key  cacheKey
		held []caches.Stats
		want string
	}{
		"shared, bounded in bytes": {
			key: shared,
			held: []caches.Stats{
				{Entries: 3, Bytes: 1536, Limit: 16 << 20, LimitBytes: true, Hits: 1, Misses: 4, Drops: 1},
			},
			want: "Holds 1.5 kB, 3 entries, of at most 16 MB. 1 hit, 4 misses, 1 drop.",
		},
		"shared, bounded in entries": {
			key:  shared,
			held: []caches.Stats{{Entries: 1, Limit: 256}},
			want: "Holds 1 entry, of at most 256 entries. 0 hits, 0 misses, 0 drops.",
		},
		"one a document, summed": {
			key: perPage,
			held: []caches.Stats{
				{Entries: 1, Bytes: 100, Limit: 4 << 20, LimitBytes: true, Hits: 2},
				{Entries: 2, Bytes: 200, Limit: 4 << 20, LimitBytes: true, Hits: 3, Misses: 1},
			},
			want: "In 2 documents: holds 300 bytes, 3 entries, of at most 4 MB each. 5 hits, 1 miss, 0 drops.",
		},
		"one a document, of several limits": {
			key: perPage,
			held: []caches.Stats{
				{Entries: 1, Limit: 4 << 20, LimitBytes: true},
				{Entries: 1, Limit: 16 << 20, LimitBytes: true},
			},
			want: "In 2 documents: holds 2 entries. 0 hits, 0 misses, 0 drops.",
		},
		"one a face": {
			key:  faces,
			held: []caches.Stats{{Entries: 1, Bytes: 3 << 20}, {}},
			want: "In 2 faces: holds 3 MB, 1 entry. 0 hits, 0 misses, 0 drops.",
		},
	} {
		state := cacheState{cacheKey: c.key}
		for _, st := range c.held {
			state.add(st)
		}
		if got := state.said(); got != c.want {
			t.Errorf("%s: says %q, want %q", name, got, c.want)
		}
	}
}
