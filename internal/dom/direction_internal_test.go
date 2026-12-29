package dom

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// :dir() matches by HTML's directionality: a dir attribute's, one of
// auto read from the text, a bdi's own, else the parent's, ltr at the
// root.
func TestDirMatchesHTMLsDirectionality(t *testing.T) {
	nodes, parseErr := html.ParseFragment(strings.NewReader(`<div id="root">`+
		`<div id="rtl" dir="RTL"><span id="in-rtl"></span><span id="ltr-in-rtl" dir="ltr"></span></div>`+
		`<div id="auto-he" dir="auto">שלום</div><div id="auto-la" dir="auto">hello</div>`+
		`<div id="auto-skip" dir="auto"><span id="skipped" dir="rtl">ש</span>abc</div>`+
		`<div id="auto-empty" dir="auto"></div><bdi id="bdi">ש</bdi>`+
		`<div id="bad" dir="foo"></div><input id="field" dir="auto" value="ש"></div>`),
		&webdom.Node{Type: webdom.KindElement, Data: "body", DataAtom: atom.Body})
	if parseErr != nil || len(nodes) != 1 {
		t.Fatalf("the tree is %d nodes: %v", len(nodes), parseErr)
	}
	root := nodes[0]
	view := matcher{scope: root}
	for selector, want := range map[string]string{
		":dir(ltr)": "root ltr-in-rtl auto-la auto-skip auto-empty bad",
		":dir(RTL)": "rtl in-rtl auto-he skipped bdi field",
		":dir(up)":  "",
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
	if _, err := parseSelectors(":dir()"); err == nil {
		t.Error(":dir() with nothing is read")
	}
}
