package dom

import "testing"

func TestNoOperationIsNamedInTwoPartsOfTheTable(t *testing.T) {
	r := &Runtime{}
	seen := map[string]int{}
	for i, part := range r.tableParts() {
		for name := range part {
			if at, twice := seen[name]; twice {
				t.Errorf("%q is in part %d and part %d", name, at, i)
			}
			seen[name] = i
		}
	}
	if got := len(r.table()); got != len(seen) {
		t.Errorf("the table has %d operations, its parts %d", got, len(seen))
	}
}
