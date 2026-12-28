package web

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"strings"
)

var errIntegrity = errors.New("its content matches none of the hashes its integrity asks for")

// digests are the hashes an integrity may name, the strongest last.
var digests = []struct { //nolint:gochecknoglobals // the table of the standard
	name string
	of   func(data []byte) []byte
}{
	{name: "sha256", of: func(data []byte) []byte { sum := sha256.Sum256(data); return sum[:] }},
	{name: "sha384", of: func(data []byte) []byte { sum := sha512.Sum384(data); return sum[:] }},
	{name: "sha512", of: func(data []byte) []byte { sum := sha512.Sum512(data); return sum[:] }},
}

// checkIntegrity refuses data unless it has one of the hashes integrity names,
// "sha384-…" among spaces, as Subresource Integrity says: only those of the
// strongest kind count, and one that names no kind light knows asks for nothing.
func checkIntegrity(integrity string, data []byte) error {
	named := map[string][][]byte{}
	for token := range strings.FieldsSeq(integrity) {
		kind, rest, _ := strings.Cut(token, "-")
		encoded, _, _ := strings.Cut(rest, "?")
		kind = strings.ToLower(kind)
		named[kind] = append(named[kind], hashIn(encoded))
	}

	for i := len(digests) - 1; i >= 0; i-- {
		wanted := named[digests[i].name]
		if len(wanted) == 0 {
			continue
		}
		got := digests[i].of(data)
		for _, hash := range wanted {
			if bytes.Equal(hash, got) {
				return nil
			}
		}
		return errIntegrity
	}
	return nil
}

// hashIn is the hash a base64 text holds, in either alphabet; nil, which no
// content has, for a text that holds none.
func hashIn(encoded string) []byte {
	plain := strings.NewReplacer("-", "+", "_", "/").Replace(encoded)
	hash, err := base64.StdEncoding.DecodeString(plain)
	if err != nil {
		return nil
	}
	return hash
}
