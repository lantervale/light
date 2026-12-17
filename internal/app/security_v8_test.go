//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the panel is checked against the window's clipboard and the downloads

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/pkg/testnet"
	"github.com/lantervale/light/pkg/webdriver"
)

// signed is a certificate made for a test, with its key.
type signed struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

// sign makes a certificate from template, signed by parent, by itself
// when parent is nil.
func sign(t *testing.T, template *x509.Certificate, parent *signed) *signed {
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
	return &signed{cert: cert, key: key}
}

func testAuthority(serial int64, name string) *x509.Certificate {
	return &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject: pkix.Name{
			CommonName:   name,
			Organization: []string{"Lantervale Test"},
			Country:      []string{"FR"},
		},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(240 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
}

func testSite(serial int64, names ...string) *x509.Certificate {
	return &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{CommonName: names[0]},
		DNSNames:     names,
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(240 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
}

// serveTLS serves a page over https with the chain sent, the site's
// certificate first, and says at which port of this machine.
func serveTLS(t *testing.T, title string, sent ...*signed) string {
	t.Helper()
	chain := make([][]byte, len(sent))
	for i, s := range sent {
		chain[i] = s.cert.Raw
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, "<title>"+title+"</title><p id=text>"+title)
	}))
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.TLS = &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{{Certificate: chain, PrivateKey: sent[0].key}},
	}
	srv.StartTLS()
	t.Cleanup(srv.Close)
	_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return port
}

// secureSites are site.test, whose chain the test's own root signed
// through an intermediate, and self.test, whose certificate signed
// itself, each served on this machine; the transport trusts the root.
type secureSites struct {
	transport           http.RoundTripper
	caFile              string
	root, middle, leaf  *signed
	self                *signed
	trusted, selfSigned string
}

func secureWeb(t *testing.T) *secureSites {
	t.Helper()
	s := &secureSites{}
	s.root = sign(t, testAuthority(1, "Lantervale Test Root"), nil)
	s.middle = sign(t, testAuthority(2, "Lantervale Test CA 1"), s.root)
	s.leaf = sign(t, testSite(0x0c52, "site.test", "www.site.test"), s.middle)
	s.self = sign(t, testSite(7, "self.test"), nil)
	trustedPort := serveTLS(t, "Secure", s.leaf, s.middle)
	selfPort := serveTLS(t, "Self", s.self)
	caFile := filepath.Join(t.TempDir(), "root.pem")
	rootPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.root.cert.Raw})
	if err := os.WriteFile(caFile, rootPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	hosts, err := testnet.ParseHosts(map[string]string{
		"site.test": "127.0.0.1:" + trustedPort,
		"self.test": "127.0.0.1:" + selfPort,
	})
	if err != nil {
		t.Fatal(err)
	}
	transport, err := testnet.Transport(hosts, caFile)
	if err != nil {
		t.Fatal(err)
	}
	s.transport, s.caFile = transport, caFile
	s.trusted, s.selfSigned = "https://site.test/", "https://self.test/"
	return s
}

func colonHex(b []byte) string {
	pairs := make([]string, len(b))
	for i, v := range b {
		pairs[i] = fmt.Sprintf("%02X", v)
	}
	return strings.Join(pairs, ":")
}

func sha256Of(c *x509.Certificate) string {
	sum := sha256.Sum256(c.Raw)
	return colonHex(sum[:])
}

// trustedBy is the role of a root the system trusts, on this machine.
func trustedBy() string {
	switch runtime.GOOS {
	case "darwin":
		return "Trusted by macOS"
	case "windows":
		return "Trusted by Windows"
	}
	return "Trusted by the system"
}

// chromeTexts are the texts of the elements of light's window selector
// finds, in order.
func (d *driven) chromeTexts(selector string) []string {
	d.t.Helper()
	var found []map[string]string
	_ = json.Unmarshal([]byte(d.ok("POST", "/{s}/elements", `{"using":"css selector","value":`+literal(selector)+`}`)),
		&found)
	texts := make([]string, len(found))
	for i, f := range found {
		texts[i] = d.text("/{s}/element/" + f[webdriver.ElementKey] + "/text")
	}
	return texts
}

// fields are the lines the certificate view shows, "name: value" each.
func (d *driven) fields() []string {
	d.t.Helper()
	cells := d.chromeTexts("#security-fields > div")
	var lines []string
	for i := 0; i+1 < len(cells); i += 2 {
		lines = append(lines, cells[i]+": "+cells[i+1])
	}
	return lines
}

// panelShown reports whether the panel is open, as its class says.
func (d *driven) panelShown() bool {
	return d.doc.ByID("security").HasClass("shown")
}

// pressEscape presses and lets go of Escape through the window's input.
func (d *driven) pressEscape() {
	d.t.Helper()
	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"key","id":"keys","actions":[`+
		`{"type":"keyDown","value":"\uE00C"},{"type":"keyUp","value":"\uE00C"}]}]}`)
	d.ok("DELETE", "/{s}/actions", "")
	d.world.RunFrames(2)
}

// openOver opens address over WebDriver, a page that fails to load
// included, and goes to light's own window.
func (d *driven) openOver(address string) {
	d.t.Helper()
	d.ok("POST", "/{s}/light/context", `{"context":"content"}`)
	d.ask("POST", "/{s}/url", `{"url":`+literal(address)+`}`)
	d.world.RunFrames(2)
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
}

func TestTheShieldOpensTheConnectionOfASecurePageAndItsCertificate(t *testing.T) {
	web := secureWeb(t)
	runRoots, err := testnet.Authorities(web.caFile)
	if err != nil {
		t.Fatal(err)
	}
	d := driveWith(t, Options{Downloads: t.TempDir(), Transport: web.transport, RunRoots: runRoots})
	d.begin("{}")
	d.openOver(web.trusted)

	if label := d.text("/{s}/element/" + d.find("#shield") + "/attribute/aria-label"); label != "Connection is secure" {
		t.Errorf("the shield says %q", label)
	}
	d.clickOn("#shield")
	if !d.panelShown() {
		t.Fatal("a click on the shield leaves the panel closed")
	}
	for selector, want := range map[string]string{
		"#security-host":  "site.test",
		"#security-title": "Connection is secure",
		"#security-says": "What you send and receive is encrypted, and the certificate proves this page comes " +
			"from site.test.",
		"#security-verdict": "is valid",
		"#security-issued": "Issued to site.test by Lantervale Test, until " +
			web.leaf.cert.NotAfter.UTC().Format("2 Jan 2006"),
		"#security-stored": "Nothing stored for this site",
	} {
		if got := d.shownText(selector); got != want {
			t.Errorf("%s says %q, want %q", selector, got, want)
		}
	}
	if line := d.shownText("#security-line"); !strings.HasPrefix(line, "TLS 1.3 · ") ||
		!strings.HasSuffix(line, " · ECDSA P-256") {
		t.Errorf("the connection is %q", line)
	}

	d.clickOn("#security-certificate")
	names := d.chromeTexts("#security-chain .name")
	roles := d.chromeTexts("#security-chain .role")
	wantNames := []string{"Lantervale Test Root", "Lantervale Test CA 1", "site.test"}
	wantRoles := []string{"Trusted for this run (--trust-ca)", "Intermediate", "This site"}
	if !slices.Equal(names, wantNames) || !slices.Equal(roles, wantRoles) {
		t.Errorf("the chain is %q as %q, want %q as %q", names, roles, wantNames, wantRoles)
	}
	if got := d.shownText("#security-chain .chosen .name"); got != "site.test" {
		t.Errorf("the certificate first shown is %q, want the site's", got)
	}
	wantFields := []string{
		"Issued to: site.test",
		"Also valid for: 1 name: www.site.test",
		"Issued by: Lantervale Test CA 1 (FR)",
	}
	fields := d.fields()
	if len(fields) < 8 || !slices.Equal(fields[:3], wantFields) || fields[len(fields)-2] != "Serial: 0C:52" ||
		fields[len(fields)-1] != "SHA-256: "+sha256Of(web.leaf.cert) {
		t.Errorf("the site's fields are %q", fields)
	}

	d.clickOn("#security-copy")
	if copied := d.win.Clipboard(); copied != sha256Of(web.leaf.cert) {
		t.Errorf("Copy SHA-256 fingerprint put %q", copied)
	}

	d.clickOn("#security-chain .link")
	root := d.fields()
	if !slices.Contains(root, "Trust: Added for this run by --trust-ca; not sent by the site") ||
		!slices.Contains(root, "SHA-256: "+sha256Of(web.root.cert)) {
		t.Errorf("the root's fields are %q", root)
	}
	d.clickOn("#security-copy")
	if copied := d.win.Clipboard(); copied != sha256Of(web.root.cert) {
		t.Errorf("Copy SHA-256 fingerprint of the root put %q", copied)
	}

	d.clickOn("#security-back")
	if got := d.shownText("#security-title"); got != "Connection is secure" {
		t.Errorf("back shows %q", got)
	}
	d.clean()
}

func TestARootTheSystemTrustsIsNamedForTheSystem(t *testing.T) {
	web := secureWeb(t)
	d := driveWith(t, Options{Downloads: t.TempDir(), Transport: web.transport})
	d.begin("{}")
	d.openOver(web.trusted)
	d.clickOn("#shield")
	d.clickOn("#security-certificate")

	roles := d.chromeTexts("#security-chain .role")

	if len(roles) == 0 || roles[0] != trustedBy() {
		t.Errorf("the chain's roles are %q, want the root %q", roles, trustedBy())
	}
	d.clean()
}

func TestTheShieldsPanelClosesByAClickOnTheShieldEscapeOrAClickElsewhere(t *testing.T) {
	web := secureWeb(t)
	d := driveWith(t, Options{Downloads: t.TempDir(), Transport: web.transport})
	d.begin("{}")
	d.openOver(web.trusted)
	for _, c := range []struct {
		how   string
		close func()
	}{
		{"a click on the shield", func() { d.clickOn("#shield") }},
		{"Escape", d.pressEscape},
		{"a click elsewhere", func() { d.clickOn("#address") }},
		{"a click elsewhere from the certificate view", func() {
			d.clickOn("#security-certificate")
			d.clickOn("#tab-0")
		}},
	} {
		d.clickOn("#shield")
		if !d.panelShown() {
			t.Fatalf("before %s, the shield opens no panel", c.how)
		}
		c.close()
		if d.panelShown() {
			t.Errorf("%s leaves the panel open", c.how)
		}
	}
	d.clickOn("#shield")
	d.clickOn("#security-certificate")
	d.clickOn("#shield")
	d.clickOn("#shield")
	if got := d.shownText("#security-title"); got != "Connection is secure" {
		t.Errorf("the panel opens again on %q, want its summary", got)
	}
	d.clean()
}

func TestASelfSignedSiteIsRefusedWithARedShieldThatSaysWhy(t *testing.T) {
	web := secureWeb(t)
	d := driveWith(t, Options{Downloads: t.TempDir(), Transport: web.transport})
	d.begin("{}")
	d.openOver(web.selfSigned)

	label := d.text("/{s}/element/" + d.find("#shield") + "/attribute/aria-label")
	if label != "Connection is not secure" {
		t.Errorf("the shield says %q", label)
	}
	if !d.doc.ByID("field").HasClass("unsafe") {
		t.Error("the address field is not marked unsafe")
	}
	d.clickOn("#shield")
	for selector, want := range map[string]string{
		"#security-title":   "Connection is not secure",
		"#security-verdict": "is not trusted",
		"#security-issued":  "Self-signed: issued by self.test to itself",
		"#security-line":    "Not loaded: the certificate was refused before the page",
	} {
		if got := d.shownText(selector); got != want {
			t.Errorf("%s says %q, want %q", selector, got, want)
		}
	}
	d.clickOn("#security-certificate")
	if roles := d.chromeTexts("#security-chain .role"); !slices.Equal(roles, []string{"Self-signed"}) {
		t.Errorf("the chain's roles are %q", roles)
	}
	fields := d.fields()
	want := []string{
		"Issued to: self.test",
		"Issued by: self.test (itself)",
		"Why refused: No authority in the system’s trust store signed it",
	}
	if len(fields) < 3 || !slices.Equal(fields[:3], want) {
		t.Errorf("the fields are %q", fields)
	}
	d.clean()
}

func TestACertificateIsSavedAsPEM(t *testing.T) {
	web := secureWeb(t)
	d := driveWith(t, Options{Downloads: t.TempDir(), Transport: web.transport})
	d.system = "linux"
	d.begin("{}")
	d.openOver(web.trusted)
	d.clickOn("#shield")
	d.clickOn("#security-certificate")

	d.clickOn("#security-save")
	d.settled()

	block, _ := pem.Decode([]byte(d.downloaded("site.test.pem")))
	if block == nil || !slices.Equal(block.Bytes, web.leaf.cert.Raw) {
		t.Errorf("site.test.pem holds %q", d.downloaded("site.test.pem"))
	}
	d.clean()
}

func TestAPlainPageAndLightsOwnSayWhatTheyAreWithoutACertificate(t *testing.T) {
	srv, _ := crypt(t)
	d := drive(t)
	d.begin("{}")
	for _, c := range []struct{ address, title string }{
		{srv.URL + "/", "Connection is not encrypted"},
		{"light://settings", "A page of light’s"},
	} {
		d.openOver(c.address)
		d.clickOn("#shield")
		if got := d.shownText("#security-title"); got != c.title {
			t.Errorf("%s: the panel says %q, want %q", c.address, got, c.title)
		}
		if rows := d.chromeTexts("#security-certificate"); len(rows) != 0 {
			t.Errorf("%s: the panel has a certificate row", c.address)
		}
		d.pressEscape()
	}
	d.clean()
}

func TestTheSitesDataRowCountsWhatItKeepsAndOpensTheStorageTab(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(keepingSite(t) + "/")
	d.until("the page kept its database", func() bool { return d.text("/{s}/title") == "Kept" })
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	d.clickOn("#shield")

	if got := d.shownText("#security-stored"); got != "1 cookie and 3 local storage keys · Developer tools › Storage" {
		t.Errorf("the site's data is %q", got)
	}
	d.clickOn("#security-storage")

	if tools := d.session().tools; !tools.Open || tools.Tab != devtools.StorageTab || d.panelShown() {
		t.Errorf("the row leaves the tools open %v on %q, the panel shown %v", tools.Open, tools.Tab, d.panelShown())
	}
	d.clean()
}
