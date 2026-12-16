package idb_test

import (
	"strings"
	"testing"

	"github.com/lantervale/light/pkg/idb"
)

// primaries are the primary keys of a page's records, in its order.
func primaries(page idb.Page) string {
	out := make([]string, len(page.Records))
	for i, f := range page.Records {
		out[i] = f.Primary.String()
	}
	return strings.Join(out, " ")
}

func TestAStoreIsBrowsedAPageAtATimeByItsKeysOrAnIndexEitherWay(t *testing.T) {
	t.Parallel()
	site := idb.New("").Site("a")
	d := document(t, site)
	conn, store, byName, byTag := people(d)
	tx := d.begin(conn, idb.ReadWrite, "people")
	for _, name := range []string{"eve", "ada", "dee", "bob", "cyd"} {
		must(tx.Put(store, "", []byte(name), refs(byName, byTag, name, "x"), false))
	}
	tx.Commit()

	page := site.Browse(idb.Browsing{Database: "people", Store: "people", From: 1, Limit: 2})
	if page.Total != 5 || primaries(page) != "2 3" || string(page.Records[0].Value) != "ada" {
		t.Fatalf("the second page of two by key is %d of %s", page.Total, primaries(page))
	}
	page = site.Browse(idb.Browsing{Database: "people", Store: "people", Index: "name", Limit: 3})
	if primaries(page) != "2 4 5" {
		t.Fatalf("by name the first three are %s", primaries(page))
	}
	page = site.Browse(idb.Browsing{Database: "people", Store: "people", Index: "name", Descending: true, Limit: 2})
	if primaries(page) != "1 3" || page.Records[0].Key != idb.Text("eve") {
		t.Fatalf("by name the last first are %s", primaries(page))
	}
	page = site.Browse(idb.Browsing{Database: "people", Store: "people", Index: "name", Limit: 10,
		Keys: idb.Range{Lower: idb.Number(2), Upper: idb.Number(4)}})
	if page.Total != 3 || primaries(page) != "2 4 3" {
		t.Fatalf("by name, keys 2 to 4: %d of %s", page.Total, primaries(page))
	}
	page = site.Browse(idb.Browsing{Database: "people", Store: "people", Limit: 10,
		Keys: idb.Range{Lower: idb.Number(4)}})
	if page.Total != 2 || primaries(page) != "4 5" {
		t.Fatalf("by key, from 4: %d of %s", page.Total, primaries(page))
	}
	if page = site.Browse(idb.Browsing{Database: "people", Store: "nobody", Limit: 10}); page.Total != 0 {
		t.Fatalf("a store not there has %d records", page.Total)
	}
}
