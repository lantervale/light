package policy

import (
	"fmt"
	"net/url"
)

// RefusedError is a script that a policy does not let run, in the words of Chrome's console.
type RefusedError struct{ text string }

func (e *RefusedError) Error() string { return e.text }

const blocked = " The action has been blocked."

func refusedAddress(at *url.URL, name string, d directive) error {
	note := ""
	if name != elements {
		note = fmt.Sprintf(" Note that '%s' was not explicitly set, so '%s' is used as a fallback.", elements, name)
	}

	return &RefusedError{text: fmt.Sprintf("Loading the script '%s' violates the following Content Security Policy "+
		"directive: \"%s\".%s%s", shown(at), d.written, note, blocked)}
}

// shown is at as the page wrote it: the text of a data: address is not escaped.
func shown(at *url.URL) string {
	if at.Opaque == "" {
		return at.String()
	}

	return at.Scheme + ":" + at.Opaque
}

func refusedText(text, name string, d directive) error {
	note := ""
	if name == everything {
		note = fmt.Sprintf(" Note also that '%s' was not explicitly set, so '%s' is used as a fallback.", scripts, name)
	}

	return &RefusedError{text: inline("Executing inline script", d, hashOf("sha256", text)) + note + blocked}
}

func refusedUnnamed(doing string, d directive) error {
	return &RefusedError{text: inline(doing, d, "sha256-...") + " Note that hashes do not apply to event handlers, " +
		"style attributes and javascript: navigations unless the 'unsafe-hashes' keyword is present." + blocked}
}

func inline(doing string, d directive, hash string) string {
	return fmt.Sprintf("%s violates the following Content Security Policy directive '%s'. Either the "+
		"'unsafe-inline' keyword, a hash ('%s'), or a nonce ('nonce-...') is required to enable inline execution.",
		doing, d.written, hash)
}

func refusedEvaluated(d directive) error {
	return &RefusedError{text: "Evaluating a string as JavaScript violates the following Content Security Policy " +
		"directive because 'unsafe-eval' is not an allowed source of script: " + d.written + "\"."}
}

func refusedCompiled(d directive) error {
	return &RefusedError{text: "Compiling or instantiating WebAssembly module violates the following Content " +
		"Security policy directive because 'unsafe-eval' is not an allowed source of script in the following " +
		"Content Security Policy directive: \"" + d.written + "\"."}
}
