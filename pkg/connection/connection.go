// Package connection tells what a page came over: a connection over
// https and the chain its certificate was verified by, one refused for
// its certificate and why, plain http, or a page of light's own. It
// reads only what the page's own load kept, never fetching again.
package connection

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Kind is what a page came over.
type Kind int

const (
	// Own is a page of light's, or none.
	Own Kind = iota
	// Plain is http: nothing is encrypted.
	Plain
	// Secure is https with a certificate the system's trust store
	// vouches for.
	Secure
	// Refused is https whose certificate was refused before the page.
	Refused
	// Unreached is https with no connection kept: a page still on its
	// way, or a server never reached.
	Unreached
)

// Report is what light tells of the connection of a page.
type Report struct {
	// Host is the host of the page's address, light for its own.
	Host string
	Kind Kind
	// Chain is the certificates from the trusted root to the site's for
	// a secure connection, and those the site sent, last first, for a
	// refused one.
	Chain []Link

	state  *tls.ConnectionState
	reason reason
}

// Link is a certificate of a chain, and what it is in it.
type Link struct {
	Certificate *x509.Certificate
	// Role is what it is: the root the system trusts, an intermediate,
	// the site's own.
	Role string
	// Sent is whether the site sent it.
	Sent bool
}

// The roles of the certificates between the root and the site, and of
// the site's.
const (
	Intermediate = "Intermediate"
	ThisSite     = "This site"
)

// Field is a line of what a certificate says: its name and value,
// whether the value is a run of hexadecimal, and whether it was cut.
type Field struct {
	Name, Value string
	Mono, Cut   bool
}

// Trust is who vouches for the roots a chain ends in: the system light
// runs on (runtime.GOOS), and Run, the authorities a test run trusts
// beside the system's (light drive --trust-ca).
type Trust struct {
	System string
	Run    []*x509.Certificate
}

// runRole is the role of a root trusted for a test run alone.
const runRole = "Trusted for this run (--trust-ca)"

// Of reads the connection of a page at address that came over state,
// or failed to load with err, under trust.
func Of(address string, state *tls.ConnectionState, err error, trust Trust) Report {
	r := Report{Host: "light", Kind: Own}
	at, parsed := url.Parse(address)
	if parsed != nil {
		return r
	}
	switch at.Scheme {
	case "http":
		r.Host, r.Kind = at.Hostname(), Plain
	case "https":
		r.Host, r.Kind = at.Hostname(), Unreached
	default:
		return r
	}
	var refused *tls.CertificateVerificationError
	switch {
	case errors.As(err, &refused):
		r.Kind = Refused
		r.Chain = sentChain(refused.UnverifiedCertificates)
		r.reason = reasonOf(refused.Err, r.Chain)
	case state != nil && len(state.VerifiedChains) > 0:
		r.Kind = Secure
		r.state = state
		r.Chain = verifiedChain(state, trust)
	}
	return r
}

// verifiedChain is the first chain state was verified by, root first.
func verifiedChain(state *tls.ConnectionState, trust Trust) []Link {
	verified := state.VerifiedChains[0]
	chain := make([]Link, len(verified))
	for i, c := range verified {
		role := Intermediate
		switch i {
		case 0:
			role = ThisSite
		case len(verified) - 1:
			role = rootRole(c, trust)
		}
		sent := slices.ContainsFunc(state.PeerCertificates, c.Equal)
		chain[len(verified)-1-i] = Link{Certificate: c, Role: role, Sent: sent}
	}
	return chain
}

// sentChain is the certificates a site sent, the last first.
func sentChain(sent []*x509.Certificate) []Link {
	chain := make([]Link, len(sent))
	for i, c := range sent {
		role := Intermediate
		switch {
		case selfSigned(c) && len(sent) == 1:
			role = "Self-signed"
		case i == 0:
			role = ThisSite
		case selfSigned(c):
			role = "Root"
		}
		chain[len(sent)-1-i] = Link{Certificate: c, Role: role, Sent: true}
	}
	return chain
}

// rootRole names who trusts root: the run, when it is one of its
// authorities, else the system.
func rootRole(root *x509.Certificate, trust Trust) string {
	if slices.ContainsFunc(trust.Run, root.Equal) {
		return runRole
	}
	return "Trusted by " + systemName(trust.System)
}

func systemName(system string) string {
	switch system {
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	default:
		return "the system"
	}
}

// selfSigned reports whether c is signed by its own key, a site's
// certificate that is no authority included.
func selfSigned(c *x509.Certificate) bool {
	if !slices.Equal(c.RawSubject, c.RawIssuer) {
		return false
	}
	return c.CheckSignature(c.SignatureAlgorithm, c.RawTBSCertificate, c.Signature) == nil
}

// Title is the panel's verdict on the connection.
func (r Report) Title() string {
	switch r.Kind {
	case Secure:
		return "Connection is secure"
	case Refused:
		return "Connection is not secure"
	case Plain:
		return "Connection is not encrypted"
	case Unreached:
		return "Not connected"
	case Own:
	}
	return "A page of light’s"
}

// Says is the sentence under the title.
func (r Report) Says() string {
	switch r.Kind {
	case Secure:
		return "What you send and receive is encrypted, and the certificate proves this page comes from " + r.Host + "."
	case Refused:
		return "The traffic is encrypted, but nothing proves who is at the other end: " +
			"anyone on the network could present this certificate."
	case Plain:
		return "What you send and receive here can be read and changed by anyone on the network."
	case Unreached:
		return "Nothing has come from " + r.Host + " yet."
	case Own:
	}
	return "It is made by light itself and comes from no network."
}

// Verdict is what the certificate is, after the word Certificate.
func (r Report) Verdict() string {
	if r.Kind == Refused {
		return "is not trusted"
	}
	return "is valid"
}

// Issued is the line of the certificate's row: to whom, by whom and
// until when it was issued, or what was wrong with it.
func (r Report) Issued() string {
	if len(r.Chain) == 0 {
		return ""
	}
	site := r.Chain[len(r.Chain)-1].Certificate
	to, by := nameOf(site), organisationOf(site.Issuer)
	switch r.reason.kind {
	case selfSignedReason:
		return "Self-signed: issued by " + to + " to itself"
	case unknownAuthority:
		return "Issued to " + to + " by " + by + ", an authority the system does not trust"
	case expired:
		return "Expired on " + day(site.NotAfter) + ": issued to " + to + " by " + by
	case notYetValid:
		return "Valid only from " + day(site.NotBefore) + ": issued to " + to + " by " + by
	case misnamed:
		return "Issued to " + to + ", not to " + r.Host
	case otherReason:
		return r.reason.text
	case noReason:
	}
	return "Issued to " + to + " by " + by + ", until " + day(site.NotAfter)
}

// Line is the connection's row: its version of TLS, its cipher and the
// key of the site's certificate.
func (r Report) Line() string {
	if r.Kind == Refused {
		return "Not loaded: the certificate was refused before the page"
	}
	if r.state == nil || len(r.Chain) == 0 {
		return ""
	}
	parts := []string{
		tls.VersionName(r.state.Version),
		cipherName(r.state.CipherSuite),
		keyOf(r.Chain[len(r.Chain)-1].Certificate),
	}
	return strings.Join(parts, " · ")
}

// Fields are what the certificate at index of the chain says, at now;
// all lists every other name it is valid for, rather than the first.
func (r Report) Fields(index int, now time.Time, all bool) []Field {
	link := r.Chain[index]
	c := link.Certificate
	fields := []Field{{Name: "Issued to", Value: nameOf(c)}}
	if org := c.Subject.Organization; len(org) > 0 {
		fields = append(fields, Field{Name: "Organisation", Value: withCountry(org[0], c.Subject.Country)})
	}
	if others := otherNames(c); len(others) > 0 {
		fields = append(fields, alsoValidFor(others, all))
	}
	issuer := withCountry(issuerName(c), c.Issuer.Country)
	if selfSigned(c) {
		issuer = nameOf(c) + " (itself)"
	}
	fields = append(fields, Field{Name: "Issued by", Value: issuer})
	if r.Kind == Refused && index == len(r.Chain)-1 {
		fields = append(fields, Field{Name: "Why refused", Value: r.reason.why})
	}
	switch {
	case link.Role == runRole && !link.Sent:
		fields = append(fields, Field{Name: "Trust", Value: "Added for this run by --trust-ca; not sent by the site"})
	case link.Role != Intermediate && link.Role != ThisSite && !link.Sent:
		fields = append(fields, Field{Name: "Trust", Value: "In the system’s trust store; not sent by the site"})
	}
	return append(fields,
		Field{Name: "Valid", Value: day(c.NotBefore) + " – " + day(c.NotAfter) + " · " + left(c.NotAfter, now)},
		Field{Name: "Key", Value: keyOf(c)},
		Field{Name: "Signature", Value: signatureName(c.SignatureAlgorithm)},
		Field{Name: "Serial", Value: colons(c.SerialNumber.Bytes()), Mono: true},
		Field{Name: "SHA-256", Value: link.Fingerprint(), Mono: true},
	)
}

// shownNames is how many other names are listed before they are cut.
const shownNames = 5

func alsoValidFor(names []string, all bool) Field {
	count := fmt.Sprintf("%d names: ", len(names))
	if len(names) == 1 {
		count = "1 name: "
	}
	if all || len(names) <= shownNames {
		return Field{Name: "Also valid for", Value: count + strings.Join(names, ", ")}
	}
	listed := strings.Join(names[:shownNames], ", ")
	return Field{Name: "Also valid for", Value: count + listed + " …", Cut: true}
}

// otherNames are the names and addresses c is valid for besides the one
// it is issued to.
func otherNames(c *x509.Certificate) []string {
	var names []string
	for _, name := range c.DNSNames {
		if name != nameOf(c) {
			names = append(names, name)
		}
	}
	for _, ip := range c.IPAddresses {
		names = append(names, ip.String())
	}
	return names
}

func withCountry(name string, country []string) string {
	if len(country) == 0 {
		return name
	}
	return name + " (" + country[0] + ")"
}

func day(t time.Time) string { return t.UTC().Format("2 Jan 2006") }

// left is how long until end from now, or since it passed, in days.
func left(end, now time.Time) string {
	if end.Before(now) {
		return "expired " + days(now.Sub(end)) + " ago"
	}
	return days(end.Sub(now)) + " left"
}

func days(d time.Duration) string {
	n := int(d.Hours() / 24)
	if n == 1 {
		return "1 day"
	}
	return fmt.Sprintf("%d days", n)
}
