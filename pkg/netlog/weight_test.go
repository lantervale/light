package netlog_test

import (
	"net/http"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/pkg/netlog"
)

func TestTheWeightOfALogIsItsRowsWithTheirBodies(t *testing.T) {
	const size, asked = 200_000, 20
	srv := served(t, map[string]http.HandlerFunc{"/": text(strings.Repeat("x", size))})
	log, ctx := keeping(t, 1<<20, 1<<30)
	rows, bytes := log.Weight()
	assert.Zero(t, rows)
	assert.Zero(t, bytes)

	read(ctx, t, http.MethodGet, srv.URL, nil)
	before := liveHeap()
	for range asked {
		read(ctx, t, http.MethodGet, srv.URL, nil)
	}
	grown := liveHeap() - before
	rows, bytes = log.Weight()

	assert.Equal(t, asked+1, rows)
	assert.InEpsilon(t, grown, bytes*asked/rows, 0.1)

	log.Clear()
	_, bytes = log.Weight()
	assert.Zero(t, bytes)
}

func TestALogThatKeepsNoBodiesWeighsItsPreviews(t *testing.T) {
	const size = 10_000
	srv := served(t, map[string]http.HandlerFunc{"/": text(strings.Repeat("x", size))})
	log := netlog.New(10)

	read(netlog.With(t.Context(), log, "test", netlog.Other), t, http.MethodGet, srv.URL, nil)
	_, bytes := log.Weight()

	assert.Greater(t, bytes, size)
	assert.Less(t, bytes, 3*size)
}

// liveHeap is the bytes of the heap that are reached.
func liveHeap() int {
	runtime.GC()
	runtime.GC()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return int(m.HeapAlloc)
}
