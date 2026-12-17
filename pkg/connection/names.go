package connection

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"strings"
	"unicode"
)

// Name is what the certificate is called in the chain.
func (l Link) Name() string { return nameOf(l.Certificate) }

// Fingerprint is the SHA-256 of the certificate, in pairs of
// hexadecimal digits.
func (l Link) Fingerprint() string {
	sum := sha256.Sum256(l.Certificate.Raw)
	return colons(sum[:])
}

// PEM is the certificate as a .pem file holds it.
func (l Link) PEM() []byte {
	block := &pem.Block{Type: "CERTIFICATE", Bytes: l.Certificate.Raw}
	return pem.EncodeToMemory(block)
}

// FileName is the name the certificate is saved under: its own, without
// a wildcard.
func (l Link) FileName() string {
	name := strings.TrimPrefix(l.Name(), "*.")
	name = strings.NewReplacer("/", "-", "\\", "-", ":", "-", "*", "-").Replace(name)
	return name + ".pem"
}

// nameOf is what c is issued to: its common name, an authority's after
// its organisation when the name lacks it, else its first name, else its
// organisation.
func nameOf(c *x509.Certificate) string {
	switch {
	case c.IsCA && c.Subject.CommonName != "":
		return authorityName(c.Subject)
	case c.Subject.CommonName != "":
		return c.Subject.CommonName
	case len(c.DNSNames) > 0:
		return c.DNSNames[0]
	case len(c.Subject.Organization) > 0:
		return c.Subject.Organization[0]
	}
	return c.Subject.String()
}

// issuerName is what issued c is called: its common name, with its
// organisation, else its organisation.
func issuerName(c *x509.Certificate) string {
	if c.Issuer.CommonName != "" {
		return authorityName(c.Issuer)
	}
	return organisationOf(c.Issuer)
}

// authorityName is an authority's common name after its organisation,
// when the name holds neither the organisation's first word nor its
// initials: Let’s Encrypt YE1, but ISRG Root X2 and DigiCert Global
// Root G2.
func authorityName(n pkix.Name) string {
	if len(n.Organization) == 0 || len(strings.Fields(n.Organization[0])) == 0 {
		return n.CommonName
	}
	organisation := n.Organization[0]
	first := strings.Fields(organisation)[0]
	letters := initials(organisation)
	if strings.Contains(n.CommonName, first) || len(letters) > 1 && strings.Contains(n.CommonName, letters) {
		return n.CommonName
	}
	return organisation + " " + n.CommonName
}

// initials are the first letters of the words of name, in capitals.
func initials(name string) string {
	var letters strings.Builder
	for _, word := range strings.Fields(name) {
		first := []rune(word)[0]
		letters.WriteRune(unicode.ToUpper(first))
	}
	return letters.String()
}

// organisationOf is the organisation of a name, else its common name.
func organisationOf(n pkix.Name) string {
	if len(n.Organization) > 0 {
		return n.Organization[0]
	}
	if n.CommonName != "" {
		return n.CommonName
	}
	return n.String()
}

// keyOf names the kind and size of c's public key: ECDSA P-256, RSA
// 2048, Ed25519.
func keyOf(c *x509.Certificate) string {
	switch key := c.PublicKey.(type) {
	case *ecdsa.PublicKey:
		return "ECDSA " + key.Curve.Params().Name
	case *rsa.PublicKey:
		return fmt.Sprintf("RSA %d", key.N.BitLen())
	case ed25519.PublicKey:
		return "Ed25519"
	}
	return c.PublicKeyAlgorithm.String()
}

// signatureName names how a certificate is signed, as people read it:
// ECDSA with SHA-384, RSA with SHA-256.
func signatureName(a x509.SignatureAlgorithm) string {
	parts := strings.Split(a.String(), "-")
	if len(parts) != 2 {
		return a.String()
	}
	hash, scheme := parts[0], parts[1]
	if strings.HasPrefix(scheme, "SHA") {
		hash, scheme = scheme, hash
	}
	scheme = strings.Replace(scheme, "RSAPSS", "RSA-PSS", 1)
	return scheme + " with " + strings.Replace(hash, "SHA", "SHA-", 1)
}

// cipherName names the cipher of a suite, without its key exchange and
// its hash: AES-128-GCM, ChaCha20-Poly1305.
func cipherName(suite uint16) string {
	name := tls.CipherSuiteName(suite)
	if _, after, found := strings.Cut(name, "_WITH_"); found {
		name = after
	} else {
		name = strings.TrimPrefix(name, "TLS_")
	}
	for _, hash := range []string{"_SHA256", "_SHA384", "_SHA"} {
		name = strings.TrimSuffix(name, hash)
	}
	name = strings.ReplaceAll(name, "_", "-")
	return strings.Replace(name, "CHACHA20-POLY1305", "ChaCha20-Poly1305", 1)
}

// colons writes b in pairs of hexadecimal digits, as certificates are
// read: 05:8C:52.
func colons(b []byte) string {
	if len(b) == 0 {
		return "00"
	}
	pairs := make([]string, len(b))
	for i, v := range b {
		pairs[i] = fmt.Sprintf("%02X", v)
	}
	return strings.Join(pairs, ":")
}
