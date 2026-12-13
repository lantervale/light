package dom

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/lantervale/ember/ui"
)

// What a page's img has of its picture, as its complete and decode()
// read it.
const (
	imageNone    = "none"
	imageUnseen  = "unseen"
	imageLoading = "loading"
	imageReady   = "ready"
	imageBroken  = "broken"
)

// imageOps are the operations of the page's imgs (js/30-html.js).
func (r *Runtime) imageOps() {
	r.ops["imageState"] = r.of(r.imageStateOp)
}

func (r *Runtime) imageStateOp(n *html.Node, _ arguments) (any, error) {
	return r.imageState(n), nil
}

// imageState is how far the img n has its picture: none when it names
// none, unseen when ui will not ask for it (an img out of the page),
// loading until ui has it, then ready, or broken when ui could not
// fetch or read it.
func (r *Runtime) imageState(n *html.Node) string {
	address := ""
	if shown := r.tree.Node(n); shown != nil {
		address, _ = ui.PictureOf(shown)
	}
	if address == "" && !namesAPicture(n) {
		return imageNone
	}
	if !r.tree.Connected(n) {
		return imageUnseen
	}
	if address == "" {
		return imageLoading
	}
	switch r.doc.ImageState(address) {
	case ui.ImageReady:
		return imageReady
	case ui.ImageBroken:
		return imageBroken
	case ui.ImageUnasked, ui.ImageLoading:
		return imageLoading
	}
	return imageLoading
}

// namesAPicture reports whether the img n names a picture: by its src
// or srcset, or by a source of the picture element it is in.
func namesAPicture(n *html.Node) bool {
	_, src := attribute(n, "src")
	_, srcset := attribute(n, "srcset")
	if src || srcset {
		return true
	}
	parent := n.Parent
	if parent == nil || parent.DataAtom != atom.Picture {
		return false
	}
	for c := parent.FirstChild; c != nil && c != n; c = c.NextSibling {
		if _, set := attribute(c, "srcset"); c.DataAtom == atom.Source && set {
			return true
		}
	}
	return false
}

// watchImage has the img n told of its picture by load or error once
// ui has it or could not get it.
func (r *Runtime) watchImage(n *html.Node) {
	if n.Type != html.ElementNode || n.DataAtom != atom.Img || slices.Contains(r.images, n) {
		return
	}
	r.images = append(r.images, n)
}

// watchImagesIn watches the imgs of n and below.
func (r *Runtime) watchImagesIn(n *html.Node) {
	r.watchImage(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		r.watchImagesIn(c)
	}
}

// tellImages fires load or error at each img watched whose picture ui
// has or could not get, in the order they were watched, and forgets it.
func (r *Runtime) tellImages() {
	var told []*html.Node
	for _, n := range r.images {
		if lazy(n) && !r.laidOut(n) {
			continue
		}
		switch r.imageState(n) {
		case imageReady:
			told = append(told, n)
			r.fire(n, "load", nil)
		case imageBroken:
			told = append(told, n)
			r.fire(n, "error", nil)
		case imageNone, imageUnseen:
			told = append(told, n)
		}
	}
	r.images = slices.DeleteFunc(r.images, func(n *html.Node) bool { return slices.Contains(told, n) })
}

// lazy reports whether the img n loads only once it is rendered, near
// the viewport: light tells it nothing until it is laid out.
func lazy(n *html.Node) bool {
	loading, _ := attribute(n, "loading")
	return strings.EqualFold(loading, "lazy")
}

// laidOut reports whether ui laid the img n out: false for one of no
// box, as under display: none.
func (r *Runtime) laidOut(n *html.Node) bool {
	shown := r.tree.Node(n)
	if shown == nil {
		return false
	}
	_, laid := r.doc.BoxesOf(shown)
	return laid
}
