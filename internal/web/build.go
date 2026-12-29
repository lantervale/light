package web

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	emberhtml "github.com/lantervale/ember/html"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"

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
		if webdom.KindOf(n) == webdom.KindElement && webdom.AtomOf(n) == atom.Link &&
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

// icon is the site's icon: the first of the addresses that answers
// with a picture light can draw.
func (b *builder) icon(ctx context.Context, at []string) []byte {
	for _, address := range at {
		answer, err := b.loader.Client.Get(asking(netlog.As(ctx, b.loader.by(), netlog.Image), identity.Image), address,
			identity.Accept(identity.Image))
		if err != nil || !answer.OK() {
			continue
		}
		if pic := favicon(address, answer.Header.Get("Content-Type"), answer.Body); pic != nil {
			return pic
		}
	}
	return nil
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

func titleOf(n *webdom.Node) string {
	if webdom.KindOf(n) == webdom.KindElement && webdom.AtomOf(n) == atom.Title && webdom.FirstChild(n) != nil {
		return strings.Join(strings.Fields(webdom.Text(webdom.FirstChild(n))), " ")
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if t := titleOf(c); t != "" {
			return t
		}
	}
	return ""
}

//nolint:gochecknoglobals // the builder's table
var elements = map[string]func(...ui.Arg) *ui.Node{
	"div":        emberhtml.Div,
	"section":    emberhtml.Section,
	"header":     emberhtml.Header,
	"footer":     emberhtml.Footer,
	"nav":        emberhtml.Nav,
	"main":       emberhtml.Main,
	"aside":      emberhtml.Aside,
	"article":    emberhtml.Article,
	"p":          emberhtml.P,
	"h1":         emberhtml.H1,
	"h2":         emberhtml.H2,
	"h3":         emberhtml.H3,
	"h4":         emberhtml.H4,
	"span":       emberhtml.Span,
	"strong":     emberhtml.Strong,
	"em":         emberhtml.Em,
	"code":       emberhtml.Code,
	"kbd":        emberhtml.Kbd,
	"samp":       emberhtml.Samp,
	"pre":        emberhtml.Pre,
	"label":      emberhtml.Label,
	"button":     emberhtml.Button,
	"input":      emberhtml.Input,
	"select":     emberhtml.Select,
	"option":     emberhtml.Option,
	"textarea":   emberhtml.Textarea,
	"details":    emberhtml.Details,
	"summary":    emberhtml.Summary,
	"table":      emberhtml.Table,
	"thead":      emberhtml.Thead,
	"tbody":      emberhtml.Tbody,
	"tfoot":      emberhtml.Tfoot,
	"caption":    emberhtml.Caption,
	"tr":         emberhtml.Tr,
	"th":         emberhtml.Th,
	"td":         emberhtml.Td,
	"progress":   emberhtml.Progress,
	"meter":      emberhtml.Meter,
	"img":        emberhtml.Img,
	"hr":         emberhtml.Hr,
	"ul":         emberhtml.Ul,
	"ol":         emberhtml.Ol,
	"li":         emberhtml.Li,
	"menu":       emberhtml.Menu,
	"dl":         emberhtml.Dl,
	"dt":         emberhtml.Dt,
	"dd":         emberhtml.Dd,
	"h5":         emberhtml.H5,
	"h6":         emberhtml.H6,
	"blockquote": emberhtml.Blockquote,
	"figure":     emberhtml.Figure,
	"figcaption": emberhtml.Figcaption,
	tagForm:      emberhtml.Form,
	"fieldset":   emberhtml.Fieldset,
	"legend":     emberhtml.Legend,
	"address":    emberhtml.Address,
	"center":     emberhtml.Center,
	"hgroup":     emberhtml.Hgroup,
	"search":     emberhtml.Search,
	"br":         emberhtml.Br,
	"a":          emberhtml.A,
	"b":          emberhtml.B,
	"i":          emberhtml.I,
	"u":          emberhtml.U,
	"s":          emberhtml.S,
	"small":      emberhtml.Small,
	"big":        emberhtml.Big,
	"sub":        emberhtml.Sub,
	"sup":        emberhtml.Sup,
	"abbr":       emberhtml.Abbr,
	"cite":       emberhtml.Cite,
	"q":          emberhtml.Q,
	"mark":       emberhtml.Mark,
	"time":       emberhtml.Time,
	"var":        emberhtml.Var,
	"font":       emberhtml.Font,
	"del":        emberhtml.Del,
	"ins":        emberhtml.Ins,
	"dfn":        emberhtml.Dfn,
	"bdi":        emberhtml.Bdi,
	"bdo":        emberhtml.Bdo,
	"data":       emberhtml.Data,
	"picture":    emberhtml.Picture,
	"source":     emberhtml.Source,
	"dialog":     emberhtml.Dialog,
	"ruby":       emberhtml.Ruby,
	"rb":         emberhtml.Rb,
	"rt":         emberhtml.Rt,
	"rtc":        emberhtml.Rtc,
	"rp":         emberhtml.Rp,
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
	loader *Loader
	// base is the address the page is at, and references where what it
	// links to is read from.
	base       *url.URL
	references *references
	strays     strayFields
	// svgIDs are the page's elements by id as it is built, nil until an svg
	// element refers to one outside itself (svgByID).
	svgIDs map[string]*webdom.Node
	links  Links
	// preloads are the sheets and scripts asked for as the page's HTML
	// came, nil for none.
	preloads *preloads
	// sheets are the page's style elements and linked stylesheets in
	// document order.
	sheets []stylesheet
	// styled is what the Document has of each, for a page with a tree.
	styled map[*webdom.Node]Styled
	count  int
	// full is set once an element was left out for being past those a page
	// is built up to: nothing after it is built either.
	full bool
	// extent tells whoever shows the page whether it was cut there.
	extent *extent
	// tree is the page as scripts read it, nil for a page loaded
	// without them, and scripts the page's.
	tree    *Tree
	scripts []*Script
	// xml is set for a page read by XML's rules.
	xml bool
	// quirks is set for a page in quirks mode, and held are its table cells
	// whose pictures are kept on one line.
	quirks bool
	held   map[*webdom.Node]struct{}
	// doc is the Document built, and charset the encoding the page came
	// in, which its forms are sent in.
	doc     *ui.Document
	charset string
	// frames are the iframe elements built.
	frames *Frames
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
		held:       map[*webdom.Node]struct{}{},
		extent:     &extent{},
	}
	if l.Scripts {
		b.tree = &Tree{b: b, shown: map[*webdom.Node]*ui.Node{}, of: map[*ui.Node]*webdom.Node{},
			contents: map[*webdom.Node]*webdom.Node{}, templates: map[*webdom.Node]*webdom.Node{}}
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
			case webdom.AtomOf(n) == atom.Style && webdom.FirstChild(n) != nil:
				b.sheets = append(b.sheets, stylesheet{text: webdom.Text(webdom.FirstChild(n)), from: b.reads(), node: n})
				b.sheets[len(b.sheets)-1].prepare()
			case webdom.AtomOf(n) == atom.Script && b.tree != nil:
				b.script(ctx, n, &wg, limit)
			case linked(n) && links < maxSheets:
				if address := b.resolve(attr(n, "href")); address != "" {
					links++
					from, _ := url.Parse(address)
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
	s := &Script{Address: b.base.String(), Node: n, Module: kind == ModuleScript, ImportMap: kind == ImportMap}
	_, deferred := lookup(n, "defer")
	_, async := lookup(n, "async")
	src, external := lookup(n, "src")
	s.Deferred, s.Async = s.Module || external && (deferred || async), s.Module && async
	if webdom.FirstChild(n) != nil && !external {
		s.Source = cut(webdom.Text(webdom.FirstChild(n)))
	}
	b.scripts = append(b.scripts, s)
	switch {
	case !external:
		return
	case s.ImportMap:
		s.Skipped = "it is an import map with a src, and one is read only from the page itself"
		return
	}
	if len(b.scripts) > maxScripts {
		s.Skipped = "it is past the first " + strconv.Itoa(maxScripts) + " scripts of the page"
		return
	}
	address := b.resolve(src)
	if address == "" {
		s.Skipped = fmt.Sprintf("its src %q is no http or https address", src)
		return
	}
	s.Address = address
	if s.Module {
		return
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		limit <- struct{}{}
		defer func() { <-limit }()
		if got := b.preloads.script(address); got != nil {
			s.Source, s.Address, s.Skipped = got.source, got.address, got.skipped
			return
		}
		s.Source, s.Address, s.Skipped = b.loader.Script(netlog.As(ctx, b.loader.by(), netlog.Script), address)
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
	var answer *fetch.Answer
	var err error
	if got := b.preloads.sheet(address); got != nil {
		answer, err = got.answer, got.err
	} else {
		answer, err = b.fetchSheet(ctx, address)
	}
	if err != nil || !answer.OK() {
		into.prepare()
		return
	}
	into.text, into.from = cut(answer.Code()), answer.URL
	into.prepare()
}

// fetchSheet asks for the sheet at address.
func (b *builder) fetchSheet(ctx context.Context, address string) (*fetch.Answer, error) {
	return b.loader.Client.Get(asking(ctx, identity.Style), address, identity.Accept(identity.Style))
}

func countStyles(n *webdom.Node) int {
	count := 0
	if webdom.KindOf(n) == webdom.KindElement && webdom.AtomOf(n) == atom.Style {
		count = 1
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		count += countStyles(c)
	}
	return count
}

// exactText is the sheet under a page's own in a light that draws
// text exact: of no weight, so any rule of the page wins.
const exactText = `:where(html) { -webkit-font-smoothing: antialiased; }`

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
	if b.loader.Zoom > 0 {
		opts = append(opts, ui.Zoom(b.loader.Zoom))
	}
	doc := ui.NewDocument(append(opts, ui.FetchImages(b.watch.watched(b.picture(ctx))), ui.FetchFonts(b.fonts(ctx)),
		css.FetchSheets(b.imports(ctx)))...)
	b.doc = doc
	if b.tree != nil {
		b.style(doc)
		b.tree.bind(root, doc)
		return doc
	}
	var place func(n *webdom.Node)
	place = func(n *webdom.Node) {
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			switch {
			case webdom.KindOf(c) != webdom.KindElement:
			case webdom.AtomOf(c) == atom.Html:
				b.attributes(c, doc.HTML())
				place(c)
			case webdom.AtomOf(c) == atom.Head:
				doc.HTML().InsertBefore(b.unseen(c), doc.Body())
			case webdom.AtomOf(c) == atom.Body:
				b.attributes(c, doc.Body())
				b.children(c, doc.Body())
			default:
				place(c)
			}
		}
	}
	place(root)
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

// afresh has as many elements built again as a page is built up to, for
// what a script adds.
func (b *builder) afresh() { b.count, b.full = 0, false }

// builds reports whether an element is built for n.
func (b *builder) builds(n *webdom.Node) bool {
	if webdom.KindOf(n) != webdom.KindElement || undrawn(n) {
		return false
	}
	if b.tree != nil {
		return b.tree.drawn(n)
	}

	return webdom.AtomOf(n) != atom.Noscript
}

func (b *builder) children(n *webdom.Node, into *ui.Node) {
	for c := webdom.FirstChild(n); c != nil && !b.full; c = webdom.NextSibling(c) {
		if b.count >= maxElements && b.builds(c) {
			b.full = true
			b.extent.stopped(n, b.tree)
			return
		}

		switch {
		case b.tree != nil:
			if u := b.tree.made(c); u != nil {
				into.Append(u)
			}
		case webdom.IsText(c):
			ui.Text(webdom.Text(c)).Apply(into)
		case webdom.KindOf(c) != webdom.KindElement:
		case webdom.AtomOf(c) == atom.Noscript:
			b.children(c, into)
		case undrawn(c):
			into.Append(b.unseen(c))
		default:
			b.count++
			into.Append(b.element(c))
		}
	}
}

// unseen is the ui element of n, one never drawn, in a page without a tree. What a
// template holds is not among its children, as in a browser.
func (b *builder) unseen(n *webdom.Node) *ui.Node {
	e := undrawnElement(webdom.TagName(n))
	b.attributes(n, e)
	if webdom.AtomOf(n) != atom.Template {
		b.children(n, e)
	}

	return e
}

// undrawnElement is an element of HTML that ui holds in its place and never draws.
func undrawnElement(name string) *ui.Node { return dom.NewElementNS(webdom.NamespaceHTML, name) }

// element is the ui element of n with what n holds: the one the page's
// tree has of it from then on, when the page has a tree.
func (b *builder) element(n *html.Node) *ui.Node {
	if pictured(n) {
		e := emberhtml.Svg(b.svgPicture(n))
		if b.tree != nil {
			b.count++
			b.tree.keep(n, e)
		}
		b.attributes(n, e)
		return e
	}
	if n.DataAtom == atom.Iframe && n.Namespace == "" {
		return b.frame(n)
	}
	if n.DataAtom == atom.Canvas && n.Namespace == "" {
		return b.canvas(n)
	}
	e := b.make(webdom.NamespaceOf(n), webdom.TagName(n))
	if b.tree != nil {
		b.count++
		b.tree.keep(n, e)
	}
	b.attributes(n, e)
	if n.DataAtom == atom.A && b.tree == nil {
		b.link(e, n)
	}
	b.children(n, e)
	b.hold(n, e)
	return e
}

// frame is the iframe element of n, which shows nothing until whoever shows
// the page gives it a document: what n holds is for browsers that show none,
// and is held undrawn. A document that panics in it empties it, for whoever shows it to say.
func (b *builder) frame(n *webdom.Node) *ui.Node {
	e := emberhtml.Iframe(nil, ui.Guarded())
	if b.tree != nil {
		b.count++
		b.tree.keep(n, e)
	}
	b.attributes(n, e)
	b.children(n, e)
	b.frames.add(e)
	return e
}

// canvas is the canvas element of n, blank as a canvas no script draws
// on, of its width and height attributes' size: what n holds is for
// browsers that draw no canvas, and is held undrawn.
func (b *builder) canvas(n *webdom.Node) *ui.Node {
	e := emberhtml.Canvas(func(*twod.Canvas) {})
	if b.tree != nil {
		b.count++
		b.tree.keep(n, e)
	}
	b.attributes(n, e)
	b.children(n, e)
	return e
}

// open opens address where target says, in the page's own tab or frame
// when it says nothing.
func (b *builder) open(address, target string) {
	if target != "" && b.links.Aimed != nil && b.links.Aimed(address, target) {
		return
	}
	b.links.Open(address)
}

func (b *builder) attributes(n *webdom.Node, e *ui.Node) {
	e.SetExactNames(b.exactNames(n))

	for a := range webdom.AttributesOf(n) {
		if a.Namespace == "" {
			b.attribute(n, e, a.Name, a.Value)
			continue
		}

		dom.SetAttrNS(e, a.Namespace, a.Name, a.Value)
		speaks(n, e, a.Local())
	}
	if name, value := b.nameStray(n); name != "" {
		e.SetAttr(name, value)
	}
}

// exactNames reports whether the case of n's attributes' names counts:
// on any element but one of HTML's in a page read as HTML.
func (b *builder) exactNames(n *webdom.Node) bool {
	return b.xml || !inHTML(n)
}

// langAttr is the local name of both attributes that say a language: HTML's lang and
// xml:lang.
const langAttr = "lang"

// speaks gives e, the element built for n, the xml:lang of n as its lang, which is what ui
// reads a language from, once the attribute of n of that local name changed. A lang that n
// has itself stays as it is.
func speaks(n *webdom.Node, e *ui.Node, changed string) {
	if changed != langAttr {
		return
	}
	if _, said := webdom.AttrNS(n, "", langAttr); said {
		return
	}

	if language, said := webdom.AttrNS(n, xmlAddress, langAttr); said {
		e.SetAttr(langAttr, language)
	} else {
		e.RemoveAttr(langAttr)
	}
}

// attribute sets on e, the element built for n, an attribute of n's,
// unless it is one that stays off it.
func (b *builder) attribute(n *webdom.Node, e *ui.Node, key, value string) {
	if !b.skips(n, key) {
		e.SetAttr(key, value)
	}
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
