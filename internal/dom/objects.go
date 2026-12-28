package dom

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// objectScheme is the scheme of an address a script made.
const objectScheme = "blob"

// Objects keeps what the page's scripts give an address of its own, by
// URL.createObjectURL.
type Objects interface {
	// Keep gives data, of that type, an address.
	Keep(media string, data []byte) string
	// Frames reports whether an iframe may be on its way to address.
	Frames(address string) bool
	// Revoke has address stand for nothing but in frames, the iframes of
	// the page that name it, for those still on their way.
	Revoke(address string, frames []any)
	// Forget drops all the page gave, as it goes.
	Forget()
}

func (r *Runtime) objectOps() map[string]op {
	return map[string]op{
		"keepObject":   r.keepObject,
		"revokeObject": r.revokeObject,
	}
}

func (r *Runtime) keepObject(a arguments) (any, error) {
	if r.host.Objects == nil {
		return objectScheme + ":" + r.origin() + "/none", nil
	}
	carried, _ := a[1].([]byte)

	return r.host.Objects.Keep(a.text(0), append([]byte{}, carried...)), nil
}

func (r *Runtime) revokeObject(a arguments) (any, error) {
	if r.host.Objects == nil {
		return nothing()
	}
	address := a.text(0)
	if !r.host.Objects.Frames(address) {
		r.host.Objects.Revoke(address, nil)
		return nothing()
	}

	// A script gives a frame the address and revokes it in one go: the
	// browser looks at the frame a little later.
	var naming []any
	walk(r.tree.Root(), func(n *html.Node) bool {
		if n.Type != html.ElementNode || n.DataAtom != atom.Iframe {
			return true
		}
		src, _ := attribute(n, "src")
		src, _, _ = strings.Cut(strings.TrimSpace(src), "#")
		if shown := r.tree.Node(n); shown != nil && src == address {
			naming = append(naming, shown)
		}
		return true
	})
	r.host.Objects.Revoke(address, naming)

	return nothing()
}
