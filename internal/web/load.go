package web

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // the pictures of the web, beside ui's PNG
	_ "image/jpeg"
	"net/http"
	"net/url"
	"slices"
	"strings"

	_ "golang.org/x/image/webp" // and WebP

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/policy"
	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/content"
	"github.com/lantervale/light/pkg/cookies"
	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/frames"
	"github.com/lantervale/light/pkg/httpcache"
	"github.com/lantervale/light/pkg/identity"
	"github.com/lantervale/light/pkg/localnet"
	"github.com/lantervale/light/pkg/netlog"
)

// Who asks for what, as the network panel names it.
const (
	byRefresh  = "refresh"
	byDocument = "document"
	byFrame    = "frame"
	byPicture  = "picture"
)

// The schemes of the addresses light opens.
const (
	schemeHTTP  = "http"
	schemeHTTPS = "https"
	schemeFile  = "file"
)

// asking is ctx for one request of the page ctx is for, by what it is
// for.
func asking(ctx context.Context, dest identity.Destination) context.Context {
	return fetch.Asking(ctx, identity.Request{Destination: dest})
}

// Loader loads pages through its client.
type Loader struct {
	Client *fetch.Client
	// NoPictures leaves a page's pictures unfetched, and NoRefresh a
	// page that refreshes elsewhere at once where it is.
	NoPictures, NoRefresh bool
	// Zoom is the zoom pages are built at, 1 when 0.
	Zoom float32
	// Scripts keeps a page's scripts, fetched with it, and builds it as
	// they need it (tree.go).
	Scripts bool
	// Frame is the frame the pages are loaded for, nil for a tab's own.
	Frame *Frame
	// Exact draws the pages' text at its exact coverage, without stem
	// darkening, unless a page says how its own is smoothed: for a light
	// a test runner compares the pictures of.
	Exact bool
	// Fonts keeps the pages' fonts from one page to the next, nil to
	// ask for them on every page.
	Fonts *httpcache.Cache
	// Elements is how many elements a page of HTML is read up to, 0 for
	// PageElements.
	Elements int
	// Text is how many bytes of a page's text are read, 0 for PageText.
	Text int
}

// PageElements is how many elements a page is read up to where nothing says it.
const PageElements = 200_000

// PageText is how many bytes of a page's text are read where nothing says it.
const PageText = 4 << 20

func (l *Loader) elements() int {
	if l.Elements == 0 {
		return PageElements
	}

	return l.Elements
}

func (l *Loader) text() int {
	if l.Text == 0 {
		return PageText
	}

	return l.Text
}

// inlineAddress is the address of a frame's srcdoc.
const inlineAddress = "about:srcdoc"

// Inline is the document of a frame's srcdoc, built as a page of the
// web is: it is at the address of holder, the document that holds the
// frame, whose space it shares, and what it links to is read from where
// that of holder is.
func (l *Loader) Inline(ctx context.Context, holder *Page, source string, links Links) *Page {
	space := holder.Space
	page := &Page{Address: inlineAddress, Status: http.StatusOK, Kind: content.Page, Media: "text/html",
		Space: space, Policy: holder.Policy, references: &references{holder: holder.Rebased()}}
	l.build(ctx, page, &fetch.Answer{Address: page.Address, URL: holder.Base, Body: []byte(source), Space: space}, links)
	return page
}

// Object is the document of a frame at a blob: address: what a script of
// holder's origin made, of that type. It is at that address, and what it
// links to by a path leads nowhere from there, but its origin and its
// space are those of holder, the document that holds the frame.
func (l *Loader) Object(ctx context.Context, holder *Page, address, media string, data []byte, links Links) *Page {
	at, err := url.Parse(address)
	if err != nil {
		return &Page{Address: address, Err: err}
	}

	answer := &fetch.Answer{
		Address: address,
		URL:     holder.Base,
		Status:  http.StatusOK,
		Header:  http.Header{typeHeader: {media}},
		Body:    data,
		Space:   holder.Space,
	}
	page := l.readUnder(ctx, answer, links, &references{holder: at}, holder.Policy)
	page.Base = holder.Base

	return page
}

// Quote gives page, a text sent as it is or an answer with nothing in
// it, the document a frame shows it in, for the scripts around it to
// read.
func (l *Loader) Quote(page *Page, links Links) {
	at, err := url.Parse(page.Address)
	if err != nil {
		page.Err = err
		return
	}
	if page.Base != nil {
		at = page.Base
	}

	quoted := &Page{Address: page.Address, Space: page.Space, references: page.references}
	answer := &fetch.Answer{
		Address: page.Address,
		URL:     at,
		Header:  http.Header{"Content-Type": {"text/html; charset=utf-8"}},
		Body:    []byte(quotation(page.Source)),
		Space:   page.Space,
	}
	l.build(context.Background(), quoted, answer, links)

	page.Doc, page.Tree, page.Frames, page.Base = quoted.Doc, quoted.Tree, quoted.Frames, quoted.Base
	page.pictures, page.references, page.Err = quoted.pictures, quoted.references, quoted.Err
	page.extent = quoted.extent
}

// by is who asks for what the documents the Loader loads need.
func (l *Loader) by() string { return l.named(byDocument) }

// named is who asks for something of a page, own for a tab's: what a
// frame's document needs is asked by the frame.
func (l *Loader) named(own string) string {
	if l.Frame != nil {
		return byFrame
	}
	return own
}

// destination is what the documents the Loader loads are for.
func (l *Loader) destination() identity.Destination {
	if l.Frame != nil {
		return identity.Iframe
	}
	return identity.Document
}

// within is ctx for the requests the document at page makes: a third
// party's by the tab's page.
func (l *Loader) within(ctx context.Context, page *url.URL) context.Context {
	switch f := l.Frame; {
	case f == nil || f.Top == nil:
		return cookies.Within(ctx, page)
	case f.Opaque:
		return cookies.Without(ctx)
	case frames.Partition(f.Top, append(slices.Clip(f.Chain), page)) != "":
		return cookies.Framed(ctx, f.Top, true)
	default:
		return cookies.Within(ctx, f.Top)
	}
}

// Local is the page of light's own at address, built from its HTML as
// one of the web is; what it links to is fetched.
func (l *Loader) Local(address, source string, links Links) *Page {
	at, err := url.Parse(address)
	if err != nil {
		return &Page{Address: address, Err: err}
	}
	page := &Page{Address: address, Status: http.StatusOK, Kind: content.Page, Media: "text/html"}
	if !opened(address) {
		page.Space = localnet.Loopback
	}
	ctx, letGo := withLate(context.Background())
	page.letGo = letGo
	l.build(ctx, page, &fetch.Answer{Address: address, URL: at, Body: []byte(source),
		Space: page.Space}, links)
	return page
}

// Load gets the page at address and what it needs, following its
// redirects and an immediate refresh, and builds it. It runs off the
// frame, until ctx ends it; links are called on the frame, by the links
// of the page once it is shown.
func (l *Loader) Load(ctx context.Context, address string, links Links) *Page {
	return l.load(ctx, address, nil, links)
}

// Post is Load for a form sent with a POST: the page is what answers
// it, or where that answer redirects to.
func (l *Loader) Post(ctx context.Context, sent Submission, links Links) *Page {
	return l.load(fetch.Referring(ctx, sent.Referrer), sent.Address, sent.Form, links)
}

// Again makes the page at address of the answer that a page was made of before (SentAnswer):
// what it needs is fetched, and it is not. A script may have named the page otherwise since.
func (l *Loader) Again(ctx context.Context, address string, answer *fetch.Answer, links Links) *Page {
	at, err := url.Parse(address)
	if err != nil {
		return &Page{Address: address, Err: err}
	}
	again := *answer
	again.Address, again.URL = address, at

	page := guarded(ctx, address, func(ctx context.Context) *Page { return l.read(ctx, &again, links, nil) })
	page.answer = answer

	return page
}

// guarded is the page that made makes, or one that says what broke it.
//
//nolint:nonamedreturns // a page that breaks the build is answered from the recover
func guarded(ctx context.Context, address string, made func(context.Context) *Page) (page *Page) {
	ctx, letGo := withLate(ctx)
	defer func() {
		if r := recover(); r != nil {
			page = &Page{Address: address, Err: fmt.Errorf("the page broke light: %v", r)}
		}
		page.Timing, page.letGo = timingOf(ctx), letGo
		if page.Err != nil {
			letGo()
		}
	}()

	return made(ctx)
}

func (l *Loader) load(ctx context.Context, address string, form *fetch.Form, links Links) *Page {
	return guarded(ctx, address, func(ctx context.Context) *Page {
		return l.loadFollowing(ctx, address, form, links)
	})
}

// loadFollowing is load, through the redirects and the refreshes on the way.
func (l *Loader) loadFollowing(ctx context.Context, address string, form *fetch.Form, links Links) *Page {
	timing := timingOf(ctx)
	for hops := 0; ; hops++ {
		timing.Mark(Asked)
		stream, err := l.open(fetch.After(ctx, hops), address, form)
		if err != nil {
			return &Page{Address: address, Err: err}
		}
		timing.settle()
		form = nil
		if l.Frame != nil && l.Frame.Admit != nil {
			if err = l.Frame.Admit(stream.Header, stream.URL); err != nil {
				_ = stream.Close()
				return &Page{Address: stream.Address, Status: stream.Status, Err: err}
			}
		}
		if file := saved(stream); file != nil {
			return file
		}
		scan := l.preload(ctx, stream)
		answer, err := stream.Answer()
		if scan != nil {
			scan.close()
			ctx = withPreloads(ctx, scan.p)
		}
		if err != nil {
			return &Page{Address: address, Err: err}
		}
		timing.Mark(Received)
		hops += answer.Hops
		to, refreshed := refresh(answer, l.Scripts)
		if !refreshed || l.NoRefresh {
			return l.read(ctx, answer, links, nil)
		}
		if hops >= l.Client.MaxRedirects() {
			return &Page{Address: answer.Address, Err: fetch.ErrTooManyRedirects}
		}
		if !opened(to) {
			return &Page{Address: answer.Address,
				Err: fmt.Errorf("it refreshes to %s, and only http and https addresses are opened", to)}
		}
		ctx = localnet.From(netlog.As(ctx, byRefresh, netlog.Document), answer.Space)
		if l.Frame == nil {
			ctx = cookies.From(ctx, answer.URL)
		}
		address, ctx = to, l.refreshing(ctx, answer.URL)
	}
}

// preload has what the HTML of stream links to asked for as it is read,
// with the context its page's builder asks with (build); nil for an
// answer that is no HTML.
func (l *Loader) preload(ctx context.Context, stream *fetch.Stream) *scanner {
	kind, media := content.Of(stream.Header.Get("Content-Type"), stream.Peek(sniffed), stream.Address)
	if kind != content.Page || IsXML(media) {
		return nil
	}
	ctx = fetch.By(l.within(netlog.As(ctx, l.by(), netlog.Other), stream.URL), stream.URL)
	ctx = localnet.From(ctx, stream.Space)
	scan := l.scan(ctx, &builder{loader: l, base: stream.URL, policy: policy.Of(stream.Header, stream.URL)})
	stream.Tee(scan)
	return scan
}

// refreshing is ctx for the navigation a page's refresh begins: the
// page's doing, not the user's, and from the page.
func (l *Loader) refreshing(ctx context.Context, page *url.URL) context.Context {
	return fetch.Asking(fetch.Referring(ctx, ""), identity.Request{Destination: l.destination(), Initiator: page})
}

// accepted is what a navigation says it accepts.
var accepted = identity.Accept(identity.Document) //nolint:gochecknoglobals // a constant a function gives

func (l *Loader) open(ctx context.Context, address string, form *fetch.Form) (*fetch.Stream, error) {
	if form != nil {
		return l.Client.Post(ctx, address, accepted, *form)
	}
	return l.Client.Open(ctx, address, accepted)
}

func opened(address string) bool {
	u, err := url.Parse(address)
	return err == nil && (u.Scheme == schemeHTTP || u.Scheme == schemeHTTPS)
}

// sniffed is how much of an answer says what it is.
const sniffed = 512

// saved is the page of an answer that is saved rather than shown: one
// its server sends as an attachment, or of a kind light neither reads
// nor draws. Its body is left unread, whatever its size: a download
// asks for it again. It is nil for an answer that is shown.
func saved(stream *fetch.Stream) *Page {
	disposition := stream.Header.Get("Content-Disposition")
	kind, media := content.Of(stream.Header.Get("Content-Type"), stream.Peek(sniffed), stream.Address)
	if !stream.OK() || len(stream.Peek(1)) == 0 || (kind != content.Download && !content.Attachment(disposition)) {
		return nil
	}
	defer stream.Close()
	name := content.SaveName(disposition, stream.Address, media)
	return &Page{Address: stream.Address, Status: stream.Status, Kind: content.Download, Media: media,
		FileName: name, Title: name}
}

// read makes the page of an answer, by its status, then by its kind: what
// it links to is read from where from says, its own address for none.
func (l *Loader) read(ctx context.Context, answer *fetch.Answer, links Links, from *references) *Page {
	return l.readUnder(ctx, answer, links, from, policy.List{})
}

// readUnder is read for a document that the policies of its holder hold too.
func (l *Loader) readUnder(ctx context.Context, answer *fetch.Answer, links Links, from *references, held policy.List,
) *Page {
	page := &Page{
		Policy:     held,
		Address:    answer.Address,
		Status:     answer.Status,
		Space:      answer.Space,
		TLS:        answer.TLS,
		references: from,
		posted:     answer.Posted,
		answer:     sentAnswer(answer),
	}
	status := fmt.Sprintf("%d %s", answer.Status, http.StatusText(answer.Status))
	switch {
	case answer.Status == http.StatusUnauthorized || answer.Status == http.StatusProxyAuthRequired:
		page.Err = fmt.Errorf("it asks for a sign-in, which light does not do (%s)", status)
		return page
	case !answer.OK() && len(answer.Body) == 0:
		page.Err = fmt.Errorf("the server answered %s", status)
		return page
	case len(answer.Body) == 0:
		page.Empty = true
		return page
	}
	page.Kind, page.Media = content.Of(answer.Header.Get("Content-Type"), answer.Body, answer.Address)
	page.FileName = content.FileName(answer.Header.Get("Content-Disposition"), answer.Address)
	page.Title = page.FileName
	switch page.Kind {
	case content.Page:
		l.build(ctx, page, answer, links)
	case content.Picture:
		page.Body = content.Drawable(answer.Body)
		if config, _, err := image.DecodeConfig(bytes.NewReader(page.Body)); err == nil {
			page.Size = image.Pt(config.Width, config.Height)
			page.Title = fmt.Sprintf("%s (%d×%d)", page.FileName, config.Width, config.Height)
		}
	case content.Text:
		page.Source = answer.Text()
		l.plain(page, answer, links)
	case content.Download:
	}
	return page
}

// plain gives a document sent as XML that is no page (a feed, a
// sitemap, any vocabulary of its own) the tree scripts read it by,
// when it is well-formed and loaded for scripts: light shows its text
// as it was sent, and nothing a script changes in the tree.
func (l *Loader) plain(page *Page, answer *fetch.Answer, links Links) {
	if !l.Scripts || !IsXML(page.Media) {
		return
	}
	root, err := ParseXML(cut(DecodeXML(answer.Body, answer.Header.Get("Content-Type"))))
	if err != nil {
		return
	}
	b := newBuilder(l, answer.URL, links)
	b.doc = ui.NewDocument(options()...)
	b.tree.xml, b.tree.unshown = true, true
	b.tree.root, b.tree.doc = root, b.doc
	page.Tree, page.Frames, page.Base = b.tree, b.frames, answer.URL
	page.references = b.references
}

// build reads an HTML answer and builds its Document, its sheets fetched
// meanwhile, and asks for its icon, which the page does not wait for: a
// frame's document has none. What did not come in the time ctx gives is
// left out; only a page stopped meanwhile fails.
func (l *Loader) build(ctx context.Context, page *Page, answer *fetch.Answer, links Links) {
	root, err := l.parse(page, answer)
	if err != nil {
		page.Err = err
		return
	}
	timing := timingOf(ctx)
	timing.Mark(Parsed)
	b := newBuilder(l, answer.URL, links)
	b.preloads = preloadsOf(ctx)
	b.strays = page.strays
	if page.references != nil {
		b.references = page.references
	}
	b.policy = page.Policy.And(policy.Sent(answer.Header), answer.URL)
	b.xml = IsXML(page.Media)
	b.quirks = !b.xml && page.Address != inlineAddress && Quirks(root)
	if b.tree != nil {
		b.tree.xml = b.xml
	}
	b.charset = EncodingOf(answer.Body, answer.Header.Get("Content-Type"))
	if !b.xml {
		page.Encoding = EncodingOf(answer.Body, answer.Header.Get("Content-Type"))
	}
	ctx = fetch.By(l.within(netlog.As(ctx, l.by(), netlog.Other), answer.URL), answer.URL)
	ctx = localnet.From(ctx, answer.Space)
	base := firstBase(root)
	if l.Frame == nil {
		from := cmp.Or(baseOf(base, b.base), b.base)
		at := b.icons(root, from)
		asking, stop := context.WithCancel(context.WithoutCancel(ctx))
		defer func() {
			if page.Err != nil {
				stop()
			}
		}()
		page.Icon = b.iconComing(asking, stop, at)
	}
	b.load(ctx, root, base)
	if b.tree != nil {
		b.tree.base = based{known: true, element: base}
	}
	// What the builder did not take, as a link a noscript holds, is let go
	// with its answer: the page keeps its builder.
	b.preloads = nil
	timing.Mark(Gathered)
	page.Title, page.Doc = titleOf(root), b.document(ctx, root)
	if lang := language(answer.Header.Get("Content-Language")); lang != "" {
		page.Doc.SetLanguage(lang)
	}
	page.followFields()
	timing.Mark(Built)
	page.Scripts, page.Tree, page.Frames, page.Base = b.ordered(), b.tree, b.frames, b.base
	page.pictures, page.references, page.Policy = b.watch, b.references, b.policy
	if err = ctx.Err(); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		page.Err = err
	}
}

// language is the language a Content-Language header gives a page,
// what :lang() reads where no lang attribute says one: its tag when it
// names one alone, "" otherwise.
func language(header string) string {
	if strings.Contains(header, ",") {
		return ""
	}
	return strings.TrimSpace(header)
}

// parse reads an answer into its tree: by XML's rules for a document
// sent as XML, which shows nothing where it is not well-formed, else as
// HTML. Either is read up to the loader's elements and text.
func (l *Loader) parse(page *Page, answer *fetch.Answer) (*webdom.Node, error) {
	root, err := l.parseText(page, answer)
	if err != nil {
		return nil, err
	}

	if len(page.Source) > l.text() {
		page.extent.textRanOut(root, l.text())
	}

	return root, nil
}

func (l *Loader) parseText(page *Page, answer *fetch.Answer) (*webdom.Node, error) {
	if IsXML(page.Media) {
		page.Source = DecodeXML(answer.Body, answer.Header.Get("Content-Type"))
		text := upTo(page.Source, l.text())
		root, extent, err := parseXMLUpTo(text, l.elements(), len(text) < len(page.Source))
		if err != nil {
			return nil, fmt.Errorf("its XML is not well-formed, and nothing of it is shown: %w", err)
		}
		page.extent = extent

		return root, nil
	}

	page.Source = answer.Text()
	root, strays, extent, err := parseUpTo(upTo(page.Source, l.text()), l.Scripts, l.elements())
	if err != nil {
		return nil, fmt.Errorf("reading its HTML: %w", err)
	}
	page.strays, page.extent = strays, extent

	return root, nil
}

// refresh is where an answer says to go at once, in a Refresh header or,
// for HTML, a meta refresh: one that waits is left alone, and so is one
// in a noscript when the page's scripts run.
func refresh(answer *fetch.Answer, scripts bool) (string, bool) {
	value := answer.Header.Get("Refresh")
	if kind, _ := content.Of(answer.Header.Get("Content-Type"), answer.Body, answer.Address); value == "" &&
		kind == content.Page {
		value = metaRefresh(answer.Text(), scripts)
	}
	seconds, to, ok := fetch.Refresh(value, answer.URL)
	return to, ok && seconds == 0
}

// Picture gets the picture at address for a page to draw or the player
// to save.
func (l *Loader) Picture(ctx context.Context, address string) ([]byte, error) {
	return l.picture(l.askingPicture(ctx, ""), address)
}

func (l *Loader) picture(asked context.Context, address string) ([]byte, error) {
	answer, err := l.Client.Get(asked, address, identity.Accept(identity.Image))
	if err != nil {
		return nil, err
	}
	return pictureIn(answer)
}

// askingPicture is ctx for the request of a picture, which says by policy
// what page it comes from.
func (l *Loader) askingPicture(ctx context.Context, policy ui.ReferrerPolicy) context.Context {
	recorded := netlog.As(ctx, l.named(byPicture), netlog.Image)

	return fetch.Asking(recorded, identity.Request{
		Destination: identity.Image,
		Policy:      identity.ReferrerPolicy(policy),
	})
}

// PictureAs gets the picture at address for the page ctx is by, requested as a
// url()'s modifiers ask: another origin's answer is an error where cross-origin()
// asks for one it does not share (a *fetch.BlockedError), and so is one that has
// none of the hashes of integrity(), or whose content integrity() may not read.
// referrer-policy() is how much the request says of the page, which stands for the
// sheet too: ember does not tell which sheet asks.
func (l *Loader) PictureAs(ctx context.Context, address string, modifiers ui.RequestModifiers) ([]byte, error) {
	asked := l.askingPicture(ctx, modifiers.ReferrerPolicy)
	if modifiers.CrossOrigin == ui.CrossOriginNone {
		if modifiers.Integrity == "" {
			return l.picture(asked, address)
		}
		page := fetch.Policy{Origin: l.originOf(fetch.PageOf(ctx))}
		if at, err := url.Parse(address); err != nil || !page.Same(at) {
			return nil, errUnreadIntegrity
		}
	}

	answer, err := l.shared(asked, address, identity.Accept(identity.Image), fetch.ModeCORS, credentialsOf(modifiers))
	if err != nil {
		return nil, err
	}
	data, err := pictureIn(answer)
	if err != nil {
		return nil, err
	}
	if err = CheckIntegrity(modifiers.Integrity, data); err != nil {
		return nil, err
	}
	return data, nil
}

// errUnreadIntegrity is why a picture of another origin is not drawn when only its
// integrity() is asked for.
var errUnreadIntegrity = errors.New("its integrity cannot be checked: another origin's picture needs a cross-origin()")

// originOf is the origin of the page at page, "null" for a frame's that nothing shares.
func (l *Loader) originOf(page *url.URL) string {
	if l.Frame != nil && l.Frame.Opaque {
		return fetch.OriginOf(nil)
	}
	return fetch.OriginOf(page)
}

// credentialsOf are those a url()'s cross-origin() says.
func credentialsOf(modifiers ui.RequestModifiers) fetch.Credentials {
	if modifiers.CrossOrigin == ui.CrossOriginUseCredentials {
		return fetch.CredentialsInclude
	}
	return fetch.CredentialsSameOrigin
}

// shared gets what is at address as a script's fetch would, so that the page ctx is by
// may read it: another origin's answer is a *fetch.BlockedError unless it shares it.
func (l *Loader) shared(ctx context.Context, address, accept string, mode fetch.Mode, credentials fetch.Credentials,
) (*fetch.Answer, error) {
	call := fetch.Call{
		Method:      http.MethodGet,
		Address:     address,
		Header:      http.Header{"Accept": {accept}},
		Page:        fetch.PageOf(ctx),
		Mode:        mode,
		Credentials: credentials,
	}
	if l.Frame != nil {
		call.Opaque = l.Frame.Opaque
		call.Top = l.Frame.Top
	}

	result, err := l.Client.Script(ctx, call)
	if err != nil {
		return nil, err
	}
	return &result.Answer, nil
}

var errPictureSize = errors.New("the picture is over " + megabytes(maxPicture))

// pictureIn is the picture answer holds, or why it holds none.
func pictureIn(answer *fetch.Answer) ([]byte, error) {
	switch {
	case !answer.OK():
		return nil, fmt.Errorf("the server answered %d %s", answer.Status, http.StatusText(answer.Status))
	case len(answer.Body) > maxPicture:
		return nil, errPictureSize
	}
	return answer.Body, nil
}

func megabytes(n int) string { return fmt.Sprintf("%d MB", n>>20) }
