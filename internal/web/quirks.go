package web

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"

	"github.com/lantervale/light/internal/webdom"
)

// Quirks reports whether browsers read the HTML document root in quirks
// mode, as the HTML standard has it: one with no doctype, or with one of
// the old doctypes it lists.
func Quirks(root *webdom.Node) bool {
	for n := webdom.FirstChild(root); n != nil; n = webdom.NextSibling(n) {
		if webdom.KindOf(n) == webdom.KindDoctype {
			return quirky(n)
		}
	}

	return true
}

// quirky reports whether a doctype is one of quirks mode's.
func quirky(doctype *webdom.Node) bool {
	public := strings.ToLower(attr(doctype, doctypePublic))
	system, addressed := lookup(doctype, doctypeSystem)

	switch {
	case !strings.EqualFold(webdom.TagName(doctype), "html"):
		return true
	case strings.EqualFold(system, "http://www.ibm.com/data/dtd/v11/ibmxhtml1-transitional.dtd"):
		return true
	case slices.Contains(quirkyNames, public):
		return true
	case !addressed && startsWithOne(public, quirkyAlone):
		return true
	}

	return startsWithOne(public, quirkyStarts)
}

func startsWithOne(text string, starts []string) bool {
	return slices.ContainsFunc(starts, func(start string) bool {
		return strings.HasPrefix(text, start)
	})
}

// The public identifiers of the doctypes of quirks mode, in lower case:
// whole ones, the starts of those that are so without an address, and the
// starts of those that always are.
//
//nolint:gochecknoglobals // the HTML standard's lists
var (
	quirkyNames = []string{
		"-//w3o//dtd w3 html strict 3.0//en//",
		"-/w3c/dtd html 4.0 transitional/en",
		"html",
	}
	quirkyAlone = []string{
		"-//w3c//dtd html 4.01 frameset//",
		"-//w3c//dtd html 4.01 transitional//",
	}
	quirkyStarts = []string{
		"+//silmaril//dtd html pro v0r11 19970101//",
		"-//advasoft ltd//dtd html 3.0 aswedit + extensions//",
		"-//as//dtd html 3.0 aswedit + extensions//",
		"-//ietf//dtd html 2.0 level 1//",
		"-//ietf//dtd html 2.0 level 2//",
		"-//ietf//dtd html 2.0 strict level 1//",
		"-//ietf//dtd html 2.0 strict level 2//",
		"-//ietf//dtd html 2.0 strict//",
		"-//ietf//dtd html 2.0//",
		"-//ietf//dtd html 2.1e//",
		"-//ietf//dtd html 3.0//",
		"-//ietf//dtd html 3.2 final//",
		"-//ietf//dtd html 3.2//",
		"-//ietf//dtd html 3//",
		"-//ietf//dtd html level 0//",
		"-//ietf//dtd html level 1//",
		"-//ietf//dtd html level 2//",
		"-//ietf//dtd html level 3//",
		"-//ietf//dtd html strict level 0//",
		"-//ietf//dtd html strict level 1//",
		"-//ietf//dtd html strict level 2//",
		"-//ietf//dtd html strict level 3//",
		"-//ietf//dtd html strict//",
		"-//ietf//dtd html//",
		"-//metrius//dtd metrius presentational//",
		"-//microsoft//dtd internet explorer 2.0 html strict//",
		"-//microsoft//dtd internet explorer 2.0 html//",
		"-//microsoft//dtd internet explorer 2.0 tables//",
		"-//microsoft//dtd internet explorer 3.0 html strict//",
		"-//microsoft//dtd internet explorer 3.0 html//",
		"-//microsoft//dtd internet explorer 3.0 tables//",
		"-//netscape comm. corp.//dtd html//",
		"-//netscape comm. corp.//dtd strict html//",
		"-//o'reilly and associates//dtd html 2.0//",
		"-//o'reilly and associates//dtd html extended 1.0//",
		"-//o'reilly and associates//dtd html extended relaxed 1.0//",
		"-//softquad software//dtd hotmetal pro 6.0::19990601::extensions to html 4.0//",
		"-//softquad//dtd hotmetal pro 4.0::19971010::extensions to html 4.0//",
		"-//spyglass//dtd html 2.0 extended//",
		"-//sq//dtd html 2.0 hotmetal + extensions//",
		"-//sun microsystems corp.//dtd hotjava html//",
		"-//sun microsystems corp.//dtd hotjava strict html//",
		"-//w3c//dtd html 3 1995-03-24//",
		"-//w3c//dtd html 3.2 draft//",
		"-//w3c//dtd html 3.2 final//",
		"-//w3c//dtd html 3.2//",
		"-//w3c//dtd html 3.2s draft//",
		"-//w3c//dtd html 4.0 frameset//",
		"-//w3c//dtd html 4.0 transitional//",
		"-//w3c//dtd html experimental 19960712//",
		"-//w3c//dtd html experimental 970421//",
		"-//w3c//dtd w3 html//",
		"-//w3o//dtd w3 html 3.0//",
		"-//webtechs//dtd mozilla html 2.0//",
		"-//webtechs//dtd mozilla html//",
	}
)

// quirksText is the sheet under a page's own in quirks mode: what Chrome's has for it. Any rule of
// the page's wins over its layer, which is the first. An hspace says a picture's margins itself.
const quirksText = `@layer light-quirks {
	table {
		font-size: medium;
		font-style: normal;
		font-variant: normal;
		font-weight: normal;
		line-height: normal;
		text-align: start;
		white-space: normal;
	}

	input:not([type="image" i]),
	textarea {
		box-sizing: border-box;
	}

	form {
		margin-block-end: 1em;
	}

	img[align="left" i]:not([hspace]) {
		margin-right: 3px;
	}

	img[align="right" i]:not([hspace]) {
		margin-left: 3px;
	}
}`

// inCell are the elements a line of pictures in a table cell may be written
// with, beside the pictures.
//
//nolint:gochecknoglobals // a constant list
var inCell = []string{
	webdom.A,
	webdom.B,
	webdom.Big,
	webdom.Br,
	webdom.Em,
	webdom.Font,
	webdom.I,
	webdom.Nobr,
	webdom.Small,
	webdom.Span,
	webdom.Strong,
}

// rehold holds the pictures of the table cell n is, or is on a line of, or
// lets go of them, after a change of n.
func (t *Tree) rehold(n *webdom.Node) {
	if !t.b.quirks {
		return
	}
	if cell := cellOf(n); cell != nil {
		t.b.hold(cell)
	}
}

// hold keeps the pictures of a table cell on one line in a page in quirks mode: the cell
// is then as wide as all of them.
// A cell with a width of its own, or with anything but pictures, wraps as
// any other.
func (b *builder) hold(cell *webdom.Node) {
	if !b.quirks || !isCell(cell) {
		return
	}
	holds := !sized(cell) && onlyPictures(cell)
	if holds == webdom.Held(cell) {
		return
	}

	if holds {
		webdom.SetHeld(cell, true)
		ui.SetStyled(cell, wrapping(style.WhiteSpace(style.WhiteSpaceNoWrap)))
		return
	}
	release(cell)
}

// release lets go of the pictures of a table cell that hold kept on one line.
func release(cell *webdom.Node) {
	if !webdom.Held(cell) {
		return
	}

	webdom.SetHeld(cell, false)
	ui.SetStyled(cell, wrapping(style.WhiteSpace(style.RevertLayer)))
	if own, styled := lookup(cell, "style"); styled {
		// Written after it, the cell's own style wins over the revert.
		cell.SetAttr("style", own)
	}
}

// wrapping is what a white space says of lines that wrap, and nothing of
// the spaces and the line breaks it keeps.
func wrapping(space style.Group) style.Group {
	return slices.DeleteFunc(space, func(d style.Declaration) bool {
		return d.Name() != "text-wrap-mode"
	})
}

func isCell(n *webdom.Node) bool {
	return webdom.IsHTML(n, webdom.Td) || webdom.IsHTML(n, webdom.Th)
}

// cellOf is the table cell n is, or is on a line of, nil for none.
func cellOf(n *webdom.Node) *webdom.Node {
	for ; n != nil; n = webdom.Parent(n) {
		if isCell(n) {
			return n
		}
		is := htmlName(n)
		if webdom.KindOf(n) == webdom.KindElement && is != webdom.Img && !slices.Contains(inCell, is) {
			return nil
		}
	}

	return nil
}

// sized reports whether a cell is written with a width of its own.
func sized(cell *webdom.Node) bool {
	return attr(cell, "width") != "" || strings.Contains(strings.ToLower(attr(cell, "style")), "width")
}

// onlyPictures reports whether n holds a picture, and nothing else that
// shows but spaces.
func onlyPictures(n *webdom.Node) bool {
	pictures := 0
	var alone func(n *webdom.Node) bool
	alone = func(n *webdom.Node) bool {
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			switch {
			case webdom.IsText(c):
				if strings.Trim(webdom.Text(c), " \t\n\f\r") != "" {
					return false
				}
			case webdom.KindOf(c) != webdom.KindElement:
			case webdom.IsHTML(c, webdom.Img):
				pictures++
			case !slices.Contains(inCell, htmlName(c)) || !alone(c):
				return false
			}
		}

		return true
	}

	return alone(n) && pictures > 0
}
