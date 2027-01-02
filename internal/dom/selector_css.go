package dom

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// escape reads what follows a backslash: up to six hexadecimal digits
// and one space after them, the character of that number, else the
// character itself.
func (r *reader) escape() string {
	digits := 0
	for digits < 6 && r.at+digits < len(r.src) && hexadecimal(r.src[r.at+digits]) {
		digits++
	}
	if digits == 0 {
		_, size := utf8.DecodeRuneInString(r.src[r.at:])
		r.at += size
		return r.src[r.at-size : r.at]
	}
	code, _ := strconv.ParseUint(r.src[r.at:r.at+digits], 16, 32)
	r.at += digits
	if r.at < len(r.src) && space(r.src[r.at]) {
		r.at++
	}
	if code == 0 || code > utf8.MaxRune || code >= 0xD800 && code <= 0xDFFF {
		return string(utf8.RuneError)
	}
	return string(rune(code))
}

func hexadecimal(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// ident reads an identifier, "" where none starts: a digit starts
// none, nor a hyphen before one.
func (r *reader) ident() string {
	c := r.peek()
	if c == '-' && r.at+1 < len(r.src) {
		c = r.src[r.at+1]
		if c == '-' {
			return r.name()
		}
	}
	if c >= '0' && c <= '9' {
		return ""
	}
	return r.name()
}

// ended closes what a selector left open at its end, as CSS does: a
// bracket, a parenthesis.
func (r *reader) ended(closing byte) bool {
	r.space()
	if r.at >= len(r.src) {
		return true
	}
	if r.peek() != closing {
		return false
	}
	r.at++
	return true
}

// spaced reads the namespace before a name, after the name or the star
// that may have been one: any reports a name of any namespace, none of
// no namespace, and a prefix is refused, since a selector a script
// gives declares none.
func (r *reader) spaced(before string, star bool) (bool, bool, error) {
	if r.peek() != '|' || r.at+1 < len(r.src) && r.src[r.at+1] == '=' {
		return false, false, nil
	}
	r.at++
	switch {
	case star:
		return true, false, nil
	case before == "":
		return false, true, nil
	}
	return false, false, errSelector
}

// unspaced reports whether n is an element of no namespace.
func unspaced(n *webdom.Node, _ matcher) bool {
	return webdom.KindOf(n) == webdom.KindElement && webdom.NamespaceOf(n) == ""
}

// attributeValues are the values of n's attribute name: of the one in
// no namespace, or of those of every namespace with that local name.
func attributeValues(n *webdom.Node, name string, every bool) []string {
	var values []string
	for a := range webdom.AttributesOf(n) {
		if a.Local() == name && (every || plain(a)) {
			values = append(values, a.Value)
		}
	}
	return values
}

// caselessAttrs are the attributes whose values a selector compares
// whatever their ASCII case on an HTML element of an HTML document,
// without the s flag: HTML's list.
//
//nolint:gochecknoglobals // a table
var caselessAttrs = setOf("accept accept-charset align alink axis bgcolor charset checked clear codetype color " +
	"compact declare defer dir direction disabled enctype face frame hreflang http-equiv lang language link media " +
	"method multiple nohref noresize noshade nowrap readonly rel rev rules scope scrolling selected shape target " +
	"text type valign valuetype vlink")

// uncommented is a selector without its comments, those in its strings
// kept; one between two letters of a name splits it.
func uncommented(src string) string {
	var b strings.Builder
	var quote byte
	for i := 0; i < len(src); i++ {
		c := src[i]
		switch {
		case quote != 0 && c == '\\' && i+1 < len(src):
			b.WriteByte(c)
			i++
			b.WriteByte(src[i])
		case quote != 0:
			if c == quote {
				quote = 0
			}
			b.WriteByte(c)
		case c == '"' || c == '\'':
			quote = c
			b.WriteByte(c)
		case c == '/' && strings.HasPrefix(src[i:], "/*"):
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return b.String()
			}
			i += end + 3
			if i+1 < len(src) && b.Len() > 0 && nameByte(b.String()[b.Len()-1]) && nameByte(src[i+1]) {
				b.WriteByte(0x01)
			}
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func nameByte(c byte) bool {
	return c == '-' || c == '_' || c >= 0x80 || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// pseudoElements are the pseudo-elements a selector may name: none is
// an element, so none matches, and the old four take one colon.
func pseudoElements() map[string]bool {
	return map[string]bool{
		"before": true, "after": true, "first-line": true, "first-letter": true, "marker": false,
		"placeholder": false, "selection": false, "backdrop": false, "file-selector-button": false,
		"spelling-error": false, "grammar-error": false, "target-text": false, "search-text": false,
		"details-content": false,
	}
}

// pseudoElement reads a pseudo-element after its two colons.
func (r *reader) pseudoElement() (func(*webdom.Node, matcher) bool, error) {
	name := strings.ToLower(r.ident())
	if !r.enters(name) {
		return nil, errSelector
	}
	never := func(*webdom.Node, matcher) bool { return false }
	if r.peek() != '(' {
		if _, known := pseudoElements()[name]; !known {
			return nil, errSelector
		}
		return never, nil
	}
	r.at++
	if name != slottedElement && name != partElement && name != "highlight" {
		return nil, errSelector
	}
	switch name {
	case slottedElement:
		r.depth++
		_, err := r.list()
		r.depth--
		if err != nil {
			return nil, err
		}
	case partElement:
		if !r.names() {
			return nil, errSelector
		}
	default:
		if r.space(); r.ident() == "" {
			return nil, errSelector
		}
	}
	if !r.ended(')') {
		return nil, errSelector
	}
	return never, nil
}

// names reads the one or more names ::part() is given, separated by
// white space.
func (r *reader) names() bool {
	count := 0
	for r.space(); r.ident() != ""; r.space() {
		count++
	}
	return count > 0
}

// hostClass is :host, the shadow host's pseudo-class.
const hostClass = "host"

// unshadowed reads the compound selector :host(), :host-context() and
// :has-slotted() are given, one alone: light has no shadow trees, so
// they match nothing.
func (r *reader) unshadowed() (func(*webdom.Node, matcher) bool, error) {
	r.compounds++
	r.space()
	_, err := r.compound()
	r.space()
	r.compounds--
	if err != nil {
		return nil, err
	}
	return func(*webdom.Node, matcher) bool { return false }, nil
}

// state reads the custom state :state() is given: light has no custom
// elements with states, so it matches nothing.
func (r *reader) state() (func(*webdom.Node, matcher) bool, error) {
	r.space()
	if r.ident() == "" {
		return nil, errSelector
	}
	r.space()
	return func(*webdom.Node, matcher) bool { return false }, nil
}

// enters reports whether the pseudo-element name may stand where the
// reader is, and has it the compound's: not inside another selector's
// pseudo-class, after no pseudo-element or one that may have it.
func (r *reader) enters(name string) bool {
	if r.depth > 0 {
		return false
	}
	before := r.element
	var may bool
	switch {
	case highlights[name]:
		may = before == "" || before == partElement
	case before == "":
		may = true
	case before == partElement:
		may = slices.Contains(partElements, name)
	case before == slottedElement:
		may = slices.Contains(treeElements, name)
	case slices.Contains(markedElements, before):
		may = name == "marker" && r.classes == 0
	}
	if may {
		r.element = name
		r.classes = 0
	}
	return may
}

// follows reports whether the pseudo-class name may follow the
// compound's pseudo-element: those of user action after most, none
// that reads the tree after a ::part(), none after a ::slotted() or a
// highlight but one :current or :not(:current) after ::search-text.
func (r *reader) follows(name string) bool {
	switch {
	case r.element == partElement:
		return !slices.Contains(treeClasses, name)
	case r.element == "search-text":
		current := name == "current" && r.peek() != '('
		notCurrent := name == "not" && strings.HasPrefix(r.src[r.at:], "(:current)")
		return r.classes == 0 && (current || notCurrent)
	case r.element == slottedElement || highlights[r.element]:
		return false
	}
	return slices.Contains(userActions, name)
}

const (
	partElement    = "part"
	slottedElement = "slotted"
)

//nolint:gochecknoglobals // tables
var (
	// highlights are the highlight pseudo-elements, ::highlight() among
	// them: one stands alone or after a ::part(), and no pseudo-class
	// follows it.
	highlights = setOf("highlight selection spelling-error grammar-error target-text search-text")
	// treeElements are the pseudo-elements that stand in the tree, and
	// markedElements those that may have a ::marker.
	treeElements   = strings.Fields("before after marker placeholder file-selector-button")
	markedElements = strings.Fields("before after")
	// partElements are the pseudo-elements a ::part() may have.
	partElements = strings.Fields("before after marker placeholder file-selector-button first-line first-letter selection")
	// treeClasses are the pseudo-classes that read the tree, which no
	// ::part() may have.
	treeClasses = strings.Fields("first-child last-child only-child nth-child nth-last-child first-of-type " +
		"last-of-type only-of-type nth-of-type nth-last-of-type empty root has host host-context has-slotted scope")
	// userActions are the pseudo-classes of user action, which most
	// pseudo-elements may have, with :is() and :where() of them.
	userActions = strings.Fields("hover active focus focus-visible focus-within is where")
)

// setOf is the set of the words of s.
func setOf(s string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(s) {
		set[word] = true
	}
	return set
}

// lang reads :lang()'s languages: an element matches one that its own
// language is, or begins with before a hyphen.
func (r *reader) lang() (func(*webdom.Node, matcher) bool, error) {
	var ranges []string
	for {
		r.space()
		one := strings.ToLower(r.value())
		if one == "" {
			return nil, errSelector
		}
		ranges = append(ranges, one)
		r.space()
		if r.peek() != ',' {
			break
		}
		r.at++
	}
	return func(n *webdom.Node, _ matcher) bool {
		spoken := strings.ToLower(language(n))
		for _, one := range ranges {
			if spoken == one || strings.HasPrefix(spoken, one+"-") {
				return true
			}
		}
		return false
	}, nil
}

// deepestHeading is the deepest level a heading can be.
const deepestHeading = 9

// heading reads :heading()'s levels, integers separated by commas: an
// element matches when it is a heading of one of them.
func (r *reader) heading() (func(*webdom.Node, matcher) bool, error) {
	end := strings.IndexByte(r.src[r.at:], ')')
	if end < 0 {
		return nil, errSelector
	}
	var levels []int
	for _, part := range strings.Split(r.src[r.at:r.at+end], ",") {
		level, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return nil, errSelector
		}
		levels = append(levels, level)
	}
	r.at += end
	return func(n *webdom.Node, _ matcher) bool {
		return headingTag(n) > 0 && slices.Contains(levels, headingLevel(n))
	}, nil
}

// headingTag is the level n's tag gives an HTML heading, h1 to h6; 0
// for another element.
func headingTag(n *webdom.Node) int {
	name := webdom.TagName(n)
	if !ofHTML(n) || len(name) != 2 || name[0] != 'h' {
		return 0
	}
	level := int(name[1] - '0')
	if level < 1 || level > 6 {
		return 0
	}
	return level
}

// headingLevel is the level of the heading n, as HTML has it: its tag's,
// plus the headingoffset of n and of each element above it up to the
// nearest one with headingreset, that one included, at most 9.
func headingLevel(n *webdom.Node) int {
	level := headingTag(n)
	for e := n; e != nil && webdom.KindOf(e) == webdom.KindElement; e = webdom.Parent(e) {
		level += headingOffset(e)
		if _, reset := attribute(e, "headingreset"); reset {
			break
		}
	}
	return min(level, deepestHeading)
}

// headingOffset is e's headingoffset attribute as a number from 0 to 9,
// 0 without one or for one that is no integer.
func headingOffset(e *webdom.Node) int {
	value, _ := attribute(e, "headingoffset")
	offset, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0
	}
	return max(0, min(offset, deepestHeading))
}

// language is the language of n: the nearest lang it or what it is in
// says, XML's before HTML's.
func language(n *webdom.Node) string {
	for at := n; at != nil; at = webdom.Parent(at) {
		spoken, said := "", false
		for a := range webdom.AttributesOf(at) {
			switch {
			case a.Local() != "lang" || !plain(a):
			case a.Prefix == xmlPrefix:
				return a.Value
			case a.Prefix == "":
				spoken, said = a.Value, true
			}
		}
		if said {
			return spoken
		}
	}
	return ""
}

// targeted reports whether n is the element the page's address names
// after its "#".
func (r *Runtime) targeted(n *webdom.Node) bool {
	address := r.here
	if address == "" {
		address = r.page.Address
	}
	_, fragment, found := strings.Cut(address, "#")
	if !found || fragment == "" {
		return false
	}
	id := web.IDOf(n)
	if id == "" || id != fragment && id != unescaped(fragment) {
		return false
	}
	var first *webdom.Node
	walk(r.tree.Root(), func(c *webdom.Node) bool {
		if webdom.KindOf(c) == webdom.KindElement && web.IDOf(c) == id {
			first = c
		}
		return first == nil
	})
	return first == n
}

func unescaped(fragment string) string {
	if plain, err := url.PathUnescape(fragment); err == nil {
		return plain
	}
	return fragment
}

// forgiving reads the list of :is() and :where(), which leaves out the
// selectors it cannot read where another list would be refused.
func (r *reader) forgiving() func(*webdom.Node, matcher) bool {
	var list selectors
	for {
		r.space()
		start := r.at
		c, err := r.complex()
		r.space()
		if next := r.peek(); err != nil || next != ',' && next != ')' && next != 0 {
			r.at = start
			r.skipped()
		} else {
			list = append(list, c)
		}
		if r.peek() != ',' {
			break
		}
		r.at++
	}
	return func(n *webdom.Node, m matcher) bool { return list.matches(n, m) }
}

// skipped passes what is left of one selector of a list: up to the
// comma or the parenthesis that ends it, over what brackets, other
// parentheses and strings hold.
func (r *reader) skipped() {
	depth, quote := 0, byte(0)
	for ; r.at < len(r.src); r.at++ {
		switch c := r.src[r.at]; {
		case quote != 0:
			switch c {
			case '\\':
				r.at++
			case quote:
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '\\':
			r.at++
		case c == '(' || c == '[':
			depth++
		case (c == ')' || c == ',') && depth == 0:
			return
		case c == ')' || c == ']':
			depth--
		}
	}
}
