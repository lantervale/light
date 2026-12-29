package web

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/internal/webdom"
)

// TestAPageIsCalledByItsOwnTitle has the titles of pictures beside it. The answers are Chrome 159's.
func TestAPageIsCalledByItsOwnTitle(t *testing.T) {
	for markup, want := range map[string]string{
		"<title>  a \n b </title>":                                      "a b",
		"<body><svg><title>picture</title></svg><title>page</title>":    "page",
		"<svg><title>picture</title></svg>":                             "",
		"<title></title><title>second</title>":                          "",
		"<head><title>page</title></head><title>second</title>":         "page",
		"<p>no title</p>":                                               "",
		"<svg><foreignObject><title>page</title></foreignObject></svg>": "page",
	} {
		root, err := webdom.Parse(markup, true)
		require.NoError(t, err)

		assert.Equal(t, want, titleOf(root), markup)
	}
}

func TestAPictureIsCalledByTheTitleOfItsSvg(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg">`
	for source, want := range map[string]string{
		svg + `<title>picture</title></svg>`:               "picture",
		svg + `<g/><title>picture</title></svg>`:           "picture",
		svg + `<g><title>part</title></g></svg>`:           "",
		svg + `<title>a<g>b</g>c</title></svg>`:            "abc",
		svg + `<title>one</title><title>two</title></svg>`: "one",
	} {
		root, err := ParseXML(source)
		require.NoError(t, err)

		assert.Equal(t, want, titleOf(root), source)
	}
}
