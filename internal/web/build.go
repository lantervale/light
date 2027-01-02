package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/policy"
	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/blobs"
	"github.com/lantervale/light/pkg/content"
	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/identity"
	"github.com/lantervale/light/pkg/netlog"
)

// fetchers is how many of a page's sheets and scripts are fetched at
// once: more than a host is asked at once over HTTP/1.1, which is the
// transport's to hold, so that those HTTP/2 carries together go
// together.
const fetchers = 32

// pictureTimeout is how long one picture of a page may take.
const pictureTimeout = 15 * time.Second

// icons are the addresses the site's icon is asked at, in order: those
// the page links to (rel icon), then /favicon.ico. They are read from
// the tree before anything else has it: the icon is fetched while the
// document is built, which takes the tree apart.
func (b *builder) icons(root *webdom.Node, from *url.URL) []string {
	var refs []string
	var walk func(n *webdom.Node)
	walk = func(n *webdom.Node) {
		if webdom.IsHTML(n, webdom.Link) &&
			slices.Contains(strings.Fields(strings.ToLower(attr(n, "rel"))), "icon") {
			refs = append(refs, attr(n, "href"))
		}
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			walk(c)
		}
	}
	walk(root)
	var at []string
	add := func(address string) {
		if address != "" && len(at) < maxIcons {
			at = append(at, address)
		}
	}
	for _, ref := range refs {
		add(b.resolveFrom(from, ref))
	}
	add(b.resolveFrom(b.base, "/favicon.ico"))
	return at
}

// iconComing asks for the site's icon, and gives it when it comes. ctx
// outlives the page's load, and done lets go of it.
func (b *builder) iconComing(ctx context.Context, done func(), at []string) <-chan []byte {
	coming := make(chan []byte, 1)
	go func() {
		defer done()
		coming <- b.icon(ctx, at)
	}()

	return coming
}

// icon is the site's icon: the first of the addresses that answers
// with a picture light can draw.
func (b *builder) icon(ctx context.Context, at []string) []byte {
	ctx = asking(netlog.As(ctx, b.loader.by(), netlog.Image), identity.Image)
	for _, address := range at {
		answer, err := b.iconAt(ctx, address)
		if err != nil || !answer.OK() {
			continue
		}
		if pic := favicon(address, answer.Header.Get("Content-Type"), answer.Body); pic != nil {
			return pic
		}
	}
	return nil
}

func (b *builder) iconAt(ctx context.Context, address string) (*fetch.Answer, error) {
	timed, cancel := context.WithTimeout(ctx, pictureTimeout)
	defer cancel()

	return b.loader.Client.Get(timed, address, identity.Accept(identity.Image))
}

// favicon is a site's icon as a picture ui draws, nil for what is none:
// a PNG, JPEG, GIF, WebP or SVG as it is, and of an ICO file its widest
// picture stored as a PNG.
func favicon(address, contentType string, data []byte) []byte {
	if kind, _ := content.Of(contentType, data, address); kind != content.Picture {
		return nil
	}
	return content.Drawable(data)
}

// titleOf is what the document root is called: the first title of HTML in it, or, where it is an
// svg, that svg's own title. The titles of pictures in a page name the pictures.
func titleOf(root *webdom.Node) string {
	isTitle := func(n *webdom.Node) bool { return webdom.IsHTML(n, webdom.Title) }
	if svg := childOf(root, func(n *webdom.Node) bool { return webdom.IsSVG(n, webdom.Svg) }); svg != nil {
		title := childOf(svg, func(n *webdom.Node) bool { return webdom.IsSVG(n, webdom.Title) })

		return spaced(title)
	}

	return spaced(firstIn(root, isTitle))
}

// spaced is the text of a title with one space for each run of them, "" for none.
func spaced(title *webdom.Node) string {
	if title == nil {
		return ""
	}

	return strings.Join(strings.Fields(textIn(title)), " ")
}

// textIn is all the text that an element holds, in its elements too.
func textIn(n *webdom.Node) string {
	var text strings.Builder
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		switch webdom.KindOf(c) { //nolint:exhaustive // the others say nothing
		case webdom.KindText, webdom.KindCDATA:
			text.WriteString(webdom.Text(c))
		case webdom.KindElement:
			text.WriteString(textIn(c))
		}
	}

	return text.String()
}

func childOf(n *webdom.Node, is func(*webdom.Node) bool) *webdom.Node {
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if is(c) {
			return c
		}
	}

	return nil
}

// firstIn is the first node under n, in the order of the document, that is what is asked for.
func firstIn(n *webdom.Node, is func(*webdom.Node) bool) *webdom.Node {
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if is(c) {
			return c
		}
		if found := firstIn(c, is); found != nil {
			return found
		}
	}

	return nil
}

// stylesheet is a sheet's text and the address it came from.
type stylesheet struct {
	text string
	from *url.URL
	// node is the style element or the link it is of.
	node *webdom.Node
	// prepared is the sheet parsed where its text arrived, on the fetch's
	// goroutine, so the Document takes it without parsing.
	prepared *css.PreparedSheet
	// lost is why a link's sheet could not be had.
	lost error
}

// prepare parses the sheet's text as the Document will read it, where
// the text is: a style element's at once, a link's once fetched.
func (s *stylesheet) prepare() {
	opts := []ui.SheetOption{ui.AsBrowser()}
	if s.from != nil {
		opts = append(opts, ui.From(s.from.String()))
	}
	if media := attr(s.node, "media"); media != "" {
		opts = append(opts, css.InMedia(media))
	}
	s.prepared = css.PrepareSheet(s.text, opts...)
}

// builder makes a page's Document: its sheets fetched first, then the
// HTML tree as ui elements.
type builder struct {
	loader     *Loader
	askedFonts askedFonts
	// base is the address the page is at, and references where what it
	// links to is read from.
	base       *url.URL
	references *references
	strays     bool
	links      Links
	// preloads are the sheets and scripts asked for as the page's HTML
	// came, nil for none.
	preloads *preloads
	// sheets are the page's style elements and linked stylesheets in
	// document order.
	sheets []stylesheet
	// styled is what the Document has of each, for a page with a tree.
	styled map[*webdom.Node]Styled
	// tree is the page as scripts read it, nil for a page loaded
	// without them, and scripts the page's.
	tree    *Tree
	scripts []*Script
	// xml is set for a page read by XML's rules.
	xml bool
	// quirks is set for a page in quirks mode.
	quirks bool
	// doc is the Document built, and charset the encoding the page came
	// in, which its forms are sent in.
	doc     *ui.Document
	charset string
	// frames are the iframe elements built.
	frames *Frames
	// fetchingLate holds a place for each script under way that the page does not wait for.
	fetchingLate chan struct{}
	// policy is the page's as far as its HTML is read: a meta holds what comes after it.
	policy policy.List
	// pressed is the submitter last clicked, until ui submits its form.
	pressed *ui.Node
	// watch is what became of the pictures ui asked the page for.
	watch *pictureWatch
}

func newBuilder(l *Loader, base *url.URL, links Links) *builder {
	b := &builder{
		loader:     l,
		base:       base,
		references: &references{},
		links:      links,
		frames:     &Frames{},
		watch:      &pictureWatch{},

		fetchingLate: make(chan struct{}, fetchers),
	}
	if l.Scripts {
		b.tree = &Tree{b: b, templates: map[*webdom.Node]*webdom.Node{}}
	}
	return b
}

// destination is the address a link's href leads to, "" for none. A
// href that ends with a bare "#" keeps it: it is the top of its page.
func (b *builder) destination(href string) string {
	address := b.resolve(href)
	if address != "" && strings.HasSuffix(strings.TrimSpace(href), "#") {
		address += "#"
	}
	return address
}

// resolve is ref as an address of the page's, "" for one light fetches
// none at: an address of the web, and a file's for a page that is a file.
func (b *builder) resolve(ref string) string { return b.resolveFrom(b.reads(), ref) }

// loadable is resolve for what a script or a link of a sheet names, which may hold it as well.
func (b *builder) loadable(ref string) string {
	if address, embedded := Embedded(ref); embedded {
		return address
	}
	return b.resolve(ref)
}

// readsOf is the address the references of the sheet at address are read from: its own, and the page's
// for one its address holds.
func (b *builder) readsOf(address string) *url.URL {
	if _, embedded := Embedded(address); embedded {
		return b.reads()
	}
	from, _ := url.Parse(address)
	return from
}

// reads is the address the page's references are read from.
func (b *builder) reads() *url.URL {
	if at := b.references.address(); at != nil {
		return at
	}
	return b.base
}

// resolveFrom is resolve for a reference read from from.
func (b *builder) resolveFrom(from *url.URL, ref string) string {
	u, err := from.Parse(strings.TrimSpace(ref))
	if err != nil {
		return ""
	}
	web := u.Scheme == schemeHTTP || u.Scheme == schemeHTTPS
	local := u.Scheme == schemeFile && b.base.Scheme == schemeFile
	if !web && !local {
		return ""
	}
	return u.String()
}

// load fetches the stylesheets root links to, a few at a time. What is
// before base, the page's base element or nil, is read from the page's
// own address, as in a browser that asks for it as the page comes.
func (b *builder) load(ctx context.Context, root, base *webdom.Node) {
	var wg sync.WaitGroup
	limit := make(chan struct{}, fetchers)
	links := 0
	var walk func(n *webdom.Node)
	walk = func(n *webdom.Node) {
		if webdom.KindOf(n) == webdom.KindElement {
			switch {
			case n == base:
				b.references.follow(base, b.base)
			case isAlsoSVG(n, webdom.Style) && webdom.FirstChild(n) != nil:
				b.sheets = append(b.sheets, stylesheet{text: webdom.Text(webdom.FirstChild(n)), from: b.reads(), node: n})
				b.sheets[len(b.sheets)-1].prepare()
			case holdsPolicy(n) && webdom.IsHTML(webdom.Parent(n), webdom.Head):
				b.policy = b.policy.And(attr(n, "content"), b.base)
			case isAlsoSVG(n, webdom.Script) && b.tree != nil:
				b.script(ctx, n, &wg, limit)
			case linked(n) && links < maxSheets:
				if address := b.loadable(attr(n, "href")); address != "" {
					links++
					from := b.readsOf(address)
					b.sheets = append(b.sheets, stylesheet{from: from, node: n})
					into := &b.sheets[len(b.sheets)-1]
					wg.Add(1)
					go func() {
						defer wg.Done()
						limit <- struct{}{}
						defer func() { <-limit }()
						b.sheet(netlog.As(ctx, b.loader.by(), netlog.Stylesheet), address, into)
					}()
				}
			}
		}
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			walk(c)
		}
	}
	// The slice must not grow while fetches write into it.
	b.sheets = make([]stylesheet, 0, maxSheets+countStyles(root))
	walk(root)
	wg.Wait()
}

// script keeps the script element n, its source fetched meanwhile when
// it names one.
func (b *builder) script(ctx context.Context, n *webdom.Node, wg *sync.WaitGroup, limit chan struct{}) {
	kind := ScriptKind(n)
	if _, fallback := lookup(n, "nomodule"); kind == "" || kind == ClassicScript && fallback {
		return
	}
	s := &Script{
		Address:   b.base.String(),
		Node:      n,
		Module:    kind == ModuleScript,
		ImportMap: kind == ImportMap,
		Policy:    b.policy,
	}
	_, deferred := lookup(n, "defer")
	_, async := lookup(n, "async")
	src, external := lookup(n, "src")
	s.Deferred = s.Module || external && (deferred || async)
	s.Async = external && async || s.Module && async
	if webdom.FirstChild(n) != nil && !external {
		s.Source = cut(webdom.Text(webdom.FirstChild(n)))
	}
	b.scripts = append(b.scripts, s)
	by := LetBy(n)
	by.Parsed = true
	switch {
	case !external:
		s.Refused = b.policy.Text(s.Source, by)
		return
	case s.ImportMap:
		s.Skipped = "it is an import map with a src, and one is read only from the page itself"
		return
	}
	if len(b.scripts) > maxScripts {
		s.Skipped = "it is past the first " + strconv.Itoa(maxScripts) + " scripts of the page"
		return
	}
	address := b.loadable(src)
	if address == "" {
		s.Skipped = fmt.Sprintf("its src %q is no http, https or data address", src)
		return
	}
	s.Address = address
	if s.Module {
		return
	}
	held := s.Policy
	if s.Refused = refusedBy(held, by, address); s.Refused != nil {
		return
	}
	fetch := func(ctx context.Context) gotScript {
		recorded := netlog.As(ctx, b.loader.by(), netlog.Script)
		return b.loader.letScript(recorded, held, by, address, AskingOf(n))
	}
	if _, embedded := Embedded(address); s.Deferred && !embedded {
		s.Coming = b.comes(ctx, b.preloads.askedScript(aheadOf(address, n)), fetch)
		return
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		limit <- struct{}{}
		defer func() { <-limit }()
		var got gotScript
		if ahead := b.preloads.script(aheadOf(address, n)); ahead != nil && ahead.refused == nil {
			got = ahead.gotScript
		} else {
			got = fetch(ctx)
		}
		s.Source, s.Address, s.Skipped, s.Refused = got.source, got.address, got.skipped, got.refused
	}()
}

// ordered are the page's scripts in the order they run: as the page
// has them, those that wait for it (defer, async) after the others.
func (b *builder) ordered() []Script {
	var now, later []Script
	for _, s := range b.scripts {
		if s.Deferred {
			later = append(later, *s)
		} else {
			now = append(now, *s)
		}
	}
	return append(now, later...)
}

// sheet fetches the sheet at address into the place kept for it: its
// text, and the address it came from after its redirects, which its
// url() are fetched from. One that cannot be fetched stays empty.
func (b *builder) sheet(ctx context.Context, address string, into *stylesheet) {
	if _, embedded := Embedded(address); embedded {
		into.text, into.lost = HeldSheet(address, AskingOf(into.node).Integrity, b.quirks)
		into.prepare()
		return
	}
	var answer *fetch.Answer
	var err error
	if got := b.preloads.sheet(aheadOf(address, into.node)); got != nil {
		answer, err = got.answer, got.err
	} else {
		answer, err = b.fetchSheet(ctx, address, AskingOf(into.node))
	}
	if err == nil && !answer.OK() {
		err = fmt.Errorf("the server answered %d %s", answer.Status, http.StatusText(answer.Status))
	}
	if err != nil {
		into.lost = err
		into.prepare()
		return
	}
	into.text, into.from = cut(answer.Code()), answer.URL
	into.prepare()
}

// fetchSheet asks for the sheet at address, as the link that names it does.
func (b *builder) fetchSheet(ctx context.Context, address string, by Asking) (*fetch.Answer, error) {
	return b.loader.namedBy(asking(ctx, identity.Style), address, identity.Accept(identity.Style), by)
}

func countStyles(n *webdom.Node) int {
	count := 0
	if isAlsoSVG(n, webdom.Style) {
		count = 1
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		count += countStyles(c)
	}
	return count
}

// exactText is the sheet under a page's own in a light that draws
// text exact: of no weight, so any rule of the page wins.
const exactText = `:where(:root) { -webkit-font-smoothing: antialiased; }`

// unplayedText is the sheet under a page's own that hides what light does not play, and
// what a page writes in it for a browser that does not know it. It wins over the page, as
// scriptedText does.
const unplayedText = `@layer light-unplayed {
	audio,
	embed,
	object,
	video {
		display: none !important;
	}
}`

// scriptedText is the sheet under a page's own in a light that runs its scripts: what is for
// a browser that runs none stays hidden, whatever the page says, as in a browser. An
// !important rule of the first layer wins over any rule of the page's, those !important too.
const scriptedText = `@layer light-scripted {
	noscript {
		display: none !important;
	}
}`

func (b *builder) document(ctx context.Context, root *webdom.Node) *ui.Document {
	opts := options()
	if b.quirks {
		opts = append(opts, css.CSS(quirksText))
	}
	if b.loader.Exact {
		opts = append(opts, css.CSS(exactText))
	}
	for _, sheet := range b.sheets {
		if b.tree == nil {
			opts = append(opts, css.CSSPrepared(sheet.prepared))
		}
	}
	if b.tree != nil {
		opts = append(opts, ui.KeysFirst(), css.CSS(scriptedText))
	}
	if b.xml {
		opts = append(opts, ui.ExactNames())
	}
	if b.loader.Zoom > 0 {
		opts = append(opts, ui.Zoom(b.loader.Zoom))
	}
	doc := ui.NewDocument(append(opts,
		ui.Page(root),
		ui.FetchImages(b.watch.watched(b.picture(ctx))),
		ui.FetchFonts(b.fonts(ctx)),
		css.FetchSheets(b.imports(ctx)))...)
	b.doc = doc
	if b.tree != nil {
		b.style(doc)
		b.tree.bind(root, doc)
		return doc
	}
	b.hangAll(root)

	return doc
}

var errNoPictures = errors.New("light is set not to load pictures")

// pictures fetches the page's pictures as ui asks for them, long after
// its load: an http or https address as it is, anything else as a
// reference from the page's address. They are recorded where ctx says,
// and outlive it.
func (b *builder) picture(ctx context.Context) ui.ImageFetcher {
	detached := context.WithoutCancel(ctx)
	return func(ref string, modifiers ui.RequestModifiers) ([]byte, error) {
		if b.loader.NoPictures {
			return nil, errNoPictures
		}
		if blobs.Is(ref) {
			return b.picturesMade(ref)
		}
		address := b.resolve(ref)
		if address == "" {
			return nil, fmt.Errorf("%q is no http or https address", ref)
		}
		timed, cancel := context.WithTimeout(detached, pictureTimeout)
		defer cancel()
		if modifiers == (ui.RequestModifiers{}) {
			return b.loader.Picture(timed, address)
		}
		return b.loader.PictureAs(timed, address, modifiers)
	}
}

var errNotMade = errors.New("its blob: address stands for nothing this page may show")

// picturesMade is the picture a script made, at its blob: address.
func (b *builder) picturesMade(address string) ([]byte, error) {
	if b.tree == nil {
		return nil, errNotMade
	}
	made := b.tree.scriptPictures.Load()
	if made == nil {
		return nil, errNotMade
	}

	data, found := (*made)(address)
	switch {
	case !found:
		return nil, errNotMade
	case len(data) > maxPicture:
		return nil, errPictureSize
	}
	return data, nil
}

// open opens address where target says, in the page's own tab or frame
// when it says nothing.
func (b *builder) open(address, target string) {
	if target != "" && b.links.Aimed != nil && b.links.Aimed(address, target) {
		return
	}
	b.links.Open(address)
}

func attr(n *webdom.Node, name string) string {
	value, _ := lookup(n, name)
	return value
}

// lookup is n's attribute name, and whether it has one.
func lookup(n *webdom.Node, name string) (string, bool) {
	for a := range webdom.AttributesOf(n) {
		if a.Local() == name && readByHTML(a) {
			return a.Value, true
		}
	}
	return "", false
}

// readByHTML reports whether HTML's rules read an attribute: one of no namespace, or one of XML, XLink
// or a declaration under its usual prefix, as HTML's parser knows it. Any other is one XML or a script
// gave a namespace.
func readByHTML(a webdom.Attribute) bool {
	switch a.Namespace {
	case "":
		return true
	case xmlAddress:
		return a.Prefix == xmlPrefix
	case xmlnsAddress:
		return a.Prefix == xmlnsPrefix
	case xlinkAddress:
		return a.Prefix == xlinkPrefix
	}

	return false
}

// inHTML reports whether n is an element of HTML.
func inHTML(n *webdom.Node) bool { return webdom.NamespaceOf(n) == webdom.NamespaceHTML }
