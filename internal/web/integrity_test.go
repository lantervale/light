package web //nolint:testpackage // tests the unexported checkIntegrity

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"testing"
)

func TestContentIsHeldToTheStrongestHashItsIntegrityNames(t *testing.T) {
	data := []byte("a picture")
	short, middle, long := sha256.Sum256(data), sha512.Sum384(data), sha512.Sum512(data)
	good256 := "sha256-" + base64.StdEncoding.EncodeToString(short[:])
	good384 := "sha384-" + base64.StdEncoding.EncodeToString(middle[:])
	good512 := "SHA512-" + base64.URLEncoding.EncodeToString(long[:]) + "?ct=image/png"
	const wrong256, wrong512 = "sha256-AAAA", "sha512-AAAA"

	for integrity, passes := range map[string]bool{
		good256:                   true,
		good384:                   true,
		good512:                   true,
		wrong256:                  false,
		wrong256 + " " + good256:  true,
		good256 + "\n" + wrong512: false,
		wrong256 + "  " + good512: true,
		"sha256-":                 false,
		"sha256":                  false,
		"sha256-not base64":       false,
		"":                        true,
		"md5-AAAA":                true,
		"md5-AAAA " + wrong256:    false,
	} {
		if err := checkIntegrity(integrity, data); (err == nil) != passes {
			t.Errorf("%q: %v, want it to pass: %v", integrity, err, passes)
		}
	}
}
