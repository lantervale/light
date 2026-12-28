package dom

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html/atom"

	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/fetch"
)

// objectScheme is the scheme of an address a script made.
const objectScheme = "blob"

// Objects keeps what the page's scripts give an address of its own, by
// URL.createObjectURL.
type Objects interface {
	// Keep gives data, of that type, an address.
	Keep(media string, data []byte) string
	// Read is what address stands for, for the page to read, and its type.
	Read(address string) (media string, data []byte, found bool)
	// Frames reports whether an iframe may be on its way to address.
	Frames(address string) bool
	// Revoke has address stand for nothing but in frames, the iframes of
	// the page that name it, and in its pictures when an img waits for it,
	// for those still on their way.
	Revoke(address string, frames []any, picture bool)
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
	waits := slices.ContainsFunc(r.images, func(n *webdom.Node) bool {
		src, _ := attribute(n, "src")
		return strings.TrimSpace(src) == address
	})
	if !r.host.Objects.Frames(address) {
		r.host.Objects.Revoke(address, nil, waits)
		return nothing()
	}

	// A script gives a frame or an img the address and revokes it in one go:
	// the browser looks at them a little later.
	var naming []any
	walk(r.tree.Root(), func(n *webdom.Node) bool {
		if webdom.KindOf(n) != webdom.KindElement || webdom.AtomOf(n) != atom.Iframe {
			return true
		}
		src, _ := attribute(n, "src")
		src, _, _ = strings.Cut(strings.TrimSpace(src), "#")
		if shown := r.tree.Node(n); shown != nil && src == address {
			naming = append(naming, shown)
		}
		return true
	})
	r.host.Objects.Revoke(address, naming, waits)

	return nothing()
}

var (
	errNoObject  = errors.New("the address stands for nothing this page may read")
	errObjectGet = errors.New("a blob: address is only read by GET")
)

// fetchObject answers a script's request for the blob: address to, with
// what it stands for now: revoked before the answer comes, it is read all
// the same.
func (r *Runtime) fetchObject(id int, api string, to *url.URL, q Request) {
	answer := r.objectAnswer(q)
	r.waiting = append(r.waiting, func() { r.answer(id, api, to, answer) })
}

func (r *Runtime) objectAnswer(q Request) Response {
	if q.Method != http.MethodGet {
		return Response{Err: errObjectGet}
	}
	if r.host.Objects == nil {
		return Response{Err: errNoObject}
	}

	media, data, found := r.host.Objects.Read(q.Address)
	if !found {
		return Response{Err: errNoObject}
	}
	if !strings.Contains(media, "/") {
		media = ""
	}
	address, _, _ := strings.Cut(q.Address, "#")

	return Response{
		Status:     http.StatusOK,
		StatusText: "OK",
		Address:    address,
		Header:     map[string]string{"Content-Type": media, "Content-Length": strconv.Itoa(len(data))},
		Body:       data,
		Kind:       string(fetch.Basic),
	}
}
