// Package policy is what a page's Content-Security-Policy lets of its scripts run.
package policy

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
)

const headerName = "Content-Security-Policy"

// The directives that hold scripts: scripts is behind elements and attributes, and everything behind all three.
const (
	elements   = "script-src-elem"
	attributes = "script-src-attr"
	scripts    = "script-src"
	everything = "default-src"
)

// List is the policies of a page. A script runs where every one of them lets it, and the zero List holds
// none back.
type List struct{ policies []policy }

// policy is one policy: the directives it has for scripts, by their names, and the address of the page it
// came with, which 'self' names.
type policy struct {
	directives map[string]directive
	self       *url.URL
}

// directive is a directive as the page wrote it, for the Console, and its sources.
type directive struct {
	written string
	sources sources
}

// Script is what a script says of itself to be let in.
type Script struct {
	// Nonce is its element's, "" for none, and Integrity the hashes its content is held to.
	Nonce, Integrity string
	// Parsed is a script the page's HTML has, and not one that a script added.
	Parsed bool
}

// Of is the policies that a page at self was sent with.
func Of(header http.Header, self *url.URL) List {
	return List{}.And(Sent(header), self)
}

// Sent is what header has of policies, between commas.
func Sent(header http.Header) string { return strings.Join(header.Values(headerName), ",") }

// IsMeta reports whether a meta element of that http-equiv holds a policy.
func IsMeta(httpEquiv string) bool { return strings.EqualFold(httpEquiv, headerName) }

// And is l and the policies of content, which a page at self has between commas.
func (l List) And(content string, self *url.URL) List {
	if self == nil {
		self = &url.URL{}
	}

	all := slices.Clone(l.policies)
	for text := range strings.SplitSeq(content, ",") {
		directives := read(text)
		if len(directives) > 0 {
			all = append(all, policy{directives: directives, self: self})
		}
	}

	return List{policies: all}
}

// read is the directives for scripts of one policy. The first of a name counts.
func read(text string) map[string]directive {
	found := map[string]directive{}
	for part := range strings.SplitSeq(text, ";") {
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}

		name := strings.ToLower(fields[0])
		holdsScripts := name == elements || name == attributes || name == scripts || name == everything
		if _, known := found[name]; known || !holdsScripts {
			continue
		}

		found[name] = directive{
			written: strings.Join(append([]string{name}, fields[1:]...), " "),
			sources: sourcesOf(fields[1:]),
		}
	}

	return found
}

// decides is the directive of p for what wanted holds, by its name, and whether p has one.
func (p policy) decides(wanted string) (string, directive, bool) {
	for _, name := range []string{wanted, scripts, everything} {
		if d, has := p.directives[name]; has {
			return name, d, true
		}
	}

	return "", directive{}, false
}

// Address is why the script s at the address at is not run, or asked for; nil when it is. redirected is for
// an address that the one asked for led to: a policy's path says nothing of it.
func (l List) Address(at *url.URL, s Script, redirected bool) error {
	for _, p := range l.policies {
		name, d, has := p.decides(elements)
		if has && !d.sources.letAddress(at, p.self, s, redirected) {
			return refusedAddress(at, name, d)
		}
	}

	return nil
}

// Text is why the script s, whose text the page itself has, is not run; nil when it is.
func (l List) Text(text string, s Script) error {
	for _, p := range l.policies {
		name, d, has := p.decides(elements)
		if has && !d.sources.letText(text, s) {
			return refusedText(text, name, d)
		}
	}

	return nil
}

// Handler is why the code of an on… attribute is not run; nil when it is.
func (l List) Handler(code string) error {
	return l.unnamed("Executing inline event handler", attributes, code)
}

// Link is why the code of a javascript: address is not run; nil when it is.
func (l List) Link(address string) error {
	return l.unnamed("Running the JavaScript URL", elements, address)
}

// unnamed is why code that no nonce can name is not run.
func (l List) unnamed(doing, wanted, code string) error {
	for _, p := range l.policies {
		_, d, has := p.decides(wanted)
		if has && !d.sources.letUnnamed(code) {
			return refusedUnnamed(doing, d)
		}
	}

	return nil
}

// Evaluated is why a script may not turn text into code, by eval and its like; nil where it may.
func (l List) Evaluated() error {
	for _, p := range l.policies {
		_, d, has := p.decides(scripts)
		if has && !d.sources.evaluated {
			return refusedEvaluated(d)
		}
	}

	return nil
}

// Compiled is why a script may not compile WebAssembly; nil where it may.
func (l List) Compiled() error {
	for _, p := range l.policies {
		_, d, has := p.decides(scripts)
		if has && !d.sources.evaluated && !d.sources.compiled {
			return refusedCompiled(d)
		}
	}

	return nil
}
