package policy

import (
	"net/url"
	"regexp"
	"strings"
)

const (
	plain  = "http"
	secure = "https"
)

// scheme is a source that is a scheme alone, and host one that names a host: its scheme, host, port and path.
var (
	schemeSource = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9+.-]*):$`)
	hostSource   = regexp.MustCompile(`^(?:([A-Za-z][A-Za-z0-9+.-]*)://)?` +
		`(\*|(?:\*\.)?[A-Za-z0-9_-]+(?:\.[A-Za-z0-9_-]+)*\.?|\[[0-9A-Fa-f:.]+\])` +
		`(?::(\d+|\*))?(/[^?#]*)?$`)
)

// matches reports whether source names the address at, for a page at page.
func matches(source string, at, page *url.URL, redirected bool) bool {
	if source == self {
		return isSelf(at, page)
	}
	if source == "*" {
		return at.Scheme == plain || at.Scheme == secure || at.Scheme == page.Scheme
	}
	if scheme := schemeSource.FindStringSubmatch(source); scheme != nil {
		return schemeLets(strings.ToLower(scheme[1]), at.Scheme)
	}

	parts := hostSource.FindStringSubmatch(source)
	if parts == nil || at.Host == "" {
		return false
	}

	scheme, host, port, path := strings.ToLower(parts[1]), strings.ToLower(parts[2]), parts[3], parts[4]
	if scheme == "" {
		scheme = page.Scheme
	}

	return schemeLets(scheme, at.Scheme) &&
		hostLets(host, strings.ToLower(at.Hostname())) &&
		portLets(port, at) &&
		(redirected || pathLets(path, at.Path))
}

// isSelf reports whether at is of the page's origin, or of the same host over https where the page is not.
func isSelf(at, page *url.URL) bool {
	if page == nil || at.Host == "" || !strings.EqualFold(at.Hostname(), page.Hostname()) {
		return false
	}

	samePort := portOf(at) == portOf(page)
	bothUsual := portOf(at) == usualPort(at.Scheme) && portOf(page) == usualPort(page.Scheme)

	return schemeLets(page.Scheme, at.Scheme) && (samePort || bothUsual)
}

// schemeLets reports whether a source of the scheme wanted lets in one of scheme: its own, and https for http.
func schemeLets(wanted, scheme string) bool {
	return wanted == scheme || wanted == plain && scheme == secure
}

func hostLets(wanted, host string) bool {
	if wanted == "*" {
		return true
	}
	if under, wild := strings.CutPrefix(wanted, "*"); wild {
		return strings.HasSuffix(host, under)
	}

	return strings.Trim(wanted, "[]") == host
}

func portLets(wanted string, at *url.URL) bool {
	port := portOf(at)
	switch wanted {
	case "*":
		return true
	case "":
		return port == usualPort(at.Scheme)
	}

	safer := wanted == usualPort(plain) && port == usualPort(secure) && at.Scheme == secure

	return port == wanted || safer
}

func portOf(at *url.URL) string {
	if port := at.Port(); port != "" {
		return port
	}

	return usualPort(at.Scheme)
}

func usualPort(scheme string) string {
	switch scheme {
	case plain:
		return "80"
	case secure:
		return "443"
	}

	return ""
}

// pathLets reports whether a source's path lets in that of an address: itself, or all that is in a folder,
// whose path ends with a slash.
func pathLets(wanted, path string) bool {
	if wanted == "" {
		return true
	}

	unescaped, err := url.PathUnescape(wanted)
	if err != nil {
		return false
	}
	if strings.HasSuffix(unescaped, "/") {
		return strings.HasPrefix(path, unescaped)
	}

	return path == unescaped
}
