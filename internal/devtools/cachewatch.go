package devtools

// nearFull is how full a cache is when what it lets go of is taken to make room.
const nearFull = 0.9

// cacheWatch is what the tab saw of a cache from one look to the next. ember counts together what a
// cache let go of to make room and what was stale, as when the fonts of a page changed. So it is
// taken to overflow where the count grew while it stood near its limit; an overflow that began and
// was over between two looks is not seen.
type cacheWatch struct {
	seen  bool
	drops uint64
	near  bool
	// overflows is whether it did, since it was emptied.
	overflows bool
}

// look takes in what cache is now, and reports whether it let go of something since the last look.
func (w *cacheWatch) look(cache Cache) bool {
	drops := cache.sum().Drops
	near := cache.fullest() >= nearFull
	grew := drops > w.drops
	dropped := w.seen && grew

	if grew && (near || w.near) {
		w.overflows = true
	}
	if drops == 0 {
		w.overflows = false
	}
	w.seen, w.drops, w.near = true, drops, near

	return dropped
}
