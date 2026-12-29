package web

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/dom"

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
				root, strays, _, err := parseUpTo(c.page, scripts, PageElements)
				require.NoError(t, err)

				got := strayUnder(root)
				assert.Equal(t, c.want, got)
				assert.Equal(t, len(c.want) > 0, strays)

				assert.NotContains(t, strings.Join(attributesIn(root), " "), formMark)
			}
		})
	}
}

// strayUnder are the elements under n that are of a form they are not in, each with its form.
func strayUnder(n *webdom.Node) []string {
	var found []string
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if webdom.KindOf(c) != webdom.KindElement {
			continue
		}
		if form := dom.FormOf(c); form != nil && !slices.Contains(slices.Collect(form.Descendants()), c) {
			found = append(found, attr(c, "id")+" of "+attr(form, "id"))
		}
		found = append(found, strayUnder(c)...)
	}
	slices.Sort(found)

	return found
}

func TestAPageOfOneFormIsParsedOnce(t *testing.T) {
	made := func(around string) float64 {
		page := "<" + around + "><input name=q><button>Go</button></" + around + ">" + article()
		return testing.AllocsPerRun(5, func() { _, _, _, _ = parseUpTo(page, true, PageElements) })
	}

	assert.InDelta(t, made("div"), made("form"), 100)
}
