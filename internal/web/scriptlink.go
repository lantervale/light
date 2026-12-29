package web

import (
	"encoding/hex"
	"strings"
)

// scriptScheme leads an address that is code to run in the page.
const scriptScheme = "javascript:"

//nolint:gochecknoglobals // made once: a page has thousands of links
var withoutBreaks = strings.NewReplacer("\t", "", "\n", "", "\r", "")

// CodeIn is the code a javascript: address holds, as a browser reads it
// (without the spaces around it, its tabs and its line ends, then
// percent-decoded), and whether href is one.
func CodeIn(href string) (string, bool) {
	address := strings.TrimFunc(href, func(r rune) bool { return r <= ' ' })
	address = withoutBreaks.Replace(address)

	if len(address) < len(scriptScheme) || !strings.EqualFold(address[:len(scriptScheme)], scriptScheme) {
		return "", false
	}

	code := percentDecoded(address[len(scriptScheme):])
	return strings.ToValidUTF8(code, "�"), true
}

// percentDecoded is s with its percent-escapes read: a percent that
// leads none stays as it is.
func percentDecoded(s string) string {
	var out strings.Builder

	for i := 0; i < len(s); i++ {
		if s[i] != '%' || i+2 >= len(s) {
			out.WriteByte(s[i])
			continue
		}

		escaped, err := hex.DecodeString(s[i+1 : i+3])
		if err != nil {
			out.WriteByte(s[i])
			continue
		}

		out.Write(escaped)
		i += 2
	}

	return out.String()
}
