package dom

import (
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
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
	r.ops["imageSizes"] = r.of(r.imageSizes)
}

func (r *Runtime) imageStateOp(n *webdom.Node, _ arguments) (any, error) {
	return r.imageState(n), nil
}

// imageState is how far the img n has its picture: none when it names
// none, unseen when ui will not ask for it (a lazy img out of the page, and
// any of another document than the page's, which loads nothing), loading
// until ui has it, then ready, or broken when ui could not fetch or read it.
func (r *Runtime) imageState(n *webdom.Node) string {
	if !namesAPicture(n) {
		return imageNone
	}
	if namesNothing(n) && !r.elsewhere(n) {
		return imageBroken
	}

	address := r.pictureOf(n)
	connected := r.tree.Connected(n)
	if !connected && (lazy(n) || address == "" || r.elsewhere(n)) {
		return imageUnseen
	}
	if address == "" {
		return r.unchosen(n)
	}

	state := r.doc.ImageState(address)
	if !connected && state == ui.ImageUnasked {
		// No layout asks for the picture of an img that is out of the page.
		r.doc.ImageSize(address)
		state = r.doc.ImageState(address)
	}
	switch state {
	case ui.ImageReady:
		return imageReady
	case ui.ImageBroken:
		return imageBroken
	case ui.ImageUnasked, ui.ImageLoading:
		return imageLoading
	}
	return imageLoading
}

// unchosen is how far the img n of the page is, that has pictures to choose
// from and shows none: loading until ui has chosen, then what an img of no
// picture is, broken when it has a src.
func (r *Runtime) unchosen(n *webdom.Node) string {
	shown := r.tree.Node(n)
	if shown == nil || lazy(n) {
		return imageLoading
	}
	_, src := attribute(n, "src")
	// Until it chooses, ui names the src itself.
	if _, waits := ui.PictureOf(shown); waits || !src && !r.laidOut(n) {
		return imageLoading
	}

	// What it chose from may have changed since.
	r.fresh()
	r.reflow(shown)
	if address, _ := ui.PictureOf(shown); address != "" {
		return imageLoading
	}
	if src {
		return imageBroken
	}

	return imageNone
}

// pictureOf is the address of the picture the img n shows, or loads out of
// the page, "" for none or for one ui has yet to choose.
func (r *Runtime) pictureOf(n *webdom.Node) string {
	if shown := r.tree.Node(n); shown != nil {
		if address, _ := ui.PictureOf(shown); address != "" {
			return address
		}
	}
	if r.tree.Connected(n) {
		return ""
	}
	src, _ := attribute(n, "src")

	return src
}

// imageSizes are the width and the height of the img n as it is laid out,
// -1 for one that is not, then those of its picture, 0 until ui has it: a
// picture chosen for a denser screen counts as that many times smaller.
func (r *Runtime) imageSizes(n *webdom.Node, _ arguments) (any, error) {
	r.fresh()
	laid, natural := geom.V2(-1, -1), geom.Vec2{}

	if shown := r.tree.Node(n); shown != nil {
		r.reflow(shown)
		if boxes, has := r.doc.BoxesOf(shown); has {
			laid = geom.V2(boxes.Content.W, boxes.Content.H).Scale(1 / r.doc.Zoom())
		}
	}
	if r.imageState(n) == imageReady {
		address := r.pictureOf(n)
		size, _ := r.doc.ImageSize(address)
		natural = size.Scale(1 / densityOf(n, address))
	}

	return []float32{laid.X, laid.Y, natural.X, natural.Y}, nil
}

// densityOf is the density an img or a source beside it gives the picture
// at address in its srcset ("a.png 2x"), 1 for none.
func densityOf(n *webdom.Node, address string) float32 {
	sets := []*webdom.Node{n}
	if parent := webdom.Parent(n); parent != nil && webdom.IsHTML(parent, webdom.Picture) {
		sets = append(sets, kids(parent, true)...)
	}
	for _, of := range sets {
		set, _ := attribute(of, "srcset")
		if density, listed := listedDensity(set, address); listed {
			return density
		}
	}
	return 1
}

// elsewhere reports whether n is of no document that loads anything: one a
// script made, by a parser or by hand, or a template's. Pages read markup
// they do not trust there.
func (r *Runtime) elsewhere(n *webdom.Node) bool { return r.home(n) != nil || r.templated(n) }

// templated reports whether n is of a template's document: in what one
// holds, or in what was cloned or taken out of it and put nowhere since.
func (r *Runtime) templated(n *webdom.Node) bool {
	for webdom.Parent(n) != nil {
		n = webdom.Parent(n)
	}
	return about(n).loose || n != r.tree.Root() && r.tree.InTemplate(n)
}

// takeOut takes n out of its parent, and keeps that a template's document
// made it.
func (r *Runtime) takeOut(n *webdom.Node) {
	templated := webdom.Parent(n) != nil && r.templated(n)
	r.tree.Remove(n)
	if templated {
		r.loosen(n)
	}
}

// loosen notes n, the top of a tree that is nowhere, as a template's.
func (r *Runtime) loosen(n *webdom.Node) {
	r.note(n, func(k *nodeRecord) { k.loose = true })
}

// htmlSpaces are the characters HTML takes for a space.
const htmlSpaces = " \t\n\f\r"

// listedDensity is the density the srcset set gives the picture at address,
// 1 for one it lists without, and whether it lists it.
func listedDensity(set, address string) (float32, bool) {
	for set = strings.TrimLeft(set, htmlSpaces+","); set != ""; set = strings.TrimLeft(set, htmlSpaces+",") {
		end := strings.IndexAny(set, htmlSpaces)
		if end < 0 {
			end = len(set)
		}
		url, descriptor := set[:end], ""
		set = set[end:]
		if bare := strings.TrimRight(url, ","); bare != url {
			url = bare
		} else {
			descriptor, set, _ = strings.Cut(set, ",")
		}
		if url != address {
			continue
		}

		times, dense := strings.CutSuffix(strings.TrimSpace(descriptor), "x")
		density, err := strconv.ParseFloat(times, 32)
		if !dense || err != nil || density <= 0 {
			return 1, true
		}
		return float32(density), true
	}
	return 1, false
}

// namesAPicture reports whether the img n names a picture: by its src, or
// by one to choose.
func namesAPicture(n *webdom.Node) bool {
	_, src := attribute(n, "src")

	return src || choosesAPicture(n)
}

// namesNothing reports whether the img n has an empty src alone: there is
// nothing to ask for, and it is broken at once.
func namesNothing(n *webdom.Node) bool {
	src, has := attribute(n, "src")

	return has && strings.Trim(src, htmlSpaces) == "" && !choosesAPicture(n)
}

// choosesAPicture reports whether the img n has pictures to choose from, in
// its srcset or in a source of the picture element it is in.
func choosesAPicture(n *webdom.Node) bool {
	if imageButton(n) {
		return false
	}
	if offersPictures(n) {
		return true
	}
	parent := webdom.Parent(n)
	if parent == nil || !webdom.IsHTML(parent, webdom.Picture) {
		return false
	}
	for c := webdom.FirstChild(parent); c != nil && c != n; c = webdom.NextSibling(c) {
		if webdom.IsHTML(c, webdom.Source) && offersPictures(c) {
			return true
		}
	}
	return false
}

// offersPictures reports whether the srcset of n, an img or a source, lists
// an address.
func offersPictures(n *webdom.Node) bool {
	set, _ := attribute(n, "srcset")

	return strings.Trim(set, htmlSpaces+",") != ""
}

// showsPicture reports whether n is an img, or an input that is an image button.
func showsPicture(n *webdom.Node) bool { return webdom.IsHTML(n, webdom.Img) || imageButton(n) }

func imageButton(n *webdom.Node) bool {
	if !webdom.IsHTML(n, webdom.Input) {
		return false
	}
	kind, _ := attribute(n, "type")

	return strings.EqualFold(kind, image)
}

// watchImage has n told of its picture, if it shows one, by load or error
// once ui has it or could not get it.
func (r *Runtime) watchImage(n *webdom.Node) {
	if !showsPicture(n) || slices.Contains(r.images, n) {
		return
	}
	r.note(n, func(k *nodeRecord) { k.pictured = true })
	r.images = append(r.images, n)
}

// watchNew watches the imgs of n and below, which was made or came to a document, once that is
// one that loads pictures.
func (r *Runtime) watchNew(n *webdom.Node) {
	if r.keeper(n) == r && !r.elsewhere(n) {
		r.watchImagesIn(n)
	}
}

// watchImagesIn watches the imgs of n and below, but those that told already: one that is moved
// says nothing again. It notes the audio and video there, too.
func (r *Runtime) watchImagesIn(n *webdom.Node) {
	if !about(n).pictured {
		r.watchImage(n)
	}
	r.notePlayer(n)
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		r.watchImagesIn(c)
	}
}

// tellImages fires load or error at each img watched whose picture ui
// has or could not get, in the order they were watched, and forgets it.
func (r *Runtime) tellImages() {
	var told []*webdom.Node
	for _, n := range r.images {
		if !showsPicture(n) {
			told = append(told, n)
			r.note(n, func(k *nodeRecord) { k.pictured = false })
			continue
		}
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
			r.note(n, func(k *nodeRecord) { k.pictured = false })
		}
	}
	r.images = slices.DeleteFunc(r.images, func(n *webdom.Node) bool { return slices.Contains(told, n) })
}

// lazy reports whether the img n loads only once it is rendered, near
// the viewport: light tells it nothing until it is laid out.
func lazy(n *webdom.Node) bool {
	if imageButton(n) {
		return false
	}
	loading, _ := attribute(n, "loading")
	return strings.EqualFold(loading, "lazy")
}

// laidOut reports whether ui laid the img n out: false for one of no
// box, as under display: none.
func (r *Runtime) laidOut(n *webdom.Node) bool {
	shown := r.tree.Node(n)
	if shown == nil {
		return false
	}
	_, laid := r.doc.BoxesOf(shown)
	return laid
}
