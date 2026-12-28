package web

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/lantervale/ember/ui"
	_ "github.com/lantervale/ember/ui/svg" // the "svg pictures" adaptation

	"github.com/lantervale/light/internal/look"
	"github.com/lantervale/light/internal/webdom"
)

const (
	// maxBytes is how much of a page's or a sheet's text is read.
	maxBytes = 4 << 20
	// maxPicture is the largest picture drawn.
	maxPicture  = 8 << 20
	maxSheets   = 64
	maxScripts  = 64
	maxElements = 32000
	// maxIcons is how many of a site's icons are tried.
	maxIcons = 3
)

// timesNewRoman is Chrome's default family on Windows and Linux.
const timesNewRoman = "Times New Roman"

// pageFamilies are the faces Chrome draws the generic families and a
// page that names no family with, by the names system knows them by:
// core fonts of macOS and Windows, their likenesses on Linux, where none
// is sure to be installed.
func pageFamilies(system string) ui.Families {
	switch system {
	case "darwin":
		return ui.Families{
			Serif:     []string{"Times"},
			SansSerif: []string{"Helvetica"},
			Monospace: []string{"Menlo"},
			Initial:   []string{"Times"},
		}
	case "windows":
		return ui.Families{
			Serif:     []string{timesNewRoman},
			SansSerif: []string{"Arial"},
			Monospace: []string{"Consolas"},
			Initial:   []string{timesNewRoman},
		}
	}
	serif := []string{timesNewRoman, "Liberation Serif", "Tinos", "DejaVu Serif"}
	return ui.Families{
		Serif:     serif,
		SansSerif: []string{"Arial", "Liberation Sans", "Arimo", "DejaVu Sans"},
		Monospace: []string{"Courier New", "Liberation Mono", "Cousine", "DejaVu Sans Mono"},
		Initial:   serif,
	}
}

// adaptation is one thing light does to a site's page for ui to
// show it: ui reads a CSS subset checked against Chrome and refuses the
// rest with a warning, and has no script engine, where a site is written
// for a browser. The page's sheets themselves go to ui as the site wrote them.
type adaptation struct {
	name, what string
	// option is set on the page's Document.
	option ui.DocumentOption
}

// Adaptation says one of them, for the About page.
type Adaptation struct{ Name, What string }

// Adaptations lists every adaptation of a site's page.
func Adaptations() []Adaptation {
	list := make([]Adaptation, len(adaptations))
	for i, a := range adaptations {
		list[i] = Adaptation{a.name, a.what}
	}
	return list
}

// adaptations is every one of them, each tested under its name
// (adaptations_test.go) and shown at light://about.
//
//nolint:gochecknoglobals // the list
var adaptations = []adaptation{
	// The page's Document.
	{
		name: "default look",
		what: "What an element looks like before any sheet, a heading large and a button with its edge, is " +
			"given to the page (ui.Defaults): a ui Document has only the look it is given.",
		option: look.Default(),
	},
	{
		name: "browser sheets",
		what: "The page's sheets and style attributes are read as a browser reads them (ui.BrowserSheets): " +
			"-webkit- names Chrome reads as plain ones are, what is another browser's goes without a warning, " +
			"@supports is answered and @layer ordered, a width is its content's, the controls a browser " +
			"sizes by their border keeping it, and the page's text is selected and copied as in a browser.",
		option: ui.BrowserSheets(),
	},
	{
		name: "sheet addresses",
		what: "Each sheet goes to ui with the address it was fetched from (ui.From), so its url() are " +
			"fetched from there; a style attribute's are from the page's.",
	},
	{
		name:   "scrolling viewport",
		what:   "The page scrolls in light's view as in a browser's window, html as high as the page.",
		option: ui.ScrollingViewport(),
	},
	{
		name: "overlay scrollbars",
		what: "The page's scrollbar lies over it and takes no width, so its lines are as wide as in a browser " +
			"whose bar takes no room.",
		option: ui.OverlayScrollbars(),
	},
	{
		name:   "system fonts",
		what:   "font-family names the machine's fonts, where a ui Document knows only the engine's faces.",
		option: ui.SystemFonts(),
	},
	{
		name: "page face",
		what: "serif, sans-serif and monospace are drawn in Chrome's faces, Times, Helvetica and Menlo on " +
			"macOS, and a page that names no font-family in Times, as in Chrome (ui.GenericFamilies), where a " +
			"ui Document's own are the engine's faces.",
		option: ui.GenericFamilies(pageFamilies(runtime.GOOS)),
	},
	{
		name: "page fonts",
		what: "The fonts of the page's @font-face rules are fetched through light's loader when text first " +
			"needs them (ui.FetchFonts), each asked by its sheet, " + megabytes(maxFont) + " at most; until they " +
			"land the text is laid out in the next family, hidden as its font-display says.",
	},
	{
		name: "imported sheets",
		what: "The sheets of the page's @import rules are fetched through light's loader (css.FetchSheets), each " +
			"asked by the sheet importing it, those served as text/css or as no type taken; the page shows " +
			"without one until it lands.",
	},

	{
		name: "svg pictures",
		what: "An SVG picture in an img or a url() is drawn, at the size it shows at (light imports " +
			"ui/svg), its text, clip paths, masks, patterns and filters too; what it uses that ember's svg " +
			"reader doesn't draw (foreignObject, animation…) is a warning naming the file.",
	},

	{
		name: "svg elements",
		what: "An svg element in the page is one picture, ui's svg element holding what it holds as SVG: sized " +
			"by its attributes, its viewBox and the rules naming it, currentColor the colour of its text, and " +
			"drawn again the frame after a script changed it, and holding what it refers to elsewhere in the page: " +
			"the symbol of a use, a gradient. The rules of the page do not reach the shapes " +
			"inside it, and what ember's svg reader doesn't draw is a warning.",
	},

	// The page's elements: linked, dropped, build, link and skipped below.
	{
		name: "linked sheets",
		what: "A link is fetched as a sheet when its rel is stylesheet and its media isn't print, the first " +
			strconv.Itoa(maxSheets) + " of a page; one that can't be fetched is empty.",
	},
	{
		name: "elements left out",
		what: "ui has no element for some: " + strings.Join(droppedNames(), ", ") +
			" build nothing, their children neither.",
	},
	{
		name: "scripts",
		what: "No script is fetched or kept unless JavaScript is on in a build that has an engine. Then a " +
			"page's scripts are kept in the order they run, the first " + strconv.Itoa(maxScripts) +
			" of them, one with a src fetched as a sheet is. Scripts read the page as its parser made it: its " +
			"comments, the elements ui has none for (svg, noscript, template, script, style…) and every " +
			"attribute as written; ui is given only what it has an element for, as without scripts. A " +
			"module script is kept with its address alone: the page's scripts fetch it, and what it imports.",
	},
	{
		name: "noscript",
		what: "A page loaded without its scripts is read as a browser that runs none reads it: what a " +
			"noscript holds is the page's, its elements in its place and its sheets among the page's, in " +
			"the head too. With scripts it builds nothing.",
	},
	{
		name: "unknown elements",
		what: "An element ui has none for (a custom element, nobr…) is ui's element of its name, inline by " +
			"default, matched by a type selector of that name, with its attributes and children.",
	},
	{
		name: "links",
		what: "An a keeps its href, so :link matches it; a click opens it from the page's address when that " +
			"is http or https, a place in the page itself (#…) without fetching it again, the status bubble " +
			"naming it under the pointer.",
	},
	{
		name: "download links",
		what: "A click on an a with a download attribute saves what its href names, under the attribute's " +
			"name when it gives one, and leaves the tab where it is.",
	},
	{
		name: "forms",
		what: "A form is sent by a click on its submit button or by Enter in one of its fields, which clicks its " +
			"first submit button or, without one, sends a form of that field alone, once ui finds its fields " +
			"valid (unless novalidate): a GET opens its action, from the page's address, with the names and " +
			"values of its controls as the query, in the page's encoding, a POST carries them. A form of " +
			"multipart/form-data is not sent.",
	},
	{
		name: "attributes left out",
		what: "on… handlers and autofocus aren't copied, nor an href on anything but an a.",
	},
	{
		name: "refresh",
		what: "A page that sends elsewhere at once, by a Refresh header or a meta refresh of 0 seconds, is " +
			"followed there as a redirect is and counts as one; a refresh that waits is left alone, and one " +
			"in a noscript when the page's scripts run.",
	},
	{
		name: "quirks mode",
		what: "A page with no doctype, or an old one, is in quirks mode: its body answers for the size and the " +
			"scroll of the window, and the pictures of a table cell that holds nothing else, and has no width of " +
			"its own, stay on one line. The other rules of quirks mode aren't followed.",
	},
	{
		name: "limits",
		what: fmt.Sprintf("A page's or a sheet's text is read up to %d MB, a page built up to %d elements, "+
			"which a bar under the header then says, and "+
			"a picture drawn up to %d MB.", maxBytes>>20, maxElements, maxPicture>>20),
	},
}

// options are the Document options of a page: its adaptations', and a
// drag of the right button selecting its text, which is light's own
// and asks ui for what no browser does.
func options() []ui.DocumentOption {
	opts := []ui.DocumentOption{ui.RightDragSelects()}
	for _, a := range adaptations {
		if a.option != nil {
			opts = append(opts, a.option)
		}
	}
	return opts
}

// linked reports whether n is a link to a sheet the page is shown with:
// one with no href, or an empty one, links to nothing, as HTML has it.
func linked(n *webdom.Node) bool {
	sheet := webdom.AtomOf(n) == atom.Link && strings.EqualFold(attr(n, "rel"), "stylesheet")
	addressed := strings.TrimSpace(attr(n, "href")) != ""
	return sheet && addressed && attr(n, "media") != "print"
}

//nolint:gochecknoglobals,exhaustive // the elements left out, not every element there is
var dropped = map[atom.Atom]bool{
	atom.Head: true, atom.Script: true, atom.Style: true, atom.Link: true, atom.Meta: true,
	atom.Template: true, atom.Object: true,
	atom.Embed: true, atom.Video: true, atom.Audio: true,
}

func droppedNames() []string {
	var names []string
	for tag, out := range dropped {
		if out {
			names = append(names, tag.String())
		}
	}
	slices.Sort(names)
	return names
}

// build is the ui element of an HTML tag, ui's element of that name for
// one it has none for: an unknown or custom element, inline by default
// and matched by a type selector of its name, as in a browser.
func build(tag string) *ui.Node {
	if element, ok := elements[tag]; ok {
		return element()
	}
	return ui.Element(tag)
}

// skips reports whether an attribute of n stays off the element built
// for it: those skipped, but a script's handlers and a link's href once
// scripts run, and none on an element listed out of sight for them.
func (b *builder) skips(n *webdom.Node, key string) bool {
	switch {
	case b.tree == nil:
		return skipped(key)
	case strings.HasPrefix(key, "on"):
		if b.tree.handlers == nil {
			b.tree.handlers = map[string]bool{}
		}
		b.tree.handlers[key] = true
		return false
	case kept[webdom.AtomOf(n)]:
		return false
	case key == hrefAttr:
		if webdom.AtomOf(n) != atom.A {
			return true
		}
		if _, holds := CodeIn(attr(n, key)); holds {
			b.tree.linksCode = true
		}
		return false
	}
	return skipped(key)
}

// link makes a, an a element built from n, a link to its href: the href
// :link matches by, and a click that opens it from the page's address,
// a place in the page itself as any other, or saves it when n has a
// download attribute, unless it is nothing light opens. A place in the
// page is not saved.
func (b *builder) link(a *ui.Node, n *webdom.Node) {
	href := attr(n, "href")
	if href == "" {
		return
	}
	a.SetAttr("href", href)
	name, saved := lookup(n, "download")
	if saved && strings.HasPrefix(href, "#") {
		return
	}
	address := b.destination(href)
	follow := func() { b.open(address, attr(n, "target")) }
	if from := b.saving(href); saved && from != "" {
		follow = func() { b.links.Save(from, name) }
	} else if address == "" {
		return
	}
	ui.OnClick(follow).Apply(a)
	ui.OnPointerEnter(func() { b.links.Over(address) }).Apply(a)
	ui.OnPointerLeave(func() { b.links.Over("") }).Apply(a)
}

// skipped reports whether an attribute stays off the element built: a
// script's handler, autofocus, which would take the focus from light's own
// window, and href, which link sets on an a alone.
func skipped(key string) bool {
	return strings.HasPrefix(key, "on") || key == "autofocus" || key == hrefAttr
}

// cut is text up to what is read of a page or a sheet.
func cut(text string) string {
	return text[:min(len(text), maxBytes)]
}

// metaRefresh is the content of the first meta refresh of an HTML page,
// "" for none: what a noscript holds is the page's only when its scripts
// do not run.
func metaRefresh(page string, scripts bool) string {
	text := cut(page)
	if !namesRefresh(text) {
		return ""
	}
	root, err := webdom.Parse(text, scripts)
	if err != nil {
		return ""
	}
	var find func(n *webdom.Node) string
	find = func(n *webdom.Node) string {
		if webdom.AtomOf(n) == atom.Meta && strings.EqualFold(attr(n, "http-equiv"), "refresh") {
			return attr(n, "content")
		}
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			if content := find(c); content != "" {
				return content
			}
		}
		return ""
	}
	return find(root)
}

// namesRefresh reports whether the text of a page gives some http-equiv the
// value refresh, in a meta or anywhere else: most pages do not, and need no
// parse to know it.
func namesRefresh(text string) bool {
	const before, after = "http", "-equiv"
	for {
		dash := strings.IndexByte(text, '-')
		if dash < 0 {
			return false
		}
		start, end := dash-len(before), dash+len(after)
		named := start >= 0 && end <= len(text) && strings.EqualFold(text[start:end], before+after)
		if named && strings.EqualFold(html.UnescapeString(valueAt(text[end:])), "refresh") {
			return true
		}
		text = text[dash+1:]
	}
}

// valueAt is the value written after the name of an attribute, "" for none.
func valueAt(text string) string {
	const spaces = " \t\n\f\r"
	rest, given := strings.CutPrefix(strings.TrimLeft(text, spaces), "=")
	if !given {
		return ""
	}

	rest = strings.TrimLeft(rest, spaces)
	ends := spaces + ">"
	if rest != "" && (rest[0] == '"' || rest[0] == '\'') {
		rest, ends = rest[1:], rest[:1]
	}
	if end := strings.IndexAny(rest, ends); end >= 0 {
		return rest[:end]
	}

	return rest
}
