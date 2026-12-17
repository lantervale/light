package connection_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/pkg/connection"
)

// now is when the tests read their certificates: 76 days before the
// site's expires.
var now = time.Date(2026, time.December, 17, 0, 0, 0, 0, time.UTC) //nolint:gochecknoglobals // a constant time

// made is a certificate of the tests with its key.
type made struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

// issue makes a certificate from template, signed by parent, by itself
// when parent is nil.
func issue(t *testing.T, template *x509.Certificate, parent *made) *made {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, signerKey := template, key
	if parent != nil {
		signer, signerKey = parent.cert, parent.key
	}
	der, err := x509.CreateCertificate(rand.Reader, template, signer, &key.PublicKey, signerKey)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &made{cert: cert, key: key}
}

func authority(serial int64, name string) *x509.Certificate {
	return &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject: pkix.Name{
			CommonName:   name,
			Organization: []string{"Lantervale Test"},
			Country:      []string{"FR"},
		},
		NotBefore:             time.Date(2026, time.May, 13, 0, 0, 0, 0, time.UTC),
		NotAfter:              time.Date(2032, time.September, 2, 0, 0, 0, 0, time.UTC),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
}

func site(names ...string) *x509.Certificate {
	return &x509.Certificate{
		SerialNumber: big.NewInt(0x058c5217),
		Subject:      pkix.Name{CommonName: names[0]},
		DNSNames:     names,
		NotBefore:    time.Date(2026, time.December, 3, 0, 0, 0, 0, time.UTC),
		NotAfter:     time.Date(2027, time.March, 3, 0, 0, 0, 0, time.UTC),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
}

// chain is a root, an intermediate it signed and a site's certificate
// the intermediate signed, for names.
func chain(t *testing.T, names ...string) (*made, *made, *made) {
	t.Helper()
	root := issue(t, authority(1, "Lantervale Test Root"), nil)
	intermediate := issue(t, authority(2, "Lantervale Test CA 1"), root)
	leaf := issue(t, site(names...), intermediate)
	return root, intermediate, leaf
}

// secure is the connection a site's certificate came over, verified up
// to root, which the site did not send.
func secure(root, intermediate, leaf *made) *tls.ConnectionState {
	return &tls.ConnectionState{
		Version:          tls.VersionTLS13,
		CipherSuite:      tls.TLS_AES_128_GCM_SHA256,
		PeerCertificates: []*x509.Certificate{leaf.cert, intermediate.cert},
		VerifiedChains:   [][]*x509.Certificate{{leaf.cert, intermediate.cert, root.cert}},
	}
}

func fingerprint(c *x509.Certificate) string {
	sum := sha256.Sum256(c.Raw)
	return colons(sum[:])
}

func colons(b []byte) string {
	pairs := make([]string, len(b))
	for i, v := range b {
		pairs[i] = fmt.Sprintf("%02X", v)
	}
	return strings.Join(pairs, ":")
}

// shown is a field list as "name: value" lines.
func shown(fields []connection.Field) []string {
	lines := make([]string, len(fields))
	for i, f := range fields {
		lines[i] = f.Name + ": " + f.Value
	}
	return lines
}

func roles(chain []connection.Link) []string {
	named := make([]string, len(chain))
	for i, l := range chain {
		named[i] = l.Name() + " / " + l.Role
	}
	return named
}

func TestASecureConnectionIsToldFromItsVerifiedChainRootFirst(t *testing.T) {
	root, intermediate, leaf := chain(t, "site.test", "www.site.test", "cdn.site.test")

	mac := connection.Trust{System: "darwin"}
	r := connection.Of("https://site.test/wiki/Canada", secure(root, intermediate, leaf), nil, mac)

	for _, c := range []struct{ what, got, want string }{
		{"host", r.Host, "site.test"},
		{"title", r.Title(), "Connection is secure"},
		{"sentence", r.Says(), "What you send and receive is encrypted, and the certificate proves this page " +
			"comes from site.test."},
		{"verdict", r.Verdict(), "is valid"},
		{"certificate line", r.Issued(), "Issued to site.test by Lantervale Test, until 3 Mar 2027"},
		{"connection line", r.Line(), "TLS 1.3 · AES-128-GCM · ECDSA P-256"},
	} {
		if c.got != c.want {
			t.Errorf("the %s is %q, want %q", c.what, c.got, c.want)
		}
	}
	want := []string{
		"Lantervale Test Root / Trusted by macOS",
		"Lantervale Test CA 1 / Intermediate",
		"site.test / This site",
	}
	if got := roles(r.Chain); !slices.Equal(got, want) {
		t.Errorf("the chain is %q, want %q", got, want)
	}
}

func TestTheSitesCertificateShowsEachOfItsFields(t *testing.T) {
	root, intermediate, leaf := chain(t, "site.test", "www.site.test", "cdn.site.test")
	r := connection.Of("https://site.test/", secure(root, intermediate, leaf), nil, connection.Trust{System: "darwin"})

	got := shown(r.Fields(len(r.Chain)-1, now, false))

	want := []string{
		"Issued to: site.test",
		"Also valid for: 2 names: www.site.test, cdn.site.test",
		"Issued by: Lantervale Test CA 1 (FR)",
		"Valid: 3 Dec 2026 – 3 Mar 2027 · 76 days left",
		"Key: ECDSA P-256",
		"Signature: ECDSA with SHA-256",
		"Serial: 05:8C:52:17",
		"SHA-256: " + fingerprint(leaf.cert),
	}
	if !slices.Equal(got, want) {
		t.Errorf("the site's fields are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestARootTrustedForTheRunAloneSaysSoAndNotTheSystem(t *testing.T) {
	root, intermediate, leaf := chain(t, "site.test")
	trust := connection.Trust{System: "darwin", Run: []*x509.Certificate{root.cert}}
	r := connection.Of("https://site.test/", secure(root, intermediate, leaf), nil, trust)

	got := shown(r.Fields(0, now, false))

	if r.Chain[0].Role != "Trusted for this run (--trust-ca)" {
		t.Errorf("the root's role is %q", r.Chain[0].Role)
	}
	if !slices.Contains(got, "Trust: Added for this run by --trust-ca; not sent by the site") {
		t.Errorf("the root's fields are %q", got)
	}
}

func TestTheRootSaysTheSystemTrustsItAndTheSiteDidNotSendIt(t *testing.T) {
	root, intermediate, leaf := chain(t, "site.test")
	r := connection.Of("https://site.test/", secure(root, intermediate, leaf), nil, connection.Trust{System: "windows"})

	got := shown(r.Fields(0, now, false))

	if r.Chain[0].Role != "Trusted by Windows" {
		t.Errorf("the root's role is %q", r.Chain[0].Role)
	}
	if !slices.Contains(got, "Organisation: Lantervale Test (FR)") ||
		!slices.Contains(got, "Trust: In the system’s trust store; not sent by the site") {
		t.Errorf("the root's fields are %q", got)
	}
	if intermediates := shown(r.Fields(1, now, false)); slices.ContainsFunc(intermediates, func(f string) bool {
		return strings.HasPrefix(f, "Trust:")
	}) {
		t.Errorf("an intermediate the site sent says %q", intermediates)
	}
}

func TestManyOtherNamesAreCutUntilAllAreAskedFor(t *testing.T) {
	names := []string{"site.test", "a.test", "b.test", "c.test", "d.test", "e.test", "f.test", "g.test"}
	root, intermediate, leaf := chain(t, names...)
	r := connection.Of("https://site.test/", secure(root, intermediate, leaf), nil, connection.Trust{System: "darwin"})

	cut := r.Fields(2, now, false)[1]
	whole := r.Fields(2, now, true)[1]

	if cut.Value != "7 names: a.test, b.test, c.test, d.test, e.test …" || !cut.Cut {
		t.Errorf("the other names are %q, cut %v", cut.Value, cut.Cut)
	}
	if whole.Value != "7 names: a.test, b.test, c.test, d.test, e.test, f.test, g.test" || whole.Cut {
		t.Errorf("all the other names are %q, cut %v", whole.Value, whole.Cut)
	}
}

func TestASelfSignedCertificateIsRefusedAndSaysWhy(t *testing.T) {
	self := issue(t, site("self.test"), nil)
	refused := &tls.CertificateVerificationError{
		UnverifiedCertificates: []*x509.Certificate{self.cert},
		Err:                    x509.UnknownAuthorityError{Cert: self.cert},
	}

	r := connection.Of("https://self.test/", nil, fmt.Errorf("get: %w", refused), connection.Trust{System: "darwin"})

	for _, c := range []struct{ what, got, want string }{
		{"title", r.Title(), "Connection is not secure"},
		{"sentence", r.Says(), "The traffic is encrypted, but nothing proves who is at the other end: anyone " +
			"on the network could present this certificate."},
		{"verdict", r.Verdict(), "is not trusted"},
		{"certificate line", r.Issued(), "Self-signed: issued by self.test to itself"},
		{"connection line", r.Line(), "Not loaded: the certificate was refused before the page"},
	} {
		if c.got != c.want {
			t.Errorf("the %s is %q, want %q", c.what, c.got, c.want)
		}
	}
	if got := roles(r.Chain); !slices.Equal(got, []string{"self.test / Self-signed"}) {
		t.Errorf("the chain is %q", got)
	}
	fields := shown(r.Fields(0, now, false))
	want := []string{
		"Issued to: self.test",
		"Issued by: self.test (itself)",
		"Why refused: No authority in the system’s trust store signed it",
	}
	if !slices.Equal(fields[:3], want) {
		t.Errorf("the fields begin %q, want %q", fields[:3], want)
	}
}

func TestAnExpiredOrMisnamedCertificateSaysSo(t *testing.T) {
	_, intermediate, leaf := chain(t, "site.test")
	sent := []*x509.Certificate{leaf.cert, intermediate.cert}
	later := time.Date(2027, time.March, 8, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		err             error
		line, why, role string
	}{
		{
			x509.CertificateInvalidError{Cert: leaf.cert, Reason: x509.Expired},
			"Expired on 3 Mar 2027: issued to site.test by Lantervale Test", "It expired on 3 Mar 2027",
			"Intermediate",
		},
		{
			x509.HostnameError{Certificate: leaf.cert, Host: "other.test"},
			"Issued to site.test, not to other.test", "It is not for other.test",
			"Intermediate",
		},
	} {
		refused := &tls.CertificateVerificationError{UnverifiedCertificates: sent, Err: c.err}
		r := connection.Of("https://other.test/", nil, refused, connection.Trust{System: "darwin"})

		if got := r.Issued(); got != c.line {
			t.Errorf("%v: the certificate line is %q, want %q", c.err, got, c.line)
		}
		if why := r.Fields(1, later, false)[2]; why.Value != c.why {
			t.Errorf("%v: the reason is %q, want %q", c.err, why.Value, c.why)
		}
		if got := roles(r.Chain); !slices.Equal(got, []string{"Lantervale Test CA 1 / " + c.role, "site.test / This site"}) {
			t.Errorf("%v: the chain is %q", c.err, got)
		}
	}
}

func TestAnExpiredCertificateCountsTheDaysSince(t *testing.T) {
	_, intermediate, leaf := chain(t, "site.test")
	mac := connection.Trust{System: "darwin"}
	r := connection.Of("https://site.test/", secure(intermediate, intermediate, leaf), nil, mac)

	valid := r.Fields(2, time.Date(2027, time.March, 8, 0, 0, 0, 0, time.UTC), false)[2]

	if valid.Value != "3 Dec 2026 – 3 Mar 2027 · expired 5 days ago" {
		t.Errorf("the validity is %q", valid.Value)
	}
}

func TestAPlainOwnOrUnreachedPageHasNoCertificate(t *testing.T) {
	for _, c := range []struct{ address, title, says string }{
		{"http://plain.test/", "Connection is not encrypted",
			"What you send and receive here can be read and changed by anyone on the network."},
		{"light://settings", "A page of light’s", "It is made by light itself and comes from no network."},
		{"https://far.test/", "Not connected", "Nothing has come from far.test yet."},
	} {
		r := connection.Of(c.address, nil, nil, connection.Trust{System: "darwin"})

		if r.Title() != c.title || r.Says() != c.says || len(r.Chain) != 0 {
			t.Errorf("%s says %q, %q, with %d certificates", c.address, r.Title(), r.Says(), len(r.Chain))
		}
	}
}

func TestACertificateIsSavedAsPEMUnderItsName(t *testing.T) {
	_, _, leaf := chain(t, "*.site.test", "site.test")
	r := connection.Of("https://site.test/", secure(leaf, leaf, leaf), nil, connection.Trust{System: "darwin"})
	link := r.Chain[len(r.Chain)-1]

	block, _ := pem.Decode(link.PEM())

	if block == nil || block.Type != "CERTIFICATE" || !slices.Equal(block.Bytes, leaf.cert.Raw) {
		t.Errorf("the PEM is %q", link.PEM())
	}
	if link.FileName() != "site.test.pem" {
		t.Errorf("it is saved as %q", link.FileName())
	}
	if link.Fingerprint() != fingerprint(leaf.cert) {
		t.Errorf("the fingerprint is %q", link.Fingerprint())
	}
}

func TestAnAuthorityWhoseNameLacksItsOrganisationIsNamedWithIt(t *testing.T) {
	short := authority(2, "YE1")
	short.Subject.Organization = []string{"Let’s Encrypt"}
	short.Subject.Country = []string{"US"}
	root := issue(t, authority(1, "Lantervale Test Root"), nil)
	intermediate := issue(t, short, root)
	leaf := issue(t, site("site.test"), intermediate)
	r := connection.Of("https://site.test/", secure(root, intermediate, leaf), nil, connection.Trust{System: "darwin"})

	issuedBy := r.Fields(2, now, false)[1]

	if got := r.Chain[1].Name(); got != "Let’s Encrypt YE1" {
		t.Errorf("the intermediate is named %q", got)
	}
	if issuedBy.Value != "Let’s Encrypt YE1 (US)" {
		t.Errorf("the site's certificate is issued by %q", issuedBy.Value)
	}
	if got := r.Chain[2].Name(); got != "site.test" {
		t.Errorf("the site's certificate is named %q", got)
	}
}

func TestAnAuthorityNamedByItsOrganisationsInitialsKeepsItsName(t *testing.T) {
	x2 := authority(1, "ISRG Root X2")
	x2.Subject.Organization = []string{"Internet Security Research Group"}
	root := issue(t, x2, nil)
	r := connection.Of("https://site.test/", secure(root, root, root), nil, connection.Trust{System: "darwin"})

	if got := r.Chain[0].Name(); got != "ISRG Root X2" {
		t.Errorf("the root is named %q", got)
	}
}

func TestAnAuthorityNamedByItsOrganisationsFirstWordKeepsItsName(t *testing.T) {
	g2 := authority(1, "DigiCert Global Root G2")
	g2.Subject.Organization = []string{"DigiCert Inc"}
	root := issue(t, g2, nil)
	r := connection.Of("https://site.test/", secure(root, root, root), nil, connection.Trust{System: "darwin"})

	if got := r.Chain[0].Name(); got != "DigiCert Global Root G2" {
		t.Errorf("the root is named %q", got)
	}
}

func TestTheInitialOfAOneWordOrganisationNamesNothing(t *testing.T) {
	ye := authority(1, "Intermediate YE")
	ye.Subject.Organization = []string{"ISRG"}
	root := issue(t, ye, nil)
	r := connection.Of("https://site.test/", secure(root, root, root), nil, connection.Trust{System: "darwin"})

	if got := r.Chain[0].Name(); got != "ISRG Intermediate YE" {
		t.Errorf("the authority is named %q", got)
	}
}
