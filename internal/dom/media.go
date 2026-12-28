package dom

import (
	"cmp"
	"slices"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// mediaWatch is a media query the page's scripts listen to, by the
// number they gave it, and its answer as they last heard it.
type mediaWatch struct {
	id      int
	queries css.MediaQueries
	held    bool
}

// mediaWatches are those queries, in the order they were made, and the
// medium they were last answered for.
type mediaWatches struct {
	all  []*mediaWatch
	last css.Media
}

// medium is what the page's media queries are answered for, as its
// sheets' are: its view, the display, its screen and what the user prefers. A page
// not laid out yet has the view it is to have.
func (r *Runtime) medium() css.Media {
	size := r.viewLaid()
	if size == (geom.Vec2{}) && r.moves.size == size {
		size = r.viewSize()
	}
	medium := css.Media{
		Width:         size.X,
		Height:        size.Y,
		Resolution:    r.pixelRatio(),
		Dark:          r.doc.ColorScheme() == platform.AppearanceDark,
		ReducedMotion: r.doc.ReducedMotion(),
		ForcedColors:  r.doc.ForcedColors(),
		TouchOnly:     r.doc.TouchOnly(),
	}
	if contrast := r.doc.Contrast(); contrast != ui.ContrastNoPreference {
		medium.Contrast = contrast.String()
	}
	if r.host.Window != nil {
		window := r.host.Window()
		medium.ScreenWidth, medium.ScreenHeight = window.ScreenWidth, window.ScreenHeight
	}

	return medium
}

// media reports whether a media query list holds for the page now.
func (r *Runtime) media(a arguments) (any, error) {
	r.layOutAround()

	return css.ParseMediaQueries(a.text(0)).Hold(r.medium()), nil
}

// watchMedia has the page told when a query list changes its answer, by
// the number it gives it.
func (r *Runtime) watchMedia(a arguments) (any, error) {
	queries := css.ParseMediaQueries(a.text(1))
	w := &mediaWatch{
		id:      int(a.number(0)),
		queries: queries,
		held:    queries.Hold(r.medium()),
	}
	r.listed.all = append(r.listed.all, w)
	slices.SortFunc(r.listed.all, func(a, b *mediaWatch) int { return cmp.Compare(a.id, b.id) })

	return nothing()
}

func (r *Runtime) unwatchMedia(a arguments) (any, error) {
	id := int(a.number(0))
	r.listed.all = slices.DeleteFunc(r.listed.all, func(w *mediaWatch) bool { return w.id == id })

	return nothing()
}

// mediaMoved reports whether a query the page listens to has another
// answer than it last heard.
func (r *Runtime) mediaMoved() bool {
	if len(r.listed.all) == 0 {
		return false
	}
	medium := r.medium()
	if medium == r.listed.last {
		return false
	}

	return slices.ContainsFunc(r.listed.all, func(w *mediaWatch) bool { return w.queries.Hold(medium) != w.held })
}

// tellMedia tells the page of the queries that changed their answer
// since the last frame.
func (r *Runtime) tellMedia() {
	if !r.mediaMoved() {
		return
	}
	r.listed.last = r.medium()
	var told []any
	for _, w := range r.listed.all {
		if holds := w.queries.Hold(r.listed.last); holds != w.held {
			w.held = holds
			told = append(told, float64(w.id), holds)
		}
	}
	r.enter("mediaChanged", told...)
}
