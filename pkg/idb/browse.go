package idb

// Browsing is what Browse reads: a store of a database, by its keys or
// by those of its index named Index, the last first when Descending,
// those whose own key is in Keys, Limit of them from the From-th.
type Browsing struct {
	Database, Store, Index string
	Descending             bool
	Keys                   Range
	From, Limit            int
}

// Page is a part of what Browse reads: the records, an index's entries
// for one by an index, and how many there are in all.
type Page struct {
	Total   int
	Records []Found
}

// Browse is a page of a store's records as the developer tools list
// them, read as they stand, without a transaction: nothing for a
// database or a store not there.
func (s *Site) Browse(b Browsing) Page {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	db := s.dbs[b.Database]
	if db == nil || db.version == 0 {
		return Page{}
	}
	st := db.named(b.Store)
	if st == nil {
		return Page{}
	}
	src := source{store: st}
	if b.Index != "" {
		src.index = st.indexNamed(b.Index)
		if src.index == nil {
			return Page{}
		}
	}
	places := src.within(b.Keys)
	page := Page{Total: len(places)}
	for i := b.From; i < b.From+b.Limit && i < len(places); i++ {
		at := places[i]
		if b.Descending {
			at = places[len(places)-1-i]
		}
		page.Records = append(page.Records, src.at(at))
	}
	return page
}

// within are the places of the source whose own key is in keys.
func (s source) within(keys Range) []int {
	from, to := 0, s.len()
	if s.index == nil {
		from, to = s.bounds(keys)
	}
	places := make([]int, 0, to-from)
	for i := from; i < to; i++ {
		if s.index != nil && !keys.Includes(s.index.entries[i].rec.key) {
			continue
		}
		places = append(places, i)
	}
	return places
}

func (s *objectStore) indexNamed(name string) *index {
	for _, x := range s.indexes {
		if x.name == name {
			return x
		}
	}
	return nil
}
