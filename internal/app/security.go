package app

import (
	"crypto/tls"
	_ "embed"
	"errors"
	"fmt"
	"strings"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/pkg/connection"
)

//go:embed security.css
var securitySheet string

// securityNotch is how far from the panel's left edge its notch points.
const securityNotch = 32

// securityPanel is the card that hangs from the shield in the address
// field: the connection of the shown page and the certificate it came
// with, read from the page's own load.
type securityPanel struct {
	root, notch, body *ui.Node
	report            connection.Report
	// certificate is whether the certificate view is shown, chosen the
	// certificate of the chain it shows, and all whether every other
	// name that certificate is valid for is listed.
	certificate bool
	chosen      int
	all         bool
}

// buildSecurity makes the panel, closed.
func (s *Screen) buildSecurity() *ui.Node {
	css.AddSheet(s.doc, securitySheet)
	p := &s.security
	p.notch = html.Span(ui.Class("notch"))
	p.body = html.Div(ui.Class("body"))
	p.root = html.Div(
		ui.ID("security"),
		ui.Attr("role", "dialog"),
		ui.Attr("aria-label", "Connection"),
		p.notch,
		p.body,
		ui.OnBack(func(e ui.Event) {
			s.closeSecurity(true)
			e.StopPropagation()
		}),
	)
	return p.root
}

// shieldButton is the shield at the start of the address field, which
// opens the panel and closes it: smaller than the row's buttons, inside
// the field (own-height, for ember's align checks).
func (s *Screen) shieldButton() *ui.Node {
	s.lock = html.Img(ui.ID("lock"), ui.Attr("alt", ""))
	s.shield = html.Button(
		ui.ID("shield"),
		ui.Class("own-height"),
		ui.Attr("aria-expanded", "false"),
		s.lock,
		ui.OnClick(s.toggleSecurity),
	)
	return s.shield
}

func (s *Screen) securityOpen() bool { return s.security.root.HasClass("shown") }

func (s *Screen) toggleSecurity() {
	if s.securityOpen() {
		s.closeSecurity(false)
		return
	}
	s.openSecurity()
}

// openSecurity shows the panel on the summary of the shown page's
// connection.
func (s *Screen) openSecurity() {
	s.menu.Close()
	s.closePanel(false)
	s.closeCard(false)
	s.closeSheets(nil)
	p := &s.security
	p.report = s.connection()
	p.certificate, p.all = false, false
	p.chosen = len(p.report.Chain) - 1
	p.root.AddClass("shown")
	s.shield.SetAttr("aria-expanded", "true")
	toggle(s.shield, "on", true)
	s.showSecurity()
	s.hangFromStart(p.root, s.shield, securityNotch)
}

// closeSecurity closes the panel; refocus gives the shield the focus.
func (s *Screen) closeSecurity(refocus bool) {
	if !s.securityOpen() {
		return
	}
	s.security.root.RemoveClass("shown")
	s.shield.SetAttr("aria-expanded", "false")
	toggle(s.shield, "on", false)
	if refocus {
		s.doc.Focus(s.shield)
	}
}

// followSecurity keeps the open panel under the shield, and closes it at
// Escape and at a press on anything but the panel and the shield, whose
// own click closes it.
func (s *Screen) followSecurity() {
	if !s.securityOpen() {
		return
	}
	s.hangFromStart(s.security.root, s.shield, securityNotch)
	in := s.win.Input()
	if in.Pressed(input.KeyEscape) {
		s.closeSecurity(false)
		return
	}
	if !in.Pressed(input.MouseLeft) {
		return
	}
	for _, kept := range []*ui.Node{s.security.root, s.shield} {
		if r, ok := s.doc.BoxOf(kept); ok && r.Contains(in.Mouse()) {
			return
		}
	}
	s.closeSecurity(false)
}

// hangFromStart places card, a card of the stage whose notch is notch
// from its left edge, so the notch points at the middle of from.
func (s *Screen) hangFromStart(card, from *ui.Node, notch float32) {
	stage, _ := s.doc.BoxOf(s.status.Parent())
	anchor, ok := s.doc.BoxOf(from)
	if !ok {
		return
	}
	left := max(anchor.Center().X-stage.X-notch, 8)
	style := fmt.Sprintf("left: %gpx", left)
	if shown, _ := card.Attr("style"); shown != style {
		css.SetStyle(card, style)
	}
}

// connection is what the shown page came over, as its load kept it.
func (s *Screen) connection() connection.Report {
	address := s.browser.Tab().Current()
	var (
		state *tls.ConnectionState
		err   error
	)
	if page := s.session().pages[address]; page != nil {
		state, err = page.TLS, page.Err
	}
	trust := connection.Trust{System: s.system, Run: s.opts.RunRoots}
	return connection.Of(address, state, err, trust)
}

// refused reports whether the shown page's certificate was refused.
func (s *Screen) refused() bool {
	page := s.session().pages[s.browser.Tab().Current()]
	if page == nil {
		return false
	}
	var refusal *tls.CertificateVerificationError
	return errors.As(page.Err, &refusal)
}

// kindClass names the kind of a connection for the panel's colours.
func kindClass(k connection.Kind) string {
	switch k {
	case connection.Secure:
		return "secure"
	case connection.Refused:
		return "refused"
	case connection.Plain:
		return "plain"
	case connection.Unreached:
		return "unreached"
	case connection.Own:
	}
	return "own"
}

// showSecurity draws the panel's view: the summary or the certificate.
func (s *Screen) showSecurity() {
	p := &s.security
	for _, k := range []connection.Kind{
		connection.Own,
		connection.Plain,
		connection.Secure,
		connection.Refused,
		connection.Unreached,
	} {
		toggle(p.root, kindClass(k), k == p.report.Kind)
	}
	toggle(p.root, "wide", p.certificate)
	empty(p.body)
	if p.certificate {
		p.body.Append(s.certificateView()...)
		return
	}
	p.body.Append(s.securitySummary()...)
}

// securitySummary is the panel's first view: the host and its verdict,
// the certificate, the connection and what the site keeps.
func (s *Screen) securitySummary() []*ui.Node {
	r := s.security.report
	head := html.Div(
		ui.Class("head"),
		html.Div(ui.Class("badge"), glyph(badgeOf(r.Kind))),
		html.Div(
			ui.Class("said"),
			html.Div(ui.ID("security-host"), ui.Text(r.Host)),
			html.Div(ui.ID("security-title"), ui.Text(r.Title())),
			html.Div(ui.ID("security-says"), ui.Text(r.Says())),
		),
	)
	nodes := []*ui.Node{head}
	if r.Kind == connection.Secure || r.Kind == connection.Refused {
		verdict := html.Span(ui.ID("security-verdict"), ui.Text(r.Verdict()))
		certificate := s.securityRow(
			"security-certificate",
			"certificate",
			html.Div(ui.Text("Certificate "), verdict),
			html.Div(ui.ID("security-issued"), ui.Class("dim"), ui.Text(r.Issued())),
			func() {
				s.security.certificate = true
				s.showSecurity()
			},
		)
		connected := s.securityRow(
			"security-connection",
			"connection",
			html.Div(ui.Text("Connection")),
			html.Div(ui.ID("security-line"), ui.Class("dim"), ui.Text(r.Line())),
			nil,
		)
		nodes = append(nodes, certificate, connected)
	}
	if r.Kind != connection.Own {
		stored := s.securityRow(
			"security-storage",
			"stored",
			html.Div(ui.Text("Cookies and site data")),
			html.Div(ui.ID("security-stored"), ui.Class("dim"), ui.Text(storedLine(s.storedBy()))),
			s.openStorage,
		)
		nodes = append(nodes, stored)
	}
	return nodes
}

// securityRow is a row of the summary: its icon, its name and its line,
// a chevron and a click when it opens something.
func (s *Screen) securityRow(id, icon string, name, line *ui.Node, click func()) *ui.Node {
	row := html.Div(
		ui.ID(id),
		ui.Class("row"),
		glyph(icon),
		html.Div(ui.Class("text"), name, line),
	)
	if click == nil {
		return row
	}
	row.AddClass("opens")
	ui.TabIndex(0).Apply(row)
	ui.OnClick(click).Apply(row)
	row.Append(html.Span(ui.Class("chevron"), ui.Text("›")))
	return row
}

// badgeOf is the picture the summary's head shows for a kind.
func badgeOf(k connection.Kind) string {
	switch k {
	case connection.Secure:
		return "shield-good"
	case connection.Refused:
		return "shield-bad"
	case connection.Own:
		return "logo"
	case connection.Plain, connection.Unreached:
	}
	return "unencrypted"
}

// openStorage opens the developer tools on the Storage tab, which lists
// what the site keeps.
func (s *Screen) openStorage() {
	s.closeSecurity(false)
	tools := &s.session().tools
	tools.Open, tools.Tab = true, devtools.StorageTab
	s.show()
}

// storedLine counts what a site keeps, and says where it is listed.
func storedLine(kept devtools.Stored) string {
	var counts []string
	if n := len(kept.Cookies); n > 0 {
		counts = append(counts, counted(n, "cookie", "cookies"))
	}
	if n := len(kept.Local); n > 0 {
		counts = append(counts, counted(n, "local storage key", "local storage keys"))
	}
	if len(counts) == 0 {
		return "Nothing stored for this site"
	}
	return strings.Join(counts, " and ") + " · Developer tools › Storage"
}

func counted[N int | uint64](n N, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// certificateView is the panel's second view: the chain from the root
// to the site, and the fields of the certificate chosen in it.
func (s *Screen) certificateView() []*ui.Node {
	p := &s.security
	r := p.report
	back := html.Button(
		ui.ID("security-back"),
		ui.Attr("aria-label", "Back"),
		glyph("back"),
		ui.OnClick(func() {
			p.certificate = false
			s.showSecurity()
		}),
	)
	head := html.Div(
		ui.Class("head"),
		back,
		html.Div(ui.ID("security-of"), ui.Text("Certificate of "+r.Host)),
		html.Span(ui.ID("security-verdict"), ui.Text(r.Verdict())),
	)
	return []*ui.Node{
		head,
		s.chainList(),
		s.fieldGrid(),
		html.Div(
			ui.Class("foot"),
			html.Button(ui.ID("security-copy"), ui.Text("Copy SHA-256 fingerprint"), ui.OnClick(s.copyFingerprint)),
			html.Button(ui.ID("security-save"), ui.Text("Save as .pem"), ui.OnClick(s.saveCertificate)),
		),
	}
}

// chainList lists the chain, each certificate a step further in, the
// one chosen marked; a click chooses one.
func (s *Screen) chainList() *ui.Node {
	p := &s.security
	label := "Chain, from the trusted root"
	if p.report.Kind == connection.Refused {
		label = "Chain, as the site sent it"
	}
	list := html.Div(ui.ID("security-chain"), html.Div(ui.Class("label"), ui.Text(label)))
	last := len(p.report.Chain) - 1
	for i, link := range p.report.Chain {
		icon := "certificate"
		switch {
		case i == last && p.report.Kind == connection.Secure:
			icon = "certificate-good"
		case i == last:
			icon = "certificate-bad"
		}
		item := html.Div(
			ui.Class("link"),
			ui.TabIndex(0),
			glyph(icon),
			html.Span(ui.Class("name"), ui.Text(link.Name())),
			html.Span(ui.Class("role"), ui.Text(link.Role)),
			ui.OnClick(func() {
				p.chosen, p.all = i, false
				s.showSecurity()
			}),
		)
		css.SetStyle(item, fmt.Sprintf("padding-left: %dpx", 10+14*i))
		toggle(item, "chosen", i == p.chosen)
		list.Append(item)
	}
	return list
}

// fieldGrid is what the chosen certificate says, a name and a value a
// line; a list of names that was cut ends with what lists them all.
func (s *Screen) fieldGrid() *ui.Node {
	p := &s.security
	grid := html.Div(ui.ID("security-fields"))
	for _, f := range p.report.Fields(p.chosen, s.opts.Now(), p.all) {
		value := html.Div(ui.Class("value"), ui.Text(f.Value))
		toggle(value, "mono", f.Mono)
		if f.Cut {
			value.Append(html.Button(ui.ID("security-all"), ui.Text("show all"), ui.OnClick(func() {
				p.all = true
				s.showSecurity()
			})))
		}
		grid.Append(html.Div(ui.Class("label"), ui.Text(f.Name)), value)
	}
	return grid
}

// chosenLink is the certificate the certificate view shows.
func (s *Screen) chosenLink() (connection.Link, bool) {
	p := &s.security
	if p.chosen < 0 || p.chosen >= len(p.report.Chain) {
		return connection.Link{}, false
	}
	return p.report.Chain[p.chosen], true
}

func (s *Screen) copyFingerprint() {
	if link, ok := s.chosenLink(); ok {
		s.win.SetClipboard(link.Fingerprint())
		s.tell("Copied the SHA-256 fingerprint of " + link.Name())
	}
}

// saveCertificate asks the system where to save the chosen certificate
// as a .pem file, as a page is saved: to the downloads off macOS.
func (s *Screen) saveCertificate() {
	link, ok := s.chosenLink()
	if !ok {
		return
	}
	address := s.browser.Tab().Current()
	if s.system != macOS {
		s.saves.Write(address, link.FileName(), pemType, link.PEM())
		return
	}
	dialog := platform.NewSaveDialog(
		platform.SuggestedName(link.FileName()),
		platform.StartIn(s.downloadsDir()),
	)
	s.savesAsked[dialog] = pageSave{address: address, media: pemType, source: link.PEM()}
	s.win.Ask(dialog)
}

// pemType is the media type of a certificate saved as PEM.
const pemType = "application/x-pem-file"
