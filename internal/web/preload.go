package web

import (
	"context"
	"io"
	"net/url"
	"strings"
	"sync"

	"golang.org/x/net/html"

	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/netlog"
)

// preloads are the sheets and the scripts a page's HTML links to, asked
// for as the HTML comes, before it is read whole and built, as a
// browser's preload scanner does: the builder takes each by its address
// instead of asking for it again.
type preloads struct {
	mu      sync.Mutex
	sheets  map[string]*preload
	scripts map[string]*preload
}

// preload is one sheet or script asked for: done once it came, with the
// answer of a sheet or what Loader.Script gives of a script.
type preload struct {
	done   chan struct{}
	answer *fetch.Answer
	err    error
	gotScript
}

type preloadsKey struct{}

// withPreloads is ctx holding p, for the page it loads.
func withPreloads(ctx context.Context, p *preloads) context.Context {
	return context.WithValue(ctx, preloadsKey{}, p)
}

// preloadsOf are the preloads ctx holds, nil when none.
func preloadsOf(ctx context.Context) *preloads {
	p, _ := ctx.Value(preloadsKey{}).(*preloads)
	return p
}

// sheet is the sheet at address asked for ahead, once it came; nil when
// it was not.
func (p *preloads) sheet(address string) *preload {
	return p.came(p.take(func(p *preloads) map[string]*preload { return p.sheets }, address))
}

// script is the script at address asked for ahead, once it came; nil
// when it was not.
func (p *preloads) script(address string) *preload { return p.came(p.askedScript(address)) }

// askedScript is the script at address asked for ahead, whether or not it
// came; nil when it was not.
func (p *preloads) askedScript(address string) *preload {
	return p.take(func(p *preloads) map[string]*preload { return p.scripts }, address)
}

// came is got once it came.
func (p *preloads) came(got *preload) *preload {
	if got != nil {
		<-got.done
	}
	return got
}

// take is the preload of address in the map of picks, which it hands
// over once.
func (p *preloads) take(of func(*preloads) map[string]*preload, address string) *preload {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	got := of(p)[address]
	delete(of(p), address)
	return got
}

// scanner reads the HTML of a page as it comes and asks for what it
// links to ahead: ctx is the one its builder asks with.
type scanner struct {
	l        *Loader
	b        *builder
	ctx      context.Context
	p        *preloads
	sheets   int
	scripts  int
	pipe     *io.PipeWriter
	finished chan struct{}
	// from is where the references met are read from, and based whether
	// the page's base element was met.
	from  *url.URL
	based bool
	// templates is how many templates the scan is in: a base element in
	// one is not of the page.
	templates int
}

// scan asks for what the HTML written to the scanner links to, until it
// is closed: a link to a stylesheet, and the src of a classic script
// when scripts run, each address once and no more than the builder
// would ask for.
func (l *Loader) scan(ctx context.Context, b *builder) *scanner {
	read, write := io.Pipe()
	s := &scanner{l: l, b: b, ctx: ctx, p: &preloads{sheets: map[string]*preload{}, scripts: map[string]*preload{}},
		pipe: write, finished: make(chan struct{}), from: b.base}
	go func() {
		defer close(s.finished)
		defer read.Close()
		z := html.NewTokenizer(read)
		for {
			kind := z.Next()
			if kind == html.ErrorToken {
				return
			}
			switch kind {
			case html.StartTagToken, html.SelfClosingTagToken:
				if n := scanned(z); n != nil {
					s.met(n)
				}
			case html.EndTagToken:
				if name, _ := z.TagName(); string(name) == webdom.Template {
					s.templates = max(s.templates-1, 0)
				}
			case html.ErrorToken, html.TextToken, html.CommentToken, html.DoctypeToken:
			}
		}
	}()
	return s
}

func (s *scanner) Write(p []byte) (int, error) { return s.pipe.Write(p) }

// close ends the scan once the HTML was read whole.
func (s *scanner) close() {
	_ = s.pipe.Close()
	<-s.finished
}

// scanned is the element whose start tag z is at, nil for one the scan makes
// nothing of: most are, and their attributes are not read.
func scanned(z *html.Tokenizer) *webdom.Node {
	name, more := z.TagName()
	tag := string(name)
	leads := tag == webdom.Base || tag == webdom.Link || tag == webdom.Script || tag == webdom.Meta
	if !leads && tag != webdom.Template {
		return nil
	}

	n := webdom.NewElementNS(webdom.NamespaceHTML, tag)
	for more {
		var key, value []byte
		key, value, more = z.TagAttr()
		if _, written := webdom.Attr(n, string(key)); !written {
			// the first of an attribute written twice is the one that counts
			webdom.SetAttr(n, string(key), string(value))
		}
	}

	return n
}

// met asks for what the element n links to.
func (s *scanner) met(n *webdom.Node) {
	switch {
	case webdom.IsHTML(n, webdom.Template):
		s.templates++
	case isBaseWithHref(n) && !s.based && s.templates == 0:
		s.based = true
		if base := baseOf(n, s.from); base != nil {
			s.from = base
		}
	case holdsPolicy(n) && s.templates == 0:
		s.b.policy = s.b.policy.And(attr(n, "content"), s.b.base)
	case linked(n) && s.sheets < maxSheets:
		if address := s.b.resolveFrom(s.from, attr(n, "href")); address != "" {
			s.sheets++
			s.ask(s.p.sheets, aheadOf(address, n), func(got *preload) {
				ctx := netlog.As(s.ctx, s.l.by(), netlog.Stylesheet)
				got.answer, got.err = s.b.fetchSheet(ctx, address, AskingOf(n))
			})
		}
	case isAlsoSVG(n, webdom.Script) && s.l.Scripts && preloadable(n) && s.scripts < maxScripts:
		held, by := s.b.policy, LetBy(n)
		by.Parsed = true
		address := s.b.resolveFrom(s.from, attr(n, "src"))
		if address != "" && refusedBy(held, by, address) == nil {
			s.scripts++
			from := s.ctx
			if isLate(n) {
				from = outliving(s.ctx)
			}
			s.ask(s.p.scripts, aheadOf(address, n), func(got *preload) {
				ctx := netlog.As(from, s.l.by(), netlog.Script)
				got.gotScript = s.l.letScript(ctx, held, by, address, AskingOf(n))
			})
		}
	}
}

// aheadOf is what a preload of what n names at address is kept under: two that name the same address
// and ask for it in two ways get an answer each.
func aheadOf(address string, n *webdom.Node) string {
	by := AskingOf(n)
	return strings.Join([]string{address, by.Integrity, string(by.Mode), string(by.Credentials), LetBy(n).Nonce}, "\x00")
}

// ask has fetch run for address, kept in into, unless it was asked for.
func (s *scanner) ask(into map[string]*preload, address string, fetch func(*preload)) {
	s.p.mu.Lock()
	defer s.p.mu.Unlock()
	if into[address] != nil {
		return
	}
	got := &preload{done: make(chan struct{})}
	into[address] = got
	go func() {
		defer close(got.done)
		fetch(got)
	}()
}

// preloadable reports whether the script element n is one whose source
// the builder asks for: a classic script with a src, not a fallback for
// browsers without modules.
func preloadable(n *webdom.Node) bool {
	_, fallback := lookup(n, "nomodule")
	_, external := lookup(n, "src")
	return external && !fallback && ScriptKind(n) == ClassicScript && strings.TrimSpace(attr(n, "src")) != ""
}
