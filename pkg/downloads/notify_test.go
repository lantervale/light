package downloads_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEveryChangeToTheDownloadsIsToldAsItHappens(t *testing.T) {
	g := site(t)
	m, _ := manager(t)
	var told atomic.Int32
	m.Notify(func() { told.Add(1) })

	id := m.Start(context.Background(), g.URL+"/paper.pdf", "")
	ended(t, m, id)

	assert.GreaterOrEqual(t, told.Load(), int32(2), "told as it starts and as it ends, at least")
}
