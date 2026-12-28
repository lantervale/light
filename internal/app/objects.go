package app

import (
	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/blobs"
	"github.com/lantervale/light/pkg/console"
	"github.com/lantervale/light/pkg/frames"
)

// objects are what the scripts of one document gave an address, among the
// tab's.
type objects struct {
	store *blobs.Store
	by    blobs.Party
}

func (o objects) Keep(media string, data []byte) string {
	return o.store.Keep(o.by, blobs.Blob{Type: media, Data: data})
}

func (o objects) Read(address string) (string, []byte, bool) {
	held, found := o.store.Read(o.by, address)
	return held.Type, held.Data, found
}

func (o objects) Frames(address string) bool { return o.store.Frames(address) }

func (o objects) Revoke(address string, shown []any, picture bool) {
	if picture {
		shown = append(shown, blobs.Picture{})
	}
	o.store.Revoke(o.by, address, shown)
}

func (o objects) Forget() { o.store.Forget(o.by.Document) }

// madeIn is what keeps what the scripts of page, of that origin, give an
// address, and shows the page's pictures at one.
func (session *session) madeIn(page *web.Page, origin string) objects {
	kept := objects{store: &session.objects, by: blobs.Party{Document: page, Origin: origin}}
	page.Tree.ShowMade(func(address string) ([]byte, bool) {
		held, opened := kept.store.Open(kept.by, address, blobs.Picture{})
		return held.Data, opened
	})

	return kept
}

// party is page, a document of set, as one that asks for a blob.
func (set *framed) party(page *web.Page) blobs.Party {
	for _, f := range set.all {
		if f.page == page {
			return blobs.Party{Document: page, Origin: f.origin}
		}
	}
	if page == set.top {
		return blobs.Party{Document: page, Origin: frames.Origin(page.Base)}
	}
	return blobs.Party{Document: page, Origin: opaqueOrigin}
}

// leftWithout leaves f empty as the blob: address it names stands for
// nothing its page may show: revoked, of another origin, or of a document
// that has gone. It loads all the same, as in a browser, so that what waits
// for it goes on.
func (s *Screen) leftWithout(f *frame) {
	f.blank()
	f.set.session.said.Add(console.Line{
		Level: console.Warn,
		Text:  "A frame was left empty: its blob: address stands for nothing this page may show.",
	})
	s.tellFrame(f, "load")
}
