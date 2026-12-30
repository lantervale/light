package app //nolint:testpackage // what the caches hold shows nowhere else without scripts

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/caches"

	"github.com/lantervale/light/internal/devtools"
)

func TestTheNetworkLogsOfAWindowAreListedAmongTheCaches(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", lines(200))})
	s := show(t)
	told := func() caches.Stats {
		for _, cache := range s.cachesHeld().List {
			if cache.Name == logKept {
				return sumOf(cache)
			}
		}

		return caches.Stats{}
	}
	before := told()

	s.visit(srv.URL + "/")

	assert.Greater(t, told().Entries, before.Entries)
	assert.Greater(t, told().Bytes, before.Bytes+len(lines(200)))
}

// sumOf is what the windows of the test keep together.
func sumOf(cache devtools.Cache) caches.Stats {
	var all caches.Stats
	for _, part := range cache.Parts {
		all.Entries += part.Entries
		all.Bytes += part.Bytes
	}

	return all
}
