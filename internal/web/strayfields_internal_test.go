package web

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"

	"github.com/lantervale/light/internal/webdom"
)

func TestAPagesStrayFieldsAreFoundWithTheirForm(t *testing.T) {
	for name, c := range map[string]struct {
		page string
		want []string
	}{
		"a form straight in a table": {`<table><form id=f><tr><td><input id=a></td></tr></form></table>`, []string{"a of f"}},
		"in the body of one":         {`<table><tbody><form id=f><tr><td><select id=a></select></table>`, []string{"a of f"}},
		"a form its parent ends": {
			`<div><form id=f><input id=a></div><input id=b></form><input id=c>`,
			[]string{"b of f"},
		},
		"beside a field in a form it is not written in": {
			`<div><form id=f><div></form><input id=in></div></div><table><form id=g><tr><td><input id=a></table>`,
			[]string{"a of g"},
		},
		"two in a table": {
			`<table><form id=f><tr><td><input id=a></tr></form><form id=g><tr><td><input id=b></tr></form></table>`,
			[]string{"a of f", "b of g"},
		},
		"a picture":                 {`<table><form id=f><tr><td><img id=a></table>`, []string{"a of f"}},
		"none, all in their form":   {`<form id=f><input id=a><table><tr><td><input id=b></table></form><input id=c>`, nil},
		"none after its form ended": {`<table><form id=f></form><tr><td><input id=a></table>`, nil},
		"none in a template":        {`<template><table><form id=f><tr><td><input id=a></table></template>`, nil},
		"none in a text":            {`<form id=f><textarea><input id=a></textarea></form>`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			for _, scripts := range []bool{true, false} {
				root, strays, err := parsePage(c.page, scripts)
				require.NoError(t, err)

				var got []string
				for field, form := range strays.form {
					got = append(got, attr(field, "id")+" of "+attr(form, "id"))
				}
				slices.Sort(got)
				assert.Equal(t, c.want, got)

				var out strings.Builder
				require.NoError(t, html.Render(&out, root))
				assert.NotContains(t, out.String(), formMark)
			}
		})
	}
}

func TestEachFormWithoutAnIDIsNamedApart(t *testing.T) {
	page := `<table><form id=f><tr><td><input></form><form id=g><tr><td><input></form></table>`
	root, strays, err := parsePage(page, true)
	require.NoError(t, err)

	var names []string
	firstUnder(root, func(n *webdom.Node) bool {
		if strays.ids[n] != "" {
			n.Attr = nil
			strays.ids[n] = strays.named(n)
			names = append(names, strays.ids[n])
		}
		return false
	})

	require.Len(t, names, 2)
	assert.NotEqual(t, names[0], names[1])
}

func TestAPageOfOneFormIsParsedOnce(t *testing.T) {
	made := func(around string) float64 {
		page := "<" + around + "><input name=q><button>Go</button></" + around + ">" + article()
		return testing.AllocsPerRun(5, func() { _, _, _ = parsePage(page, true) })
	}

	assert.InDelta(t, made("div"), made("form"), 100)
}
