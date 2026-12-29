package dom

import (
	"testing"

	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/script"
)

// scale is an engine that keeps what it is told of the host's memory.
type scale struct {
	script.Context
	told int64
}

func (s *scale) Outside(bytes int64) { s.told = bytes }

// TestADocumentLeftAloneWeighsWhatIsLeft has two documents of a kin number nodes, and the one that
// told the engine of them all leave.
func TestADocumentLeftAloneWeighsWhatIsLeft(t *testing.T) {
	first, second := kinOfTwo()
	engine := &scale{}
	first.ctx, second.ctx = engine, engine
	number := func(r *Runtime, count int) {
		for range count {
			r.ref(webdom.NewElementNS(webdom.NamespaceHTML, "p"))
		}
	}

	number(second, 1000)
	second.weigh()
	number(first, 1000)
	first.weigh()
	for id, n := range first.nodes {
		if about(n).keeper == first {
			delete(first.nodes, id)
		}
	}
	reweigh([]*Runtime{second})
	second.weigh()

	if want := int64(1000 * nodeWeight); engine.told != want {
		t.Errorf("the engine knows of %d bytes, want %d", engine.told, want)
	}
}
