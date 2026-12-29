package web

import (
	"bytes"
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"

	"github.com/lantervale/light/internal/webdom"
)

func TestAMetaRefreshIsFoundHoweverItIsWritten(t *testing.T) {
	const next = "0; url=/next"
	for name, c := range map[string]struct {
		page    string
		scripts bool
		want    string
	}{
		"plain":                      {page: `<meta http-equiv="refresh" content="0; url=/next">`, want: next},
		"in capitals":                {page: `<META HTTP-EQUIV="Refresh" CONTENT="0; url=/next">`, want: next},
		"without quotes":             {page: `<meta http-equiv=refresh content="0; url=/next">`, want: next},
		"in single quotes":           {page: `<meta content='0; url=/next' http-equiv='refresh'>`, want: next},
		"with room round its sign":   {page: "<meta http-equiv \n=\t\"refresh\" content=\"0; url=/next\">", want: next},
		"with a character reference": {page: `<meta http-equiv="&#114;efresh" content="0; url=/next">`, want: next},
		"after another http-equiv": {
			page: `<meta http-equiv="X-UA-Compatible" content="IE=edge"><meta http-equiv=refresh content="0; url=/next">`,
			want: next,
		},
		"in a noscript, no script runs": {
			page: `<noscript><meta http-equiv="refresh" content="0; url=/next"></noscript>`,
			want: next,
		},
		"in a noscript, scripts run": {
			page:    `<noscript><meta http-equiv="refresh" content="0; url=/next"></noscript>`,
			scripts: true,
		},
		"in a comment":       {page: `<!-- <meta http-equiv="refresh" content="0; url=/next"> -->`},
		"another http-equiv": {page: `<meta http-equiv="refreshing" content="0; url=/next">`},
		"named alone":        {page: `<p>http-equiv`},
		"none":               {page: `<p>a page</p>`},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, metaRefresh(c.page, c.scripts))
		})
	}
}

// article is a page of many links, as an article is.
func article() string {
	const line = `<p class="line" id="p"><a href="/wiki/Page" class="mw-redirect" title="Page">a page</a>, <b>bold</b></p>`

	return `<!DOCTYPE html><meta http-equiv="X-UA-Compatible" content="IE=edge"><title>An article</title>` +
		strings.Repeat(line, 2000)
}

func TestAPageThatDoesNotRefreshIsNotParsedToKnowIt(t *testing.T) {
	page := article()

	made := testing.AllocsPerRun(5, func() { metaRefresh(page, true) })

	assert.LessOrEqual(t, made, 5.0)
}

func TestTheScanMakesNothingOfTagsThatLinkToNothing(t *testing.T) {
	page := []byte(article())
	at, err := url.Parse("https://site.test/")
	require.NoError(t, err)
	loader := &Loader{Scripts: true}

	reading := testing.AllocsPerRun(5, func() {
		z := html.NewTokenizer(bytes.NewReader(page))
		for z.Next() != html.ErrorToken {
			z.TagName()
		}
	})
	scanning := testing.AllocsPerRun(5, func() {
		scan := loader.scan(context.Background(), &builder{loader: loader, base: at})
		_, _ = scan.Write(page)
		scan.close()
	})

	assert.LessOrEqual(t, scanning, reading+100)
}

func TestAttributesKeepTheOrderAPageWroteThemIn(t *testing.T) {
	const page = `<a href="/a" class="x" title="A">a</a><a class="x" href="/b">b</a><b title="c" id="c">c</b>` +
		`<a title="d" href="/d">d</a>`
	tree, err := webdom.Parse(page, false)
	require.NoError(t, err)

	order, _ := writtenIn(page)
	order.restore(tree)

	want := []string{"html", "head", "body", "a href class title", "a class href", "b title id", "a title href"}
	assert.Equal(t, want, attributesIn(tree))
}

// attributesIn are the elements under root by their names, each with those of its attributes in
// their order.
func attributesIn(root *webdom.Node) []string {
	var found []string
	eachElement(root, func(n *webdom.Node) {
		written := webdom.TagName(n)
		for a := range webdom.AttributesOf(n) {
			written += " " + a.Name
		}
		found = append(found, written)
	})

	return found
}

func TestOnlyAnOrderTheParserChangesIsRemembered(t *testing.T) {
	none, _ := writtenIn(`<a class="x" href="/a" title="A">a</a><b id="b">b</b><p title="p" id="p">`)
	assert.Empty(t, none)
	one, _ := writtenIn(`<a href="/a" class="x">a</a>`)
	assert.Len(t, one, 1)
}
