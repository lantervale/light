package dom

import (
	"slices"
	"strings"
	"testing"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// family is a small tree: ids name its elements.
func family(t *testing.T) *webdom.Node {
	t.Helper()
	nodes, err := webdom.ParseFragment(`<div id="root" class="page">`+
		`<header id="head" data-role="banner top" lang="en-GB"></header>`+
		`<ul id="list" class="menu wide"><li id="one" class="item">one</li>`+
		`<li id="two" class="item chosen"><a id="link" href="https://site.test/a.PDF"></a></li>`+
		`<li id="three" class="item"><input id="field" type="checkbox" disabled></li><li id="four"></li></ul>`+
		`<p id="para"><span id="span">text</span> and <em id="em"></em></p><p id="empty"><!-- none --></p>`+
		`<x-gauge id="gauge"></x-gauge></div>`, webdom.Within{Name: "body"}, true)
	if err != nil || len(nodes) != 1 {
		t.Fatalf("the family is %d nodes: %v", len(nodes), err)
	}
	return nodes[0]
}

// each visits root and the elements under it, in the page's order.
func each(root *webdom.Node, visit func(*webdom.Node)) {
	visit(root)
	walk(root, func(n *webdom.Node) bool {
		if webdom.KindOf(n) == webdom.KindElement {
			visit(n)
		}
		return true
	})
}

func TestSelectorsMatchAsABrowsersDo(t *testing.T) {
	root := family(t)
	view := matcher{
		checked: func(n *webdom.Node) bool { return web.IDOf(n) == "field" },
		focused: func(n *webdom.Node) bool { return web.IDOf(n) == "link" },
		scope:   root,
	}
	for selector, want := range map[string]string{
		"li":                              "one two three four",
		"LI.item":                         "one two three",
		"*":                               "root head list one two link three field four para span em empty gauge",
		"#two":                            "two",
		".item.chosen":                    "two",
		"ul > li":                         "one two three four",
		"div li a":                        "link",
		"header + ul":                     "list",
		"#one ~ li":                       "two three four",
		"#one + li":                       "two",
		"p > span, p > em":                "span em",
		"[data-role]":                     "head",
		"[data-role=banner]":              "",
		`[data-role="banner top"]`:        "head",
		"[data-role~=top]":                "head",
		"[lang|=en]":                      "head",
		`[href^="https:"]`:                "link",
		`[href$=".pdf" i]`:                "link",
		`[href$=".pdf"]`:                  "",
		"[href*=site]":                    "link",
		"input[type=checkbox]:checked":    "field",
		":disabled":                       "field",
		"input:enabled":                   "",
		"li:first-child":                  "one",
		"li:last-child":                   "four",
		"li:nth-child(2)":                 "two",
		"li:nth-child(odd)":               "one three",
		"li:nth-child(2n)":                "two four",
		"li:nth-child(-n+2)":              "one two",
		"li:nth-last-child(1)":            "four",
		"li:nth-child(2 of .item)":        "two",
		"li:nth-last-child(1 of .item)":   "three",
		"li:nth-child(odd of .item, li)":  "one three",
		":nth-child(1 of .chosen)":        "two",
		"a:nth-child(1 of .chosen)":       "",
		"li:not(:nth-child(1 of li))":     "two three four",
		"p:first-of-type":                 "para",
		"p:last-of-type":                  "empty",
		"p:nth-of-type(2)":                "empty",
		"em:only-of-type":                 "em",
		"a:only-child":                    "link",
		"li:not(.item)":                   "four",
		"li:not(.chosen, #four)":          "one three",
		":is(header, ul) + ul, :where(p)": "list para empty",
		"p:empty":                         "empty",
		"li:has(> a)":                     "two",
		":is(ns|li, li.chosen, :unheard)": "two",
		"li:where(!!, [a=5], .chosen)":    "two",
		"ul:has(.chosen)":                 "list",
		":root":                           "",
		"li::before, #one:after":          "",
		"p::part(x)::highlight(foo), li::highlight(foo)": "",
		`[lang="en-GB`:                 "head",
		`#\6f ne, [lang=en\-GB], *|em`: "head one em",
		"header:lang(en), :lang(fr)":   "head",
		":scope > p":                   "para empty",
		"a:focus":                      "link",
		"a:link, a:any-link":           "link",
		"a:hover, a:visited":           "",
		"x-gauge":                      "gauge",
		"div":                          "root",
		"  ul   >   .chosen  ":         "two",
		`#one\:x, .a\.b`:               "",
	} {
		parsed, err := parseSelectors(selector)
		if err != nil {
			t.Errorf("%s: %v", selector, err)
			continue
		}
		var got []string
		each(root, func(n *webdom.Node) {
			if parsed.matches(n, view) {
				got = append(got, web.IDOf(n))
			}
		})
		if strings.Join(got, " ") != want {
			t.Errorf("%s matches %q, want %q", selector, strings.Join(got, " "), want)
		}
	}
}

func TestHasLooksBelowAndAfterItsElement(t *testing.T) {
	root := family(t)
	view := matcher{scope: root}
	for selector, want := range map[string]string{
		"li:has(+ .chosen)":             "one",
		"li:has(~ #four)":               "one two three",
		"header:has(+ ul > .chosen)":    "head",
		"header:has(~ p span)":          "head",
		"li:has(~ :is(#one + .chosen))": "one",
		"li:has(+ li input, > a)":       "two",
		"ul:has(> .chosen a, + p)":      "list",
		"li:has(.item)":                 "",
		"div:has(> ul .chosen)":         "root",
		"p:has(~ x-gauge)":              "para empty",
		"#one:has(~ :not(.item))":       "one",
	} {
		parsed, err := parseSelectors(selector)
		if err != nil {
			t.Errorf("%s: %v", selector, err)
			continue
		}
		var got []string
		each(root, func(n *webdom.Node) {
			if parsed.matches(n, view) {
				got = append(got, web.IDOf(n))
			}
		})
		if strings.Join(got, " ") != want {
			t.Errorf("%s matches %q, want %q", selector, strings.Join(got, " "), want)
		}
	}
}

func TestASelectorThatIsNoneIsRefused(t *testing.T) {
	for _, selector := range []string{"", "li >", "> li", "li:unheard-of", "[a=", "li::unheard-of", "#", ".", "li,,p",
		".5", "[a=5]", "ns|li", "|", "li:lang()", "li:nth-child(x)", "li:nth-child(2 of)", "li:nth-of-type(1 of li)",
		":not(", "a b)", "li:has(+)", "li:has(~ , a)",
		"::highlight(foo):hover", "li::selection:focus", "::highlight(foo)::before"} {
		if parsed, err := parseSelectors(selector); err == nil {
			t.Errorf("%q is read as %v", selector, parsed)
		}
	}
}

func TestClosestIsTheNearestAncestorMatching(t *testing.T) {
	root := family(t)
	view := matcher{scope: root}
	var link *webdom.Node
	each(root, func(n *webdom.Node) {
		if web.IDOf(n) == "link" {
			link = n
		}
	})
	parsed, _ := parseSelectors("ul, .page")
	var chain []string
	for n := link; n != nil; n = webdom.Parent(n) {
		if parsed.matches(n, view) {
			chain = append(chain, web.IDOf(n))
		}
	}
	if !slices.Equal(chain, []string{"list", "root"}) {
		t.Errorf("the ancestors matching are %v", chain)
	}
}

func TestHeadingMatchesAHeadingByItsLevel(t *testing.T) {
	nodes, err := webdom.ParseFragment(`<div id="root">`+
		`<h1 id="h1"></h1><h3 id="h3"></h3><h7 id="h7"></h7><p id="p" role="heading" aria-level="1"></p>`+
		`<div headingoffset="2"><h2 id="shifted"></h2>`+
		`<div headingoffset="3"><h1 id="reset" headingoffset="1" headingreset></h1></div></div>`+
		`<div headingoffset="8"><h6 id="clamped"></h6></div>`+
		`<div headingoffset="-3"><h2 id="negative"></h2></div></div>`, webdom.Within{Name: "body"}, true)
	if err != nil || len(nodes) != 1 {
		t.Fatalf("the tree is %d nodes: %v", len(nodes), err)
	}
	root := nodes[0]
	for selector, want := range map[string]string{
		":heading":          "h1 h3 shifted reset clamped negative",
		":heading(1)":       "h1",
		":heading(0, 1, 3)": "h1 h3",
		":heading(2)":       "reset negative",
		":heading(4)":       "shifted",
		":heading(9)":       "clamped",
		"h1:heading(2)":     "reset",
	} {
		parsed, unread := parseSelectors(selector)
		if unread != nil {
			t.Errorf("%s: %v", selector, unread)
			continue
		}
		var got []string
		each(root, func(n *webdom.Node) {
			if parsed.matches(n, matcher{scope: root}) {
				got = append(got, web.IDOf(n))
			}
		})
		if strings.Join(got, " ") != want {
			t.Errorf("%s matches %q, want %q", selector, strings.Join(got, " "), want)
		}
	}
}

func TestHeadingTakesLevelsAsIntegers(t *testing.T) {
	for _, selector := range []string{":heading(99999)", ":heading(-1)", ":heading( 1 , 2 )"} {
		if _, err := parseSelectors(selector); err != nil {
			t.Errorf("%s: %v", selector, err)
		}
	}
	for _, selector := range []string{":heading()", ":heading(1.0)", ":heading(n)", ":heading(odd)", ":heading(2n+1)",
		":heading(2, 3n)", ":heading(2 of .foo)", ":heading(calc(1))", ":heading(1 2)", ":heading(1,)"} {
		if parsed, err := parseSelectors(selector); err == nil {
			t.Errorf("%q is read as %v", selector, parsed)
		}
	}
}

func TestAPseudoElementEndsItsSelector(t *testing.T) {
	for _, selector := range []string{"::before", "foo.bar[baz]::before", "p:before", "::before:hover",
		"::file-selector-button:is(:hover)", "::before::marker", "::after::marker", "::slotted(:hover)",
		"::part(foo):hover", "::part(foo)::before", "::part(foo):focus::after", ":is(p::after)"} {
		if _, err := parseSelectors(selector); err != nil {
			t.Errorf("%s: %v", selector, err)
		}
	}
	for _, selector := range []string{"::before *", "::after > p", "::before.a", "::before#id", "::before[a]",
		"::before::before", "::marker::before", "::before::placeholder", "::file-selector-button::before",
		"::slotted(foo):hover", "::slotted(foo):first-child", "::slotted(foo) + ::slotted(bar)",
		"::part(foo):first-child", "::part(foo):has(li)", "::part(foo)::before:focus-within.a", ":not(::before)",
		"p::before:first-child", "::part(foo) + ::part(bar)"} {
		if parsed, err := parseSelectors(selector); err == nil {
			t.Errorf("%q is read as %v", selector, parsed)
		}
	}
}

func TestTheSelectorsOfShadowTreesAndHighlightsAreReadAndMatchNothing(t *testing.T) {
	root := family(t)
	for _, selector := range []string{":host", ":host(.a)", ":host(:is(div .foo))", ":not(:host)", ":host-context(div)",
		":has-slotted", ":has-slotted(div.a)", ":state(--foo)", ":state(checked)", "::part(foo bar)",
		"::part(inner):state(bar)::after", "::spelling-error", "::grammar-error", "::target-text", "div ::search-text",
		"::search-text:current", "::search-text:not(:current)", "::part(foo)::target-text"} {
		parsed, err := parseSelectors(selector)
		if err != nil {
			t.Errorf("%s: %v", selector, err)
			continue
		}
		each(root, func(n *webdom.Node) {
			if parsed.matches(n, matcher{scope: root}) && selector != ":not(:host)" {
				t.Errorf("%s matches #%s", selector, web.IDOf(n))
			}
		})
	}
	for _, selector := range []string{":host(", ":host()", ":state()", ":state(1)", ":has-slotted()", "::part()",
		"::search-text(x)", "::spelling-error(x)", ":host-context()", "::search-text:past", "::search-text.a",
		"::search-text:current:hover", "::spelling-error div", "::before::search-text", ":has-slotted(div > span)",
		":host(:not(.a .b))", "::slotted(foo):state(foo)", "my-input::after:state(foo)", ":not(::search-text)",
		":host(.a, .b)", ":host-context(.a, .b)", ":has-slotted(.a, .b)"} {
		if parsed, err := parseSelectors(selector); err == nil {
			t.Errorf("%q is read as %v", selector, parsed)
		}
	}
}

func TestAttributeSelectorsMatchWithTheCaseCSSSays(t *testing.T) {
	element := func(attrs ...webdom.Attribute) *webdom.Node {
		n := webdom.NewElementNS(webdom.NamespaceHTML, "div")
		webdom.SetAttributes(n, attrs)

		return n
	}
	plain := func(name, value string) webdom.Attribute { return webdom.Attribute{Name: name, Value: value} }
	spaced := func(space, name, value string) webdom.Attribute {
		return webdom.Attribute{Namespace: space, Name: name, Value: value}
	}
	inHTML := matcher{}
	inXML := matcher{xml: func(*webdom.Node) bool { return true }}
	for _, c := range []struct {
		selector string
		n        *webdom.Node
		m        matcher
		want     bool
	}{
		{"[foo='bar'] /* a comment */", element(plain("foo", "bar")), inHTML, true},
		{"[foo='bar'/* a comment */i]", element(plain("foo", "BAR")), inHTML, true},
		{"[foo='/* no comment */']", element(plain("foo", "/* no comment */")), inHTML, true},
		{"[foo='bar' i]", element(plain("foo", "BAR")), inHTML, true},
		{"[foo='ä' i]", element(plain("foo", "Ä")), inHTML, false},
		{"[foo='bar' s]", element(plain("foo", "bar")), inHTML, true},
		{"[foo='bar' S]", element(plain("foo", "BAR")), inHTML, false},
		{"[foo='bar']", element(plain("foo", "BAR")), inHTML, false},
		{"[align='left']", element(plain("align", "LEFT")), inHTML, true},
		{"[align='left' s]", element(plain("align", "LEFT")), inHTML, false},
		{"[align='left']", element(plain("align", "LEFT")), inXML, false},
		{"[*|foo='bar' i]", element(plain("foo", "x"), spaced("a", "foo", "x"), spaced("b", "foo", "BAR")), inHTML, true},
		{"[*|foo='bar' s]", element(plain("foo", "x"), spaced("b", "foo", "BAR")), inHTML, false},
	} {
		parsed, err := parseSelectors(c.selector)
		if err != nil {
			t.Errorf("%s: %v", c.selector, err)
			continue
		}
		if got := parsed.matches(c.n, c.m); got != c.want {
			attributes := slices.Collect(webdom.AttributesOf(c.n))
			t.Errorf("%s matches %v: %v, want %v", c.selector, attributes, got, c.want)
		}
	}
	for _, selector := range []string{"[foo='bar' x]", "[foo='bar' i i]", "[foo='bar' is]", "[foo s]", "/* only */"} {
		if parsed, err := parseSelectors(selector); err == nil {
			t.Errorf("%q is read as %v", selector, parsed)
		}
	}
}
