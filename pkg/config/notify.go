package config

import (
	"slices"
	"strings"
)

// NotifyRule is what a site's pages may do with notifications, as the
// person answered it.
type NotifyRule int

const (
	// NotifyAsk is a site never answered: its pages ask.
	NotifyAsk NotifyRule = iota
	// NotifyAllowed is a site whose pages may show notifications.
	NotifyAllowed
	// NotifyBlocked is a site whose pages may not.
	NotifyBlocked
)

// NotifyRule is the rule of the site of origin.
func (c Config) NotifyRule(origin string) NotifyRule {
	switch {
	case slices.Contains(Origins(c.NotifyBlockedSites), origin):
		return NotifyBlocked
	case slices.Contains(Origins(c.NotifyAllowedSites), origin):
		return NotifyAllowed
	}
	return NotifyAsk
}

// WithNotifyRule is c with rule for the site of origin.
func (c Config) WithNotifyRule(origin string, rule NotifyRule) Config {
	without := func(listed string) []string {
		return slices.DeleteFunc(Origins(listed), func(kept string) bool { return kept == origin })
	}
	allowed := without(c.NotifyAllowedSites)
	blocked := without(c.NotifyBlockedSites)
	switch rule {
	case NotifyAllowed:
		allowed = append(allowed, origin)
	case NotifyBlocked:
		blocked = append(blocked, origin)
	case NotifyAsk:
	}
	c.NotifyAllowedSites = strings.Join(allowed, ", ")
	c.NotifyBlockedSites = strings.Join(blocked, ", ")

	return c
}

// Origins are the origins a list holds, apart by commas or spaces, each
// once.
func Origins(listed string) []string {
	var out []string
	for _, origin := range strings.FieldsFunc(listed, func(r rune) bool { return r == ',' || r == ' ' }) {
		if !slices.Contains(out, origin) {
			out = append(out, origin)
		}
	}
	return out
}
