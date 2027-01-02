package web

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/webdom"
)

func TestThePlaceOfAPartIsWhatChromeWaitsForIt(t *testing.T) {
	const page = `<head><link id=a rel=stylesheet href=a><script id=b src=b></script><script id=c defer src=c></script>
<link id=d rel=stylesheet media=print href=d></head><body><p><link id=e rel=stylesheet href=e></p>
<script id=f src=f></script><script id=g async src=g></script>`
	want := map[string]string{"a": InHead, "b": InHead, "c": Late, "d": Late, "e": InBody, "f": InBody, "g": Late}

	got := map[string]string{}
	var walk func(n *webdom.Node)
	walk = func(n *webdom.Node) {
		if id := attr(n, "id"); webdom.KindOf(n) == webdom.KindElement && id != "" {
			got[id] = partPlace(n)
		}
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			walk(c)
		}
	}
	root, err := webdom.Parse(page, true)
	assert.NoError(t, err)
	walk(root)

	assert.Equal(t, want, got)
}
