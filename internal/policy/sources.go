package policy

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// sources are what a directive lets in, each kind by itself.
type sources struct {
	nonces, hashes []string
	// addresses are 'self', schemes and hosts.
	addresses []string
	// inline, hashed and added are 'unsafe-inline', 'unsafe-hashes' and 'strict-dynamic'.
	inline, hashed, added bool
	// evaluated and compiled are 'unsafe-eval' and 'wasm-unsafe-eval'.
	evaluated, compiled bool
}

var (
	nonceSource = regexp.MustCompile(`^(?i:'nonce-)([A-Za-z0-9+/_-]+={0,2})'$`)
	hashSource  = regexp.MustCompile(`^'((?i:sha256|sha384|sha512)-[A-Za-z0-9+/_-]+={0,2})'$`)
	hash        = regexp.MustCompile(`^((?i:sha256|sha384|sha512)-[A-Za-z0-9+/_-]+={0,2})(\?.*)?$`)
)

const self = "'self'"

func sourcesOf(written []string) sources {
	var s sources
	for _, source := range written {
		lowered := strings.ToLower(source)
		if nonce := nonceSource.FindStringSubmatch(source); nonce != nil {
			s.nonces = append(s.nonces, nonce[1])
			continue
		}
		if named := hashSource.FindStringSubmatch(source); named != nil {
			s.hashes = append(s.hashes, normal(named[1]))
			continue
		}

		switch {
		case lowered == "'unsafe-inline'":
			s.inline = true
		case lowered == "'unsafe-hashes'":
			s.hashed = true
		case lowered == "'strict-dynamic'":
			s.added = true
		case lowered == "'unsafe-eval'":
			s.evaluated = true
		case lowered == "'wasm-unsafe-eval'":
			s.compiled = true
		case lowered == self:
			s.addresses = append(s.addresses, self)
		case !strings.HasPrefix(source, "'"):
			s.addresses = append(s.addresses, source)
		}
	}

	return s
}

// normal is a hash with the name of its kind in small letters, and its digest in the one alphabet.
func normal(hash string) string {
	kind, digest, _ := strings.Cut(hash, "-")
	digest = strings.NewReplacer("-", "+", "_", "/").Replace(digest)

	return strings.ToLower(kind) + "-" + digest
}

// hashOf is the hash of that kind of text, as a policy writes it.
func hashOf(kind, text string) string {
	var digest []byte
	switch kind {
	case "sha384":
		sum := sha512.Sum384([]byte(text))
		digest = sum[:]
	case "sha512":
		sum := sha512.Sum512([]byte(text))
		digest = sum[:]
	default:
		sum := sha256.Sum256([]byte(text))
		digest = sum[:]
	}

	return kind + "-" + base64.StdEncoding.EncodeToString(digest)
}

func (s sources) letAddress(at, page *url.URL, by Script, redirected bool) bool {
	switch {
	case s.named(by), s.listed(by.Integrity):
		return true
	case s.added:
		return !by.Parsed
	}

	return slices.ContainsFunc(s.addresses, func(source string) bool {
		return matches(source, at, page, redirected)
	})
}

func (s sources) letText(text string, by Script) bool {
	return s.anyText() || s.named(by) || s.has(text) || s.added && !by.Parsed
}

func (s sources) letUnnamed(code string) bool {
	return s.anyText() || s.hashed && s.has(code)
}

// anyText reports whether 'unsafe-inline' counts: a source that names scripts one by one turns it off.
func (s sources) anyText() bool {
	return s.inline && len(s.nonces) == 0 && len(s.hashes) == 0 && !s.added
}

func (s sources) named(by Script) bool {
	return by.Nonce != "" && slices.Contains(s.nonces, by.Nonce)
}

// has reports whether the hash of text is one of s.
func (s sources) has(text string) bool {
	return slices.ContainsFunc(s.hashes, func(listed string) bool {
		kind, _, _ := strings.Cut(listed, "-")
		return hashOf(kind, text) == listed
	})
}

// listed reports whether every hash of integrity is one of s, and it has one.
func (s sources) listed(integrity string) bool {
	some := false
	for _, one := range strings.Fields(integrity) {
		found := hash.FindStringSubmatch(one)
		if found == nil {
			continue
		}
		if !slices.Contains(s.hashes, normal(found[1])) {
			return false
		}
		some = true
	}

	return some
}
