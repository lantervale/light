package dom

import (
	"sync"

	"github.com/lantervale/ember/css"

	"github.com/lantervale/light/internal/webdom"
)

// customOps are the operations of the elements that the page's own classes build
// (js/31-custom.js).
func (r *Runtime) customOps() {
	r.ops["markDefined"] = r.of(markDefined)
}

func markDefined(n *webdom.Node, _ arguments) (any, error) {
	webdom.MarkDefined(n)

	return nothing()
}

// definedSelector is :defined as ember reads it, so that a script and a sheet have one answer.
//
//nolint:gochecknoglobals // read once
var definedSelector = sync.OnceValue(func() css.Selector {
	selectors, err := css.ParseSelectors(":defined")
	if err != nil {
		panic(err)
	}

	return selectors[0]
})
