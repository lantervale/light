package webdom

import (
	"strings"

	"golang.org/x/net/html"
)

// Parse is the document HTML's parser makes of markup, as it reads a page whose
// scripts run or not: what a noscript holds is a text when they do, and
// elements when they do not.
func Parse(markup string, scripts bool) (*Node, error) {
	return html.ParseWithOptions(strings.NewReader(markup), html.ParseOptionEnableScripting(scripts))
}
