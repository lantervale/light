package web

import (
	"net/url"
	"strings"

	"github.com/lantervale/light/pkg/blobs"
	"github.com/lantervale/light/pkg/content"
	"github.com/lantervale/light/pkg/fetch"
)

// Saver is a page as its links with a download attribute see it.
type Saver struct {
	Base *url.URL
	// Opaque is a page whose origin nothing shares.
	Opaque bool
	// NoDownloads is one whose sandbox lets it save nothing: its links lead
	// nowhere, for the tab to say why.
	NoDownloads bool
}

// Saves reports whether such a link saves what is at address: what is of the
// page's own origin, and what the address holds or a script made. It leads to
// any other, as in a browser. light's own pages save from anywhere.
func (s Saver) Saves(address string) bool {
	if s.NoDownloads || selfMade(address) {
		return true
	}
	to, err := url.Parse(address)
	if err != nil || s.Base == nil || s.Opaque {
		return false
	}
	if s.Base.Scheme != schemeHTTP && s.Base.Scheme != schemeHTTPS && s.Base.Scheme != schemeFile {
		return true
	}
	page := fetch.Policy{Origin: fetch.OriginOf(s.Base)}

	return page.Same(to)
}

// selfMade reports whether address is one of what a script made, or that holds
// its own data.
func selfMade(address string) bool {
	_, _, data := content.Data(address)
	return data || blobs.Is(address)
}

// saving is the address a link with a download attribute saves from, "" when
// it leads there as any other.
func (b *builder) saving(href string) string {
	if selfMade(strings.TrimSpace(href)) {
		return strings.TrimSpace(href)
	}
	address := b.destination(href)
	by := Saver{Base: b.base}
	if f := b.loader.Frame; f != nil {
		by.Opaque, by.NoDownloads = f.Opaque, f.NoDownloads
	}
	if address == "" || strings.HasPrefix(href, "#") || !by.Saves(address) {
		return ""
	}
	return address
}
