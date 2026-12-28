package web

import (
	"sync"
	"time"

	"github.com/lantervale/ember/ui"
)

// landingGrace is how long a picture that came may take to show before
// the page stops waiting for it: ui decodes it off the frame and takes
// it at the next layout, and keeps none it cannot read.
const landingGrace = 2 * time.Second

// pictureWatch is what became of the pictures ui asked a page's
// fetcher for: when each came, zero while it is on its way. One that
// could not be fetched is forgotten.
type pictureWatch struct {
	mu   sync.Mutex
	came map[pictureAsked]time.Time
}

// pictureAsked is a picture as ui asks for it: one address asked for with
// other modifiers is another picture.
type pictureAsked struct {
	ref       string
	modifiers ui.RequestModifiers
}

func (w *pictureWatch) watched(fetch ui.ImageFetcher) ui.ImageFetcher {
	return func(ref string, modifiers ui.RequestModifiers) ([]byte, error) {
		asked := pictureAsked{ref: ref, modifiers: modifiers}
		w.mu.Lock()
		if w.came == nil {
			w.came = map[pictureAsked]time.Time{}
		}
		w.came[asked] = time.Time{}
		w.mu.Unlock()
		data, err := fetch(ref, modifiers)
		w.mu.Lock()
		defer w.mu.Unlock()
		if err != nil {
			delete(w.came, asked)
		} else {
			w.came[asked] = time.Now()
		}
		return data, err
	}
}

// loading reports whether a picture of doc is on its way, or came and
// has yet to show; asked on the frame.
func (w *pictureWatch) loading(doc *ui.Document) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	for asked, at := range w.came {
		switch {
		case at.IsZero():
			return true
		case landed(doc, asked) || time.Since(at) > landingGrace:
			delete(w.came, asked)
		default:
			return true
		}
	}
	return false
}

// landed reports whether doc shows the picture asked. It is not asked for one with
// modifiers by its address, which would have it fetch the one without: that one
// landed once none is on its way.
func landed(doc *ui.Document, asked pictureAsked) bool {
	if asked.modifiers != (ui.RequestModifiers{}) {
		return doc.ImagesLoading() == 0
	}
	if _, ok := doc.ImageSize(asked.ref); ok {
		return true
	}
	_, ok := doc.ImageIntrinsic(asked.ref)
	return ok
}
