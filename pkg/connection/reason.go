package connection

import (
	"crypto/x509"
	"errors"
	"strings"
)

// reasonKind is what was wrong with a certificate refused.
type reasonKind int

const (
	noReason reasonKind = iota
	selfSignedReason
	unknownAuthority
	expired
	notYetValid
	misnamed
	otherReason
)

// reason is why a certificate was refused: its kind, the sentence that
// says so, and for another reason the verifier's own words.
type reason struct {
	kind      reasonKind
	why, text string
}

const untrusted = "No authority in the system’s trust store signed it"

// reasonOf reads the verifier's err on the chain the site sent. Go's
// verifier says a certificate not yet valid is expired, its detail
// telling the two apart.
func reasonOf(err error, chain []Link) reason {
	var (
		unknown  x509.UnknownAuthorityError
		invalid  x509.CertificateInvalidError
		hostname x509.HostnameError
	)
	site := chain[len(chain)-1].Certificate
	switch {
	case errors.As(err, &unknown) && len(chain) == 1 && selfSigned(site):
		return reason{kind: selfSignedReason, why: untrusted}
	case errors.As(err, &unknown):
		return reason{kind: unknownAuthority, why: untrusted}
	case errors.As(err, &invalid) && invalid.Reason == x509.Expired && strings.Contains(invalid.Detail, " is before "):
		return reason{kind: notYetValid, why: "It is valid only from " + day(site.NotBefore)}
	case errors.As(err, &invalid) && invalid.Reason == x509.Expired:
		return reason{kind: expired, why: "It expired on " + day(site.NotAfter)}
	case errors.As(err, &hostname):
		return reason{kind: misnamed, why: "It is not for " + hostname.Host}
	}
	return reason{kind: otherReason, why: err.Error(), text: err.Error()}
}
