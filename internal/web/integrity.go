package web

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/fetch"
)

var errIntegrity = errors.New("its content matches none of the hashes its integrity asks for")

// errUnchecked is why what another origin has is not taken when it does not share it: a page may not
// learn by a hash what it may not read.
var errUnchecked = errors.New("its integrity cannot be checked: what another origin has needs a crossorigin " +
	"attribute, and that origin's leave")

// digests are the hashes an integrity may name, the strongest last.
var digests = []struct { //nolint:gochecknoglobals // the table of the standard
	names []string
	of    func(data []byte) []byte
}{
	{names: []string{"sha256", "sha-256"}, of: func(data []byte) []byte { sum := sha256.Sum256(data); return sum[:] }},
	{names: []string{"sha384", "sha-384"}, of: func(data []byte) []byte { sum := sha512.Sum384(data); return sum[:] }},
	{names: []string{"sha512", "sha-512"}, of: func(data []byte) []byte { sum := sha512.Sum512(data); return sum[:] }},
}

// hashes are those of the strongest kind an integrity names, "sha384-…" among spaces, and how data is
// held to them; none when it names none. What is not written as a hash asks for nothing, as in Chrome.
func hashes(integrity string) ([]string, func([]byte) []byte) {
	tokens := strings.Fields(integrity)
	for i := len(digests) - 1; i >= 0; i-- {
		var wanted []string
		for _, token := range tokens {
			for _, name := range digests[i].names {
				if hash, named := strings.CutPrefix(token, name+"-"); named && isHash(hash) {
					wanted = append(wanted, hash)
				}
			}
		}
		if len(wanted) > 0 {
			return wanted, digests[i].of
		}
	}
	return nil, nil
}

// isHash reports whether hash, up to its options, is made of the letters of base64, in either alphabet.
func isHash(hash string) bool {
	hash, _, _ = strings.Cut(hash, "?")
	foreign := func(c rune) bool {
		letter := 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
		return !letter && !strings.ContainsRune("+/-_=", c)
	}
	return hash != "" && !strings.ContainsFunc(hash, foreign)
}

// Checks reports whether integrity asks anything of a content.
func Checks(integrity string) bool {
	wanted, _ := hashes(integrity)
	return len(wanted) > 0
}

// CheckIntegrity refuses data unless it has one of the hashes integrity names: only those of the
// strongest kind count.
func CheckIntegrity(integrity string, data []byte) error {
	wanted, of := hashes(integrity)
	if len(wanted) == 0 {
		return nil
	}

	got := of(data)
	for _, hash := range wanted {
		if bytes.Equal(hashIn(hash), got) {
			return nil
		}
	}
	return errIntegrity
}

// hashIn is the hash a base64 text holds, in either alphabet and up to its options; nil, which no
// content has, for a text that holds none.
func hashIn(encoded string) []byte {
	encoded, _, _ = strings.Cut(encoded, "?")
	plain := strings.NewReplacer("-", "+", "_", "/").Replace(strings.TrimRight(encoded, "="))
	hash, err := base64.RawStdEncoding.DecodeString(plain)
	if err != nil {
		return nil
	}
	return hash
}

// Asking is how a script or a link asks for what it names: its integrity, when that asks for anything,
// and then the mode and the credentials its crossorigin says. It is empty for one that checks nothing.
type Asking struct {
	Integrity   string
	Mode        fetch.Mode
	Credentials fetch.Credentials
}

// AskingOf is how the element n asks.
func AskingOf(n *webdom.Node) Asking {
	integrity, _ := lookup(n, "integrity")
	if !Checks(integrity) {
		return Asking{}
	}

	asking := Asking{Integrity: integrity, Mode: fetch.ModeSameOrigin, Credentials: fetch.CredentialsSameOrigin}
	cross, shared := lookup(n, "crossorigin")
	if shared {
		asking.Mode = fetch.ModeCORS
	}
	if strings.EqualFold(strings.TrimSpace(cross), "use-credentials") {
		asking.Credentials = fetch.CredentialsInclude
	}
	return asking
}

// Unchecked is err as the page is told it: a content asking may not read is one it could not check.
func (a Asking) Unchecked(err error) error {
	var blocked *fetch.BlockedError
	if a.Integrity != "" && errors.As(err, &blocked) && !blocked.Mixed {
		return errUnchecked
	}
	return err
}

// namedBy gets what a script or a link names, as it asks, with the content its integrity says.
func (l *Loader) namedBy(ctx context.Context, address, accept string, asking Asking) (*fetch.Answer, error) {
	answer, err := l.asked(ctx, address, accept, asking)
	if err != nil {
		return nil, asking.Unchecked(err)
	}
	if !answer.OK() {
		return answer, nil
	}
	if err = CheckIntegrity(asking.Integrity, answer.Body); err != nil {
		return nil, err
	}
	return answer, nil
}

func (l *Loader) asked(ctx context.Context, address, accept string, asking Asking) (*fetch.Answer, error) {
	if _, embedded := Embedded(address); embedded {
		return Held(address)
	}
	if asking.Mode == "" {
		return l.Client.Get(ctx, address, accept)
	}
	return l.shared(ctx, address, accept, asking.Mode, asking.Credentials)
}
