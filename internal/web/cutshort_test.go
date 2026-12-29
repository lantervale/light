package web_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/fetch"
)

func TestAPageWithAValueCutShortIsShown(t *testing.T) {
	for _, declaration := range []string{
		"grid-template: none /", "grid-template: none / none /", "clip-path: polygon(round 1em)", "clip-path: polygon()",
		"shape-outside: polygon(round 1em)",
	} {
		t.Run(declaration, func(t *testing.T) {
			loader := &web.Loader{Client: fetch.New(nil), Scripts: true}
			source := `<style>#box { ` + declaration + `; width: 20px; }</style><div id="box">still here</div>
				<div id="own" style="` + declaration + `">and here</div>`

			page := loader.Local("https://site.test/", source, web.Links{})

			require.NoError(t, page.Err)
			page.Doc.Layout(geom.V2(800, 600))
			assert.InDelta(t, 20, page.Doc.BorderBox(page.Doc.ByID("box")).W, 0)
			assert.Equal(t, "and here", page.Doc.ByID("own").Text())
		})
	}
}
