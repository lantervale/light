package devtools

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/cookies"
)

// expiresLayout is how a cookie's expiry is written.
const expiresLayout = "2 Jan 2006, 15:04"

// cookieCells are a cookie's cells: its name, value, domain, expiry,
// flags as badges and size.
func cookieCells(c cookies.Cookie) []*ui.Node {
	flags := html.Span()
	for _, flag := range flagsOf(c) {
		flags.Append(html.Span(ui.Class("dt-badge"), ui.Text(flag)))
	}
	return []*ui.Node{
		html.Span(ui.Text(cut(c.Name))),
		html.Span(ui.Class("dt-quiet"), ui.Text(cut(c.Value))),
		html.Span(ui.Class("dt-quiet"), ui.Text(domainOf(c))),
		html.Span(ui.Text(expiresOf(c, "Session"))),
		flags,
		sizeCell(len(c.Name) + len(c.Value)),
	}
}

// cookieKeys sort the cookies: a cookie that ends with the session
// after every dated one.
func cookieKeys(c cookies.Cookie) []Key {
	expires := Number(math.MaxFloat64)
	if c.Persistent() {
		expires = Time(c.Expires)
	}
	return []Key{
		Text(c.Name),
		Text(cut(c.Value)),
		Text(domainOf(c)),
		expires,
		Text(strings.Join(flagsOf(c), " ")),
		Number(float64(len(c.Name) + len(c.Value))),
	}
}

// flagsOf are a cookie's flags as its badges say them.
func flagsOf(c cookies.Cookie) []string {
	var flags []string
	if c.Secure {
		flags = append(flags, "Secure")
	}
	if c.HTTPOnly {
		flags = append(flags, "HttpOnly")
	}
	if same := string(c.SameSite); same != "" {
		flags = append(flags, strings.ToUpper(same[:1])+same[1:])
	}
	return flags
}

// domainOf is the domain a cookie goes to, a dot before it when its
// subdomains have it too.
func domainOf(c cookies.Cookie) string {
	if c.HostOnly {
		return c.Domain
	}
	return "." + c.Domain
}

// expiresOf is when a cookie ends, session for one that ends with the
// session.
func expiresOf(c cookies.Cookie, session string) string {
	if !c.Persistent() {
		return session
	}
	return c.Expires.Local().Format(expiresLayout)
}

// showDetail fills the detail with the entry selected, of kind k: its
// whole key, its size, the buttons that copy it, a cookie's attributes
// and its value, the first previewBytes of it, pretty when it is JSON.
func (s *storage) showDetail(k kind, e *entry) {
	if e == nil {
		fill(s.detail,
			html.Div(ui.Class("dt-storage-head"),
				html.Div(ui.Class("dt-storage-kind"), ui.Text(k.about)),
				html.Div(ui.Class("dt-storage-key"), ui.Text("Nothing selected"))))
		return
	}
	characters := grouped(utf8.RuneCountInString(e.value))
	meta := characters + " characters · " + sizeOf(len(e.value))
	if e.cookie != nil {
		meta = sizeOf(len(e.key)+len(e.value)) + " · sent to " + domainOf(*e.cookie)
	}
	copyValue := html.Button(
		ui.ID("dt-storage-copy"),
		ui.Text("Copy value"),
		ui.OnClick(func() { s.p.copy(e.value) }),
	)
	copyJSON := html.Button(
		ui.ID("dt-storage-copy-json"),
		ui.Text("Copy as JSON"),
		ui.OnClick(func() { s.p.copy(asJSON(*e)) }),
	)
	head := html.Div(
		ui.Class("dt-storage-head"),
		html.Div(ui.Class("dt-storage-kind"), ui.Text(k.about)),
		html.Div(ui.Class("dt-storage-key"), ui.Text(cutBytes(e.key, previewBytes))),
		html.Div(ui.Class("dt-storage-meta"), ui.Text(meta)),
		html.Div(ui.Class("dt-storage-buttons"), copyValue, copyJSON),
	)
	fill(s.detail, head)
	if e.cookie != nil {
		s.detail.Append(s.sizeAttrs(attributes(*e.cookie)))
	}
	shown, whole := preview(e.value)
	s.detail.Append(
		html.Div(ui.Class("dt-storage-kind", "dt-storage-label-value"), ui.Text("Value")),
		html.Pre(ui.ID("dt-storage-preview"), ui.Text(shown)),
	)
	if !whole {
		note := "Showing the first 4 kB. Copy value takes all " + characters + " characters."
		s.detail.Append(html.Div(ui.ID("dt-storage-cut"), ui.Text(note)))
	}
}

// sizeAttrs gives the attributes' labels the width dragged, with the
// divider that drags it.
func (s *storage) sizeAttrs(grid *ui.Node) *ui.Node {
	s.attrs.begin()
	s.attrs.row(grid)
	if cells := grid.Children(); len(cells) > 0 {
		s.attrs.grip(cells[0], 0)
	}
	return grid
}

// attributes are a cookie's domain, path, expiry and flags.
func attributes(c cookies.Cookie) *ui.Node {
	grid := html.Div(ui.Class("dt-storage-attrs"))
	for _, attribute := range [][2]string{
		{domainColumn, domainOf(c)},
		{"Path", c.Path},
		{"Expires", expiresOf(c, "When the session ends")},
		{"Flags", strings.Join(flagsOf(c), " · ")},
	} {
		grid.Append(
			html.Span(ui.Class("dt-storage-attr"), ui.Text(attribute[0])),
			html.Span(ui.Text(attribute[1])),
		)
	}
	return grid
}

// preview is the start of a value the detail shows, indented when it
// is JSON, and whether it is whole.
func preview(value string) (string, bool) {
	text := value
	if json.Valid([]byte(value)) {
		var indented bytes.Buffer
		if json.Indent(&indented, []byte(value), "", "  ") == nil {
			text = indented.String()
		}
	}
	shown := cutBytes(text, previewBytes)
	return breakable(shown), len(shown) == len(text)
}

// breakable is text with a zero-width space every 64 runes of a run
// with no space: the preview wraps there as between words. A run cut
// anywhere costs ember's layout far more than one cut at spaces.
func breakable(text string) string {
	var b strings.Builder
	run := 0
	for _, r := range text {
		if r == ' ' || r == '\n' {
			run = 0
		} else if run++; run > 64 {
			b.WriteRune('\u200b')
			run = 1
		}
		b.WriteRune(r)
	}
	return b.String()
}

// cutBytes is text cut to its first n bytes, at a rune's start.
func cutBytes(text string, n int) string {
	if len(text) <= n {
		return text
	}
	for n > 0 && !utf8.RuneStart(text[n]) {
		n--
	}
	return text[:n]
}

// asJSON is an entry as Copy as JSON puts it: a key and its value, or
// a cookie with its attributes.
func asJSON(e entry) string {
	var copied any = struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}{e.key, e.value}
	if e.cookie != nil {
		c := *e.cookie
		var expires *string
		if c.Persistent() {
			at := c.Expires.UTC().Format("2006-01-02T15:04:05Z")
			expires = &at
		}
		copied = struct {
			Name     string  `json:"name"`
			Value    string  `json:"value"`
			Domain   string  `json:"domain"`
			Path     string  `json:"path"`
			Expires  *string `json:"expires"`
			Secure   bool    `json:"secure"`
			HTTPOnly bool    `json:"httpOnly"`
			SameSite string  `json:"sameSite"`
		}{c.Name, c.Value, domainOf(c), c.Path, expires, c.Secure, c.HTTPOnly, string(c.SameSite)}
	}
	data, err := json.Marshal(copied)
	if err != nil {
		return ""
	}
	return string(data)
}
