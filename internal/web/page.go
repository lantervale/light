// Package web turns an address of the web into what light shows for it:
// the answer fetched, read by its kind, and for HTML built as a ui
// Document of its own, once adapted (adaptations.go).
package web

import (
	"context"
	"crypto/tls"
	"html"
	"image"
	"net/http"
	"net/url"
	"sync"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/policy"
	"github.com/lantervale/light/pkg/content"
	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/localnet"
)

// Page is what an address gave, or why it gave nothing.
type Page struct {
	// Address is where the answer came from, after its redirects.
	Address string
	Title   string
	// Status is the answer's HTTP status.
	Status int
	// Space is how far from the Internet the address that answered is:
	// what the page's own requests may reach. A page of light's is of
	// this machine.
	Space localnet.Space
	// TLS is the connection a page over https came over, with the chains
	// its certificate was verified by; nil over http, and for a page
	// that could not be loaded, whose Err says why.
	TLS  *tls.ConnectionState
	Kind content.Kind
	// Media is the media type the answer is taken for.
	Media string
	// Encoding is the name of the encoding an HTML page came in, as the
	// DOM spells it, "" where none was read.
	Encoding string
	// Doc is an HTML page built, nil for the other kinds.
	Doc *ui.Document
	// Source is the text the server sent, decoded: of an HTML page and of
	// text.
	Source string
	// Body is a picture as ui draws it.
	Body []byte
	// Size is a picture's own size, zero for one that scales (SVG).
	Size image.Point
	// FileName is the name the answer is saved under.
	FileName string
	// Scripts are the page's scripts in the order they run, and Tree what
	// they need of the page's builder: both nil unless the page was
	// loaded for scripts to run.
	Scripts []Script
	Tree    *Tree
	// Base is the address the page is at, and is of the site of: that of
	// its holder for a srcdoc. What it links to is read from References.
	Base *url.URL
	// Policy is what its Content-Security-Policy lets of its scripts run, with that of its holder where
	// it has no address of its own.
	Policy policy.List
	// Frames are the iframes the page's Document was built with, and
	// those its scripts make later: nil for a page that is no Document.
	Frames *Frames
	// Icon gives the site's icon once, when it comes, as a picture ui draws,
	// and nil for a site without one. It is nil itself for a page that asks
	// for none.
	Icon <-chan []byte
	// Timing is when each step of the load ended, nil for a load that
	// was given none.
	Timing *Timing
	// Empty is an answer with nothing to show (204, 205, no body).
	Empty bool
	// Err is why there is no page; the other fields but Address are then
	// unset.
	Err error
	// pictures is what became of those ui asked for.
	pictures *pictureWatch
	// references is where the page's references are read from.
	references *references
	// strays is whether its parser gave fields a form they are not in.
	strays bool
	// posted is whether it answered a form sent with a POST, and filled whether the reader
	// changed one of its fields (OneOfItsKind).
	posted, filled bool
	// answer is what a form sent with a POST was answered, nil for another page and where its
	// site would have it stored nowhere.
	answer *fetch.Answer
	// letGo stops what is still asked for the page once its load ended (LetGo).
	letGo context.CancelFunc
	// extent is how much of it was read, nil for a page that is no
	// Document.
	extent *extent
}

// Cut reports whether the page has more elements, or more text, than it is read up to:
// its end is then not shown. It is false once the reader was told
// (ToldOfCut), and is asked on the frame.
func (p *Page) Cut() bool { return p.extent != nil && !p.extent.told && p.extent.lacks(p.Tree) }

// ReadUpTo is how many elements of the page were read at most, where Cut says that more
// were left out, 0 where its text was too long before.
func (p *Page) ReadUpTo() int { return p.extent.most }

// TextUpTo is how many bytes of the page's text were read, where that is why Cut says that its
// end was left out, else 0.
func (p *Page) TextUpTo() int { return p.extent.text }

// ToldOfCut has Cut answer false from now on: the reader closed what said so.
func (p *Page) ToldOfCut() { p.extent.told = true }

// PicturesLoading reports whether a picture the page's Document asked
// for is on its way, or came and has yet to show, as a browser holds
// the window's load for its images. It is asked on the frame.
func (p *Page) PicturesLoading() bool {
	return p.pictures != nil && p.Doc != nil && p.pictures.loading(p.Doc)
}

// Links is what a page's links and forms do: open an address, name it
// while the pointer is over one, save it, under a name when the link
// gives one, send a form with a POST, and tell why a form was not sent.
type Links struct {
	Open, Over func(address string)
	Save       func(address, name string)
	Post       func(sent Submission)
	Unsent     func(why error)
	// Aimed, when set, is asked to open an address a link or a form
	// with a target leads to, and reports whether it did: Open is left
	// what it did not.
	Aimed func(address, target string) bool
}

// Frames are the iframe elements of a page as they are built, for
// whoever shows a document in each: built off the frame as the page
// loads, then on it as its scripts make more.
type Frames struct {
	mu    sync.Mutex
	fresh []*ui.Node
}

func (f *Frames) add(n *ui.Node) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fresh = append(f.fresh, n)
}

// Take is the iframe elements built since it was last asked.
func (f *Frames) Take() []*ui.Node {
	if f == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	fresh := f.fresh
	f.fresh = nil
	return fresh
}

// Frame is what a Loader is told of the frame it loads documents for.
type Frame struct {
	// Top is the address of the tab's page, which the frame's requests
	// are a third party's or not by, and Chain those of the documents
	// the frame is in, the tab's page aside, nil for one with no origin:
	// a frame that is, or is in, a document of another site than Top's
	// keeps its cookies under Top's site (cookies.Framed).
	Top   *url.URL
	Chain []*url.URL
	// Admit is why a document answered with those headers at that
	// address is not shown in the frame, asked before anything of it is
	// read; nil when it is.
	Admit func(header http.Header, at *url.URL) error
	// Opaque is a frame whose documents have an origin nothing shares:
	// its requests carry and keep no cookie, and its forms say they
	// come from "null". NoForms is one whose forms are not sent.
	Opaque, NoForms bool
	// NoDownloads is a frame whose sandbox lets it save nothing.
	NoDownloads bool
}

// Notice is a small document of light's own that says text, for a
// frame that shows nothing of the web.
func Notice(text string) *ui.Document {
	return said(`<body style="margin:0;padding:8px;background:#f1f3f4;color:#5f6368;font:12px/16px sans-serif">` +
		html.EscapeString(text))
}

// Text is a text of the web as a frame shows it, as it was sent.
func Text(source string) *ui.Document {
	return said(quotation(source))
}

func quotation(source string) string {
	if source == "" {
		return "<body>"
	}

	return `<body><pre style="margin:0;white-space:pre-wrap">` + html.EscapeString(source) + `</pre>`
}

func said(markup string) *ui.Document {
	return (&Loader{}).Local("about:blank", markup, Links{}).Doc
}
