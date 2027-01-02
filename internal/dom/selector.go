package dom

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// errSelector is a selector that is none.
var errSelector = errors.New("is not a valid selector")

// matcher is what matching asks of the page beside its tree.
type matcher struct {
	checked, focused func(*webdom.Node) bool
	// chosen reports whether an option is, in its select.
	chosen func(*webdom.Node) bool
	// value is what a control holds now.
	value func(*webdom.Node) string
	// said is what the page's rules said of its controls' values.
	said validity
	// target reports whether an element is the one the page's address
	// names.
	target func(*webdom.Node) bool
	// document reports whether a node is a document, not a fragment.
	document func(*webdom.Node) bool
	// xml reports whether a node is of a document read by XML's rules.
	xml func(*webdom.Node) bool
	// scope is the element :scope stands for.
	scope *webdom.Node
	// anchor is the element the :has() being matched tests.
	anchor *webdom.Node
	// shown reports whether the page as shown puts an element in a
	// pseudo-class only the pointer, the keys and the pickers set
	// (shownStates).
	shown func(n *webdom.Node, pseudo string) bool
}

// selectors is a selector list: an element matches when one of them
// does.
type selectors []complexSelector

// complexSelector is compounds joined by combinators, read left to
// right: combinators[i] joins compounds[i] and compounds[i+1].
type complexSelector struct {
	compounds   []compound
	combinators []byte
}

// compound is the tests one element passes: its tag, "" for any, and
// the rest.
type compound struct {
	tag   string
	tests []func(n *webdom.Node, m matcher) bool
	// element is the pseudo-element the compound ends with, "" for none.
	element string
}

func (s selectors) matches(n *webdom.Node, m matcher) bool {
	for _, c := range s {
		if c.matches(n, m, len(c.compounds)-1) {
			return true
		}
	}
	return false
}

// matches reports whether n passes the compound at and what is left of
// it does, through the combinator between.
func (c complexSelector) matches(n *webdom.Node, m matcher, at int) bool {
	if n == nil || webdom.KindOf(n) != webdom.KindElement || !c.compounds[at].matches(n, m) {
		return false
	}
	if at == 0 {
		return true
	}
	switch c.combinators[at-1] {
	case '>':
		return c.matches(webdom.Parent(n), m, at-1)
	case '+':
		return c.matches(previous(n), m, at-1)
	case '~':
		for p := previous(n); p != nil; p = previous(p) {
			if c.matches(p, m, at-1) {
				return true
			}
		}
		return false
	}
	for p := webdom.Parent(n); p != nil; p = webdom.Parent(p) {
		if c.matches(p, m, at-1) {
			return true
		}
	}
	return false
}

func (c compound) matches(n *webdom.Node, m matcher) bool {
	if c.tag != "" && webdom.TagName(n) != c.tag && (ofHTML(n) || !strings.EqualFold(webdom.TagName(n), c.tag)) {
		return false
	}
	for _, test := range c.tests {
		if !test(n, m) {
			return false
		}
	}
	return true
}

// subsequent is the element after n among its parent's.
func subsequent(n *webdom.Node) *webdom.Node {
	for c := webdom.NextSibling(n); c != nil; c = webdom.NextSibling(c) {
		if webdom.KindOf(c) == webdom.KindElement {
			return c
		}
	}
	return nil
}

// previous is the element before n among its parent's.
func previous(n *webdom.Node) *webdom.Node {
	for c := webdom.PreviousSibling(n); c != nil; c = webdom.PreviousSibling(c) {
		if webdom.KindOf(c) == webdom.KindElement {
			return c
		}
	}
	return nil
}

// xmlPrefix is the prefix of XML's own attributes: xml:lang.
const xmlPrefix = "xml"

// plain reports whether an attribute is one the parser of HTML writes: of no
// namespace, or of one of its three with the usual prefix. Those of another
// namespace, which XML or a script gave, nothing of HTML reads.
func plain(a webdom.Attribute) bool {
	switch a.Prefix {
	case "":
		return a.Namespace == ""
	case xmlPrefix:
		return a.Namespace == "http://www.w3.org/XML/1998/namespace"
	case "xmlns":
		return a.Namespace == "http://www.w3.org/2000/xmlns/"
	case "xlink":
		return a.Namespace == "http://www.w3.org/1999/xlink"
	}

	return false
}

// attribute is n's attribute name, its prefix left out, and whether it has one.
func attribute(n *webdom.Node, name string) (string, bool) {
	for a := range webdom.AttributesOf(n) {
		if a.Local() == name && plain(a) {
			return a.Value, true
		}
	}
	return "", false
}

// classed reports whether class is one of n's.
func classed(n *webdom.Node, class string) bool {
	all, _ := attribute(n, "class")
	for at := strings.Index(all, class); at >= 0; {
		end := at + len(class)
		if (at == 0 || space(all[at-1])) && (end == len(all) || space(all[end])) {
			return true
		}
		next := strings.Index(all[end:], class)
		if next < 0 {
			return false
		}
		at = end + next
	}
	return false
}

func space(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

// reader reads a selector.
type reader struct {
	src string
	at  int
	// depth counts the selector lists being read inside another's
	// pseudo-classes, where no pseudo-element may stand.
	depth int
	// element is the pseudo-element of the compound being read, "" for
	// none yet, and classes counts the pseudo-classes read after it.
	element string
	classes int
	// compounds counts the pseudo-classes being read that take compound
	// selectors only, with no combinator.
	compounds int
}

// parseSelectors reads a selector list such as "nav > .item, #main".
func parseSelectors(src string) (selectors, error) {
	text := uncommented(src)
	text = strings.Trim(text, " \t\n\f\r")
	text = strings.ReplaceAll(text, "\x00", string(utf8.RuneError))
	r := &reader{src: text}
	list, err := r.list()
	if err == nil && r.at < len(r.src) {
		err = errSelector
	}
	if err != nil {
		return nil, fmt.Errorf("%q %w", src, errSelector)
	}
	return list, nil
}

func (r *reader) peek() byte {
	if r.at < len(r.src) {
		return r.src[r.at]
	}
	return 0
}

func (r *reader) space() bool {
	start := r.at
	for r.at < len(r.src) && space(r.src[r.at]) {
		r.at++
	}
	return r.at > start
}

// list reads selectors up to the end or a closing parenthesis.
func (r *reader) list() (selectors, error) {
	var list selectors
	for {
		r.space()
		c, err := r.complex()
		if err != nil {
			return nil, err
		}
		list = append(list, c)
		r.space()
		if r.peek() != ',' {
			return list, nil
		}
		r.at++
	}
}

func (r *reader) complex() (complexSelector, error) {
	var c complexSelector
	for {
		one, err := r.compound()
		if err != nil {
			return c, err
		}
		c.compounds = append(c.compounds, one)
		spaced := r.space()
		next := r.peek()
		combined := next == '>' || next == '+' || next == '~' || spaced && next != 0 && next != ',' && next != ')'
		if combined && (one.element != "" || r.compounds > 0) {
			return c, errSelector
		}
		switch {
		case next == '>' || next == '+' || next == '~':
			r.at++
			r.space()
			c.combinators = append(c.combinators, next)
		case spaced && next != 0 && next != ',' && next != ')':
			c.combinators = append(c.combinators, ' ')
		default:
			return c, nil
		}
	}
}

// compound reads a compound selector, noting the pseudo-element it ends
// with apart from that of the compound it stands in.
func (r *reader) compound() (compound, error) {
	outer := r.element
	outerClasses := r.classes
	r.element = ""
	r.classes = 0
	c, err := r.compoundTests()
	c.element = r.element
	r.element = outer
	r.classes = outerClasses
	return c, err
}

func (r *reader) compoundTests() (compound, error) {
	var c compound
	start := r.at
	star := r.peek() == '*'
	if star {
		r.at++
	} else {
		c.tag = strings.ToLower(r.ident())
	}
	every, none, err := r.spaced(c.tag, star)
	if err != nil {
		return c, err
	}
	if every || none {
		if c.tag = ""; r.peek() == '*' {
			r.at++
		} else if c.tag = strings.ToLower(r.ident()); c.tag == "" {
			return c, errSelector
		}
	}
	if none {
		c.tests = append(c.tests, unspaced)
	}
	for {
		test, bad := r.simple()
		if bad != nil {
			return c, bad
		}
		if test == nil {
			break
		}
		c.tests = append(c.tests, test)
	}
	if r.at == start {
		return c, errSelector
	}
	return c, nil
}

// name reads an identifier, its escapes undone.
func (r *reader) name() string {
	var b strings.Builder
	for r.at < len(r.src) {
		c := r.src[r.at]
		switch {
		case c == '\\' && r.at+1 == len(r.src):
			r.at++
			b.WriteRune(utf8.RuneError)
		case c == '\\' && r.src[r.at+1] != '\n':
			r.at++
			b.WriteString(r.escape())
		case c == '-' || c == '_' || c >= 0x80 || unicode.IsLetter(rune(c)) || unicode.IsDigit(rune(c)):
			b.WriteByte(c)
			r.at++
		default:
			return b.String()
		}
	}
	return b.String()
}

// simple reads one test of a compound, nil at its end.
func (r *reader) simple() (func(*webdom.Node, matcher) bool, error) {
	if next := r.peek(); r.element != "" && (next == '#' || next == '.' || next == '[') {
		return nil, errSelector
	}
	switch r.peek() {
	case '#':
		r.at++
		id := r.ident()
		if id == "" {
			return nil, errSelector
		}
		return func(n *webdom.Node, _ matcher) bool { return web.IDOf(n) == id }, nil
	case '.':
		r.at++
		class := r.ident()
		if class == "" {
			return nil, errSelector
		}
		return func(n *webdom.Node, _ matcher) bool { return classed(n, class) }, nil
	case '[':
		r.at++
		return r.attribute()
	case ':':
		r.at++
		if r.peek() == ':' {
			r.at++
			return r.pseudoElement()
		}
		return r.pseudo()
	}
	return nil, nil //nolint:nilnil // no test left to read is no error
}

// attribute reads what follows "[" up to its "]".
func (r *reader) attribute() (func(*webdom.Node, matcher) bool, error) {
	r.space()
	star := r.peek() == '*'
	if star {
		r.at++
	}
	name := strings.ToLower(r.ident())
	every, _, err := r.spaced(name, star)
	if err != nil || star && !every {
		return nil, errSelector
	}
	if every || name == "" {
		name = strings.ToLower(r.ident())
	}
	r.space()
	op := ""
	for strings.IndexByte("~|^$*=", r.peek()) >= 0 && r.peek() != 0 {
		op += string(r.peek())
		r.at++
	}
	value, flag := "", ""
	if op != "" {
		r.space()
		quoted := r.peek() == '"' || r.peek() == '\''
		if value = r.value(); value == "" && !quoted {
			return nil, errSelector
		}
		r.space()
		flag = strings.ToLower(r.ident())
		r.space()
	}
	compare, known := comparisons()[op]
	if name == "" || !known || flag != "" && flag != "i" && flag != "s" || !r.ended(']') {
		return nil, errSelector
	}
	folded := lowerASCII(value)
	caseless := flag == "" && caselessAttrs[name]
	return func(n *webdom.Node, m matcher) bool {
		fold := flag == "i" || caseless && ofHTML(n) && (m.xml == nil || !m.xml(n))
		for _, got := range attributeValues(n, name, every) {
			if fold && compare(lowerASCII(got), folded) || !fold && compare(got, value) {
				return true
			}
		}
		return false
	}, nil
}

// comparisons are the attribute operators.
func comparisons() map[string]func(got, want string) bool {
	return map[string]func(got, want string) bool{
		"":   func(string, string) bool { return true },
		"=":  func(got, want string) bool { return got == want },
		"^=": func(got, want string) bool { return want != "" && strings.HasPrefix(got, want) },
		"$=": func(got, want string) bool { return want != "" && strings.HasSuffix(got, want) },
		"*=": func(got, want string) bool { return want != "" && strings.Contains(got, want) },
		"~=": func(got, want string) bool {
			for _, word := range strings.Fields(got) {
				if word == want {
					return true
				}
			}
			return false
		},
		"|=": func(got, want string) bool { return got == want || strings.HasPrefix(got, want+"-") },
	}
}

// value reads an attribute's value: quoted, or a name.
func (r *reader) value() string {
	quote := r.peek()
	if quote != '"' && quote != '\'' {
		return r.ident()
	}
	r.at++
	var b strings.Builder
	for r.at < len(r.src) && r.src[r.at] != quote {
		if r.src[r.at] != '\\' || r.at+1 == len(r.src) {
			b.WriteByte(r.src[r.at])
			r.at++
			continue
		}
		if r.at++; r.src[r.at] == '\n' {
			r.at++
			continue
		}
		b.WriteString(r.escape())
	}
	r.at++
	return b.String()
}

// pseudo reads a pseudo-class after its colon.
func (r *reader) pseudo() (func(*webdom.Node, matcher) bool, error) {
	name := strings.ToLower(r.ident())
	legacy := r.peek() != '(' && pseudoElements()[name]
	if legacy {
		if !r.enters(name) {
			return nil, errSelector
		}
		return func(*webdom.Node, matcher) bool { return false }, nil
	}
	if r.element != "" && !r.follows(name) {
		return nil, errSelector
	}
	if r.element != "" {
		r.classes++
	}
	if r.peek() != '(' {
		if test, known := states()[name]; known {
			return test, nil
		}
		return nil, errSelector
	}
	r.at++
	r.depth++
	defer func() { r.depth-- }()
	var test func(*webdom.Node, matcher) bool
	var err error
	switch name {
	case "is", "where", "matches":
		test = r.forgiving()
	case "not":
		test, err = r.nested(true)
	case "has":
		test, err = r.has()
	case "nth-child", "nth-last-child", "nth-of-type", "nth-last-of-type":
		test, err = r.nth(strings.Contains(name, "last"), strings.Contains(name, "type"))
	case "lang":
		test, err = r.lang()
	case "dir":
		test, err = r.dir()
	case "heading":
		test, err = r.heading()
	case hostClass, "host-context", "has-slotted":
		test, err = r.unshadowed()
	case "state":
		test, err = r.state()
	case "active-view-transition-type":
		test, err = r.transitionTypes()
	default:
		err = errSelector
	}
	if err != nil || !r.ended(')') {
		return nil, errSelector
	}
	return test, nil
}

func (r *reader) nested(negated bool) (func(*webdom.Node, matcher) bool, error) {
	list, err := r.list()
	if err != nil {
		return nil, err
	}
	return func(n *webdom.Node, m matcher) bool { return list.matches(n, m) != negated }, nil
}

// has reads :has()'s relative selectors, each led by its combinator,
// a descendant when none: each is a complex selector whose first
// compound is the element :has() tests.
func (r *reader) has() (func(*webdom.Node, matcher) bool, error) {
	var relative selectors
	reachesSiblings := false
	for {
		r.space()
		combinator := byte(' ')
		lead := r.peek()
		if lead == '>' || lead == '+' || lead == '~' {
			combinator = lead
			r.at++
			r.space()
		}
		c, err := r.complex()
		if err != nil {
			return nil, err
		}
		c.compounds = slices.Insert(c.compounds, 0, anchored)
		c.combinators = slices.Insert(c.combinators, 0, combinator)
		relative = append(relative, c)
		if combinator == '+' || combinator == '~' {
			reachesSiblings = true
		}
		r.space()
		if r.peek() != ',' {
			break
		}
		r.at++
	}
	return func(n *webdom.Node, m matcher) bool {
		m.anchor = n
		found := func(d *webdom.Node) bool { return relative.matches(d, m) }
		if !walk(n, func(d *webdom.Node) bool { return !found(d) }) {
			return true
		}
		if !reachesSiblings {
			return false
		}
		for s := subsequent(n); s != nil; s = subsequent(s) {
			if found(s) || !walk(s, func(d *webdom.Node) bool { return !found(d) }) {
				return true
			}
		}
		return false
	}, nil
}

// anchored is the compound a relative selector starts from: the
// element :has() tests.
//
//nolint:gochecknoglobals // a compound no selector writes
var anchored = compound{tests: []func(*webdom.Node, matcher) bool{
	func(n *webdom.Node, m matcher) bool { return n == m.anchor },
}}

// nth reads an+b, odd or even, and counts among the siblings, from the last
// when last: those of the element's tag only when typed, else those that
// the selectors after "of" match, where it has some.
func (r *reader) nth(last, typed bool) (func(*webdom.Node, matcher) bool, error) {
	end := strings.IndexByte(r.src[r.at:], ')')
	if end < 0 {
		end = len(r.src) - r.at
	}
	of := ofIn(r.src[r.at : r.at+end])
	if of >= 0 {
		end = of
	}
	a, b, ok := step(strings.ToLower(strings.Join(strings.Fields(r.src[r.at:r.at+end]), "")))
	if !ok || of >= 0 && typed {
		return nil, errSelector
	}
	r.at += end

	var among selectors
	if of >= 0 {
		r.at += len(" of")
		var err error
		if among, err = r.list(); err != nil {
			return nil, err
		}
	}

	return func(n *webdom.Node, m matcher) bool {
		counted := func(c *webdom.Node) bool {
			return (!typed || webdom.TagName(c) == webdom.TagName(n)) && (among == nil || among.matches(c, m))
		}
		if !counted(n) {
			return false
		}
		at := position(n, last, counted)
		if a == 0 {
			return at == b
		}
		return (at-b)%a == 0 && (at-b)/a >= 0
	}, nil
}

// ofIn is where the space before the word "of" stands in what :nth-child()
// was given, below 0 where it has none.
func ofIn(text string) int {
	for i := 0; i+len(" of") <= len(text); i++ {
		after := i + len(" of")
		ends := after == len(text) || !nameByte(text[after])
		if space(text[i]) && text[i+1:after] == "of" && ends {
			return i
		}
	}

	return -1
}

// step reads an+b.
func step(text string) (int, int, bool) {
	switch text {
	case "odd":
		return 2, 1, true
	case "even":
		return 2, 0, true
	}
	before, after, stepped := strings.Cut(text, "n")
	if !stepped {
		b, err := strconv.Atoi(text)
		return 0, b, err == nil
	}
	a := 1
	switch before {
	case "", "+":
	case "-":
		a = -1
	default:
		parsed, err := strconv.Atoi(before)
		if err != nil {
			return 0, 0, false
		}
		a = parsed
	}
	if after == "" {
		return a, 0, true
	}
	b, err := strconv.Atoi(after)
	return a, b, err == nil
}

// ofTheTag are the elements that count beside n: every one, or those of its
// tag.
func ofTheTag(n *webdom.Node, typed bool) func(*webdom.Node) bool {
	return func(c *webdom.Node) bool { return !typed || webdom.TagName(c) == webdom.TagName(n) }
}

// position is n's place from 1 among its siblings that count.
func position(n *webdom.Node, last bool, counts func(*webdom.Node) bool) int {
	step := webdom.PreviousSibling
	if last {
		step = webdom.NextSibling
	}
	at := 1
	for c := step(n); c != nil; c = step(c) {
		if webdom.KindOf(c) == webdom.KindElement && counts(c) {
			at++
		}
	}
	return at
}

// states are the pseudo-classes without arguments.
func states() map[string]func(*webdom.Node, matcher) bool {
	never := func(*webdom.Node, matcher) bool { return false }
	nth := func(last, typed bool) func(*webdom.Node, matcher) bool {
		return func(n *webdom.Node, _ matcher) bool { return position(n, last, ofTheTag(n, typed)) == 1 }
	}
	only := func(typed bool) func(*webdom.Node, matcher) bool {
		return func(n *webdom.Node, _ matcher) bool {
			counts := ofTheTag(n, typed)

			return position(n, false, counts) == 1 && position(n, true, counts) == 1
		}
	}
	empty := func(n *webdom.Node, _ matcher) bool {
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			if webdom.KindOf(c) == webdom.KindElement || webdom.IsText(c) && webdom.Text(c) != "" {
				return false
			}
		}
		return true
	}
	all := map[string]func(*webdom.Node, matcher) bool{
		"first-child": nth(false, false), "last-child": nth(true, false), "only-child": only(false),
		"first-of-type": nth(false, true), "last-of-type": nth(true, true), "only-of-type": only(true),
		"empty":   empty,
		"heading": func(n *webdom.Node, _ matcher) bool { return headingTag(n) > 0 },
		"root": func(n *webdom.Node, m matcher) bool {
			parent := webdom.Parent(n)
			if parent == nil || webdom.KindOf(parent) != webdom.KindDocument {
				return false
			}
			return m.document == nil || m.document(parent)
		},
		"scope":   func(n *webdom.Node, m matcher) bool { return n == m.scope },
		"focus":   func(n *webdom.Node, m matcher) bool { return m.focused != nil && m.focused(n) },
		"target":  func(n *webdom.Node, m matcher) bool { return m.target != nil && m.target(n) },
		"visited": never, "autofill": never, "-webkit-autofill": never,
		hostClass: never, "has-slotted": never, "current": never, "past": never, "future": never,
	}
	for _, pseudo := range shownStates {
		all[pseudo] = func(n *webdom.Node, m matcher) bool { return m.shown != nil && m.shown(n, pseudo) }
	}
	maps.Copy(all, controlStates())
	maps.Copy(all, chromeStates())
	return all
}

// shownStates are the pseudo-classes of what a person does to the page
// as shown: where the pointer is, what a press holds, what the keys
// focused, the pickers and popovers open.
//
//nolint:gochecknoglobals // a table
var shownStates = []string{"hover", "active", "focus-visible", "focus-within", "popover-open", modal}

// modal is the pseudo-class of a dialog shown modal, which the page's
// scripts keep (dialogs.go).
const modal = "modal"
