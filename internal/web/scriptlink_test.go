package web //nolint:testpackage // the helpers that load a page are of the package

import "testing"

func TestAnAddressHoldsTheCodeABrowserReadsInIt(t *testing.T) {
	for _, c := range []struct {
		name, href, code string
		none             bool
	}{
		{name: "as written", href: "javascript:go(1)", code: "go(1)"},
		{name: "whatever its case and the spaces around it", href: " \n JavaScript:go() \t", code: "go()"},
		{name: "without its tabs and line ends", href: "java\nscript:go(\t1,\r\n2)", code: "go(1,2)"},
		{name: "percent-decoded", href: "javascript:go(%22a%20b%22)", code: `go("a b")`},
		{name: "decoded as UTF-8", href: "javascript:go('%C3%A9%FF')", code: "go('é�')"},
		{name: "with a percent that escapes nothing", href: "javascript:7%zz%2", code: "7%zz%2"},
		{name: "with its question mark and its hash", href: "javascript:a?b:'#c'", code: "a?b:'#c'"},
		{name: "empty", href: "javascript:", code: ""},
		{name: "an address of the web", href: "https://site.test/javascript:go()", none: true},
		{name: "a relative address", href: "javascript/go", none: true},
		{name: "nothing", href: "", none: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, holds := CodeIn(c.href)
			if code != c.code || holds == c.none {
				t.Errorf("%q holds %q, %t", c.href, code, holds)
			}
		})
	}
}

func TestAPageWithNothingButALinkOfCodeHasScripts(t *testing.T) {
	for _, c := range []struct {
		name, body string
		want       bool
	}{
		{"a link that runs code", `<a href="javascript:go()">go</a>`, true},
		{"a link elsewhere", `<a href="/next">next</a>`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			page, _ := scripted(t, map[string]answer{"/": markup(c.body)}, "/")
			if page.Scripted() != c.want {
				t.Errorf("the page has scripts: %t, want %t", page.Scripted(), c.want)
			}
		})
	}
}
