package web //nolint:testpackage // the builder's tree and the caps tested are unexported

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/netlog"
)

// scripted is the page at address of a site serving by, loaded with
// scripts on, and the requests it made.
func scripted(t *testing.T, by map[string]answer, path string) (*Page, *netlog.Log) {
	t.Helper()
	srv, _ := answers(t, by)
	log := netlog.New(100)
	loader := &Loader{Client: fetch.New(&netlog.Transport{}), Scripts: true}
	nothing := func(string) {}
	page := loader.Load(netlog.With(t.Context(), log, "navigation", netlog.Document), srv.URL+path,
		Links{Open: nothing, Over: nothing})
	if page.Err != nil {
		t.Fatal(page.Err)
	}
	return page, log
}

// byID is the element of that id in a page's tree, nil for none.
func (t *Tree) byID(id string) *webdom.Node {
	var find func(n *webdom.Node) *webdom.Node
	find = func(n *webdom.Node) *webdom.Node {
		if webdom.KindOf(n) == webdom.KindElement && attr(n, "id") == id {
			return n
		}
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			if found := find(c); found != nil {
				return found
			}
		}
		return nil
	}
	return find(t.root)
}

func markup(body string) answer {
	return answer{header: map[string]string{"Content-Type": "text/html"}, body: body}
}

func source(body string) answer {
	return answer{header: map[string]string{"Content-Type": "text/javascript"}, body: body}
}

func TestAPagesScriptsAreKeptInTheOrderTheyRun(t *testing.T) {
	page, log := scripted(t, map[string]answer{
		"/": markup(`<head><script>first()</script><script src="/late.js" defer></script>
			<script src="lib/second.js"></script><script type="module">import "x"</script>
			<script type="text/template">not a script</script><script src="/gone.js"></script>
			<script nomodule>fallback()</script><script nomodule src="/fallback.js"></script>
			<script async src="/async.js"></script><script type="importmap">{"imports": {}}</script>
			<script type="importmap" src="/map.json"></script></head>
			<body><p>text</p><script type="text/javascript">third()</script><script type="application/ld+json">{}</script>
			<script type="Module" src="lib/module.js" async></script><script type="module" src="/last.js"></script>`),
		"/late.js": source("late()"), "/lib/second.js": source("second()"), "/async.js": source("whenever()"),
		"/lib/module.js": source("module()"), "/last.js": source("last()"), "/fallback.js": source("fallback()"),
	}, "/")
	var ran, skipped []string
	for _, s := range page.Scripts {
		if late := s.Address; s.Coming != nil {
			<-s.Coming.Done()
			s = s.Coming.Of(s)
			assert.Equal(t, late, s.Address)
		}
		if s.Skipped != "" {
			skipped = append(skipped, s.Skipped)
			continue
		}
		kind := ""
		switch {
		case s.ImportMap:
			kind = " map"
		case s.Module && s.Async:
			kind = " async module"
		case s.Module:
			kind = " module"
		}
		if s.Module != s.Deferred && s.Module {
			t.Errorf("the module %s does not wait for the page", s.Address)
		}
		ran = append(ran, s.Source+"@"+s.Address[strings.LastIndex(s.Address, "/"):]+kind)
	}
	want := `first()@/, second()@/second.js, {"imports": {}}@/ map, third()@/, late()@/late.js, import "x"@/ module, ` +
		`whenever()@/async.js, @/module.js async module, @/last.js module`
	if got := strings.Join(ran, ", "); got != want {
		t.Errorf("the scripts run as %s\nwant %s", got, want)
	}
	if len(skipped) != 2 || !strings.Contains(skipped[0], "404") || !strings.Contains(skipped[1], "import map") {
		t.Errorf("the scripts skipped are %q", skipped)
	}
	scripts := 0
	for _, row := range log.Rows() {
		if row.Initiator == "document" && (row.Type == netlog.Script || strings.HasSuffix(row.Address, "/gone.js")) {
			scripts++
		}
	}
	if scripts != 4 {
		t.Errorf("%d requests of scripts are in the log, want 4: %+v", scripts, log.Rows())
	}
}

func TestAScriptAndASheetAreReadAsUTF8WhateverTheirFirstBytes(t *testing.T) {
	late := strings.Repeat(" ", 2048)
	page, _ := scripted(t, map[string]answer{
		"/":         markup(`<link rel="stylesheet" href="/site.css"><script src="/app.js"></script><p id="p">text</p>`),
		"/app.js":   source(late + "var r = {À: 'A'}"),
		"/site.css": typed("text/css", late+"#p::before { content: 'é'; }"),
	}, "/")
	if len(page.Scripts) != 1 || !strings.HasSuffix(page.Scripts[0].Source, "{À: 'A'}") {
		t.Errorf("the script reads %q", strings.TrimSpace(page.Scripts[0].Source))
	}
	if sheet := strings.TrimSpace(page.Tree.b.sheets[0].text); sheet != "#p::before { content: 'é'; }" {
		t.Errorf("the sheet reads %q", sheet)
	}
}

func TestWithoutScriptsAPageKeepsNone(t *testing.T) {
	srv, seen := answers(t, map[string]answer{
		"/": markup(`<script src="/app.js"></script><p id="p" onclick="go()">text</p>`), "/app.js": source("go()"),
	})
	page := load(t, srv.URL+"/")
	if page.Scripts != nil || page.Tree != nil || seen.has("/app.js") {
		t.Fatalf("a page loaded without scripts has %d, a tree %v, its script fetched %v", len(page.Scripts),
			page.Tree != nil, seen.has("/app.js"))
	}
}

func TestWithScriptsWhatTheyReadIsKeptOutOfSight(t *testing.T) {
	page, _ := scripted(t, map[string]answer{"/": markup(`<html lang="en"><head><title>Vault</title>
		<meta name="depth" content="3"><link rel="canonical" href="/vault"><style>p { margin: 0 }</style>
		<script id="app" data-mode="x">run()</script></head>
		<body onload="start()"><p id="shown" onclick="tap()" tabindex="2">shown</p><script id="inline">more()</script>
		<noscript><p id="without">without</p></noscript>
		<template id="row"><li class="item">one</li></template><crypt-map id="map"></crypt-map>`)}, "/")
	tree, doc := page.Tree, page.Doc
	var tags []string
	var head []*ui.Node
	for _, n := range doc.HTML().Children()[0].Children() {
		if !n.IsText() {
			head = append(head, n)
			tags = append(tags, webdom.TagName(n))
		}
	}
	if got := strings.Join(tags, " "); got != "title meta link style script" {
		t.Errorf("the head holds %s", got)
	}
	if doc.ByID("without") != nil {
		t.Error("the page holds elements of what is for browsers without scripts")
	}
	if inline := doc.ByID("inline"); inline == nil || inline.Parent() != doc.Body() {
		t.Error("the script of the body is not in its place")
	}
	meta := head[1]
	if content, _ := meta.Attr("content"); content != "3" || head[0].Text() != "Vault" {
		t.Errorf("the meta's content is %q, the title %q", content, head[0].Text())
	}
	if href, _ := head[2].Attr("href"); href != "/vault" {
		t.Errorf("the link's href is %q", href)
	}
	if tree.Node(page.Scripts[0].Node) != head[4] || attr(page.Scripts[1].Node, "id") != "inline" {
		t.Error("the scripts are not their elements")
	}
	shown := doc.ByID("shown")
	if handler, _ := shown.Attr("onclick"); handler != "tap()" {
		t.Errorf("onclick is %q", handler)
	}
	if stop, _ := shown.Attr("tabindex"); stop != "2" {
		t.Errorf("tabindex is %q", stop)
	}
	if handler, _ := doc.Body().Attr("onload"); handler != "start()" {
		t.Errorf("the body's onload is %q", handler)
	}
	theTemplateAndTheNoscriptAreKept(t, tree, doc)
}

// theTemplateAndTheNoscriptAreKept checks what the tree keeps of the
// elements the page does not show, and the tags it tells.
func theTemplateAndTheNoscriptAreKept(t *testing.T, tree *Tree, doc *ui.Document) {
	t.Helper()
	row := tree.byID("row")
	if row == nil || webdom.FirstChild(row) != nil || doc.ByID("row") == nil || tree.Node(row) != doc.ByID("row") {
		t.Fatalf("the template is %v, held as %v", row, doc.ByID("row"))
	}
	content := tree.Content(row)
	if content == nil || webdom.FirstChild(content) == nil || webdom.FirstChild(content) != webdom.LastChild(content) ||
		attr(webdom.FirstChild(content), "class") != "item" || webdom.Parent(webdom.FirstChild(content)) != content {
		t.Errorf("the template's content is %v", content)
	}
	without := webdom.NextSibling(webdom.NextSibling(webdom.NextSibling(tree.byID("shown"))))
	if webdom.TagName(without) != "noscript" || !webdom.IsText(webdom.FirstChild(without)) ||
		webdom.Text(webdom.FirstChild(without)) != `<p id="without">without</p>` {
		t.Errorf("the noscript is %v holding %v", without, webdom.FirstChild(without))
	}
	shown := doc.ByID("shown")
	named := []string{doc.ByID("map").TagName(), shown.TagName(), doc.Body().TagName()}
	if !slices.Equal(named, []string{"crypt-map", "p", "body"}) {
		t.Errorf("the tags are %v", named)
	}
}

func TestATreeMakesWhatScriptsAskFor(t *testing.T) {
	page, _ := scripted(t, map[string]answer{"/vault/": markup(`<p id="p">text</p>`)}, "/vault/")
	tree := page.Tree
	if n := tree.Make(tree.Element("section", "")); n.TagName() != "section" || webdom.TagName(n) != "section" {
		t.Errorf("a section is a %s", n.TagName())
	}
	if n := tree.Make(tree.Element("x-gauge", "")); n.TagName() != "x-gauge" || webdom.TagName(n) != "x-gauge" {
		t.Errorf("a custom element is a %s named %s", n.TagName(), webdom.TagName(n))
	}
	for _, name := range []string{"path", "a", "title"} {
		made := tree.Make(tree.Element(name, "svg"))
		if made.TagName() != name || dom.NamespaceOf(made) != webdom.NamespaceSVG {
			t.Errorf("ui has a %s of %q for an SVG %s", made.TagName(), dom.NamespaceOf(made), name)
		}
	}
	const markup = `lead <b class="k" onclick="x()">bold</b><!--c--><script>never()</script><td>cell</td>`
	nodes := tree.Fragment(markup, webdom.Within{Name: "div"})
	if len(nodes) != 5 || !webdom.IsText(nodes[0]) || webdom.Text(nodes[0]) != "lead " || attr(nodes[1], "class") != "k" ||
		webdom.KindOf(nodes[2]) != webdom.KindComment ||
		webdom.TagName(nodes[3]) != "script" || webdom.Parent(nodes[3]) != nil ||
		webdom.Text(nodes[4]) != "cell" {
		t.Fatalf("the fragment is %d nodes: %v", len(nodes), nodes)
	}
	if len(page.Scripts) != 0 {
		t.Error("a fragment's script is among the page's")
	}
	rows := tree.Fragment(`<tr><td>a</td><td>b</td></tr>`, webdom.Within{Name: "tbody"})
	if len(rows) != 1 || webdom.TagName(rows[0]) != "tr" ||
		webdom.NextSibling(webdom.FirstChild(rows[0])) != webdom.LastChild(rows[0]) {
		t.Errorf("a row read in a tbody is %v", rows)
	}
}

func TestALinkScriptsMadeOpensWhereItSaysThen(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/vault/": markup(`<style>a { display: block; height: 20px; }</style>
		<a id="a" href="one">one</a><div id="into"></div>`)})
	s := show(t)
	s.scripts = true
	doc := s.visit(srv.URL + "/vault/")
	a := doc.ByID("a")
	a.SetAttr("href", "two")
	s.click(a)
	s.at(srv.URL + "/vault/two")
	tree := s.page.Tree
	link := tree.Element("a", "")
	tree.SetAttr(link, "href", "/three.csv")
	tree.SetAttr(link, "download", "t.csv")
	for _, n := range tree.Fragment("save", webdom.Within{Name: "a"}) {
		tree.Insert(link, n, nil)
	}
	tree.Insert(doc.ByID("into"), link, nil)
	made := tree.Node(link)
	if made == nil || made.Parent() != doc.ByID("into") || made.Text() != "save" {
		t.Fatalf("the link made shows as %v", made)
	}
	s.frame()
	s.click(made)
	if s.saved != srv.URL+"/three.csv as t.csv" {
		t.Errorf("the link saved %q", s.saved)
	}
	var asked *ui.Node
	s.page.Tree.Activate = func(link *ui.Node, _ func()) { asked = link }
	a.SetAttr("href", "four")
	s.click(a)
	if asked != a {
		t.Errorf("a tree that activates links itself was asked %v", asked)
	}
	s.at(srv.URL + "/vault/two")
}

func TestAPageOfLightsOwnIsBuiltFromItsText(t *testing.T) {
	loader := &Loader{Client: fetch.New(nil), Scripts: true}
	page := loader.Local("light://scripts", `<title>Scripts</title><p id="p">text</p><script>go()</script>`,
		Links{Open: func(string) {}, Over: func(string) {}})
	if page.Err != nil || page.Title != "Scripts" || page.Doc.ByID("p") == nil || len(page.Scripts) != 1 ||
		page.Scripts[0].Address != "light://scripts" || page.Address != "light://scripts" {
		t.Fatalf("the page is %+v", page)
	}
}

func scriptsAreKeptOnlyWhenTheyRun(t *testing.T) {
	by := map[string]answer{
		"/": markup(`<title>T</title><meta name="kind" content="test"><script src="/app.js"></script>
			<p id="p" onclick="go()">text</p><a id="a" href="/next">next</a><template id="t"><b>held</b></template>`),
		"/app.js": source("go()"),
	}
	page, _ := scripted(t, by, "/")
	if len(page.Scripts) != 1 || page.Scripts[0].Source != "go()" || !page.Scripted() {
		t.Fatalf("the page keeps %+v", page.Scripts)
	}
	var kept []string
	for _, n := range page.Doc.HTML().Children()[0].Children() {
		if !n.IsText() {
			kept = append(kept, webdom.TagName(n))
		}
	}
	if got := strings.Join(kept, ","); got != "title,meta,script" {
		t.Errorf("the head of the page holds %s", got)
	}
	if handler, _ := page.Doc.ByID("p").Attr("onclick"); handler != "go()" {
		t.Errorf("the handler kept is %q", handler)
	}
	if href, _ := page.Doc.ByID("a").Attr("href"); href != "/next" {
		t.Errorf("the link's href is %q", href)
	}
	content := page.Tree.Content(page.Tree.byID("t"))
	if content == nil || webdom.TagName(webdom.FirstChild(content)) != "b" {
		t.Error("the template's content is not kept apart")
	}
	srv, seen := answers(t, by)
	plain := load(t, srv.URL+"/")
	if plain.Scripted() || seen.has("/app.js") {
		t.Error("without scripts the page keeps one, or fetched it")
	}
	if template := plain.Doc.ByID("t"); template == nil || len(template.Children()) != 0 {
		t.Error("without scripts the page has no template, or what it holds is among its elements")
	}
	if _, kept := plain.Doc.ByID("p").Attr("onclick"); kept {
		t.Error("without scripts a handler is kept")
	}
}

func TestARefreshInANoscriptIsFollowedOnlyWithoutScripts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if r.URL.Path == "/plain" {
			_, _ = w.Write([]byte(`<title>Plain</title><p>no script</p>`))
			return
		}
		_, _ = w.Write([]byte(`<head><title>App</title><noscript><meta http-equiv="refresh" ` +
			`content="0; url=&quot;/plain&quot;"><style>body { display: none }</style></noscript></head><p>app</p>`))
	}))
	t.Cleanup(srv.Close)
	nothing := func(string) {}
	for _, c := range []struct {
		scripts bool
		title   string
	}{{false, "Plain"}, {true, "App"}} {
		loader := &Loader{Client: fetch.New(nil), Scripts: c.scripts}
		if page := loader.Load(t.Context(), srv.URL+"/", Links{Open: nothing, Over: nothing}); page.Title != c.title {
			t.Errorf("with scripts %v the page is %q at %s, want %q: %v", c.scripts, page.Title, page.Address, c.title, page.Err)
		}
	}
}
