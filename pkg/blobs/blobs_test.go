package blobs_test

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/pkg/blobs"
)

const site = "https://site.test"

func page() blobs.Blob { return blobs.Blob{Type: "text/html", Data: []byte("<p>made")} }

func party(document, origin string) blobs.Party {
	return blobs.Party{Document: document, Origin: origin}
}

func TestABlobIsAtAnAddressOfItsOrigin(t *testing.T) {
	var s blobs.Store
	maker := party("a", site)

	address := s.Keep(maker, page())

	assert.Regexp(t, regexp.MustCompile(`^blob:https://site\.test/[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`), address)
	assert.NotEqual(t, address, s.Keep(maker, page()))
	assert.True(t, blobs.Is(" BLOB:x"))
	assert.False(t, blobs.Is("https://site.test/blob:"))
}

func TestOnlyItsOriginOpensABlob(t *testing.T) {
	for name, c := range map[string]struct {
		maker, asker blobs.Party
		want         bool
	}{
		"the document that made it":      {party("a", site), party("a", site), true},
		"another of its origin":          {party("a", site), party("b", site), true},
		"one of another origin":          {party("a", site), party("b", "https://other.test"), false},
		"one with no origin":             {party("a", site), party("b", "null"), false},
		"one with no origin, its own":    {party("a", "null"), party("a", "null"), true},
		"one with no origin, another's":  {party("a", "null"), party("b", "null"), false},
		"an origin, one's that has none": {party("a", "null"), party("b", site), false},
	} {
		t.Run(name, func(t *testing.T) {
			var s blobs.Store
			address := s.Keep(c.maker, page())

			got, opened := s.Open(c.asker, address+"#there", "frame")
			read, found := s.Read(c.asker, address+"#there")

			assert.Equal(t, c.want, opened)
			assert.Equal(t, c.want, found)
			if c.want {
				assert.Equal(t, page(), got)
				assert.Equal(t, page(), read)
			}
		})
	}
}

func TestARevokedAddressServesOnlyTheFramesThatNamedIt(t *testing.T) {
	var s blobs.Store
	maker := party("a", site)
	address := s.Keep(maker, page())

	s.Revoke(party("b", "https://other.test"), address, nil)
	_, opened := s.Open(maker, address, "later")
	assert.True(t, opened, "another origin revoked it")

	s.Revoke(maker, address, []any{"named"})
	_, found := s.Read(maker, address)
	assert.False(t, found, "a script that reads it after")
	_, opened = s.Open(maker, address, "later")
	assert.False(t, opened, "a frame that names it after")
	_, opened = s.Open(maker, address, "named")
	assert.True(t, opened, "a frame that named it before")
	_, opened = s.Open(maker, address, "named")
	assert.False(t, opened, "the same frame, again")
}

func TestAFrameThatCameIsPromisedNothing(t *testing.T) {
	var s blobs.Store
	maker := party("a", site)
	address := s.Keep(maker, page())
	_, _ = s.Open(maker, address, "came")

	s.Revoke(maker, address, []any{"came"})

	_, opened := s.Open(maker, address, "came")
	assert.False(t, opened)
	assert.Zero(t, s.Size())
}

func TestAFrameThatWentElsewhereIsPromisedNothing(t *testing.T) {
	var s blobs.Store
	maker := party("a", site)
	address := s.Keep(maker, page())
	s.Revoke(maker, address, []any{"one", "two"})

	s.Settled("one")

	_, opened := s.Open(maker, address, "one")
	assert.False(t, opened)
	s.Settled("two")
	assert.Zero(t, s.Size())
}

func TestThePicturesOfAPageOpenAnAddressOnceForAll(t *testing.T) {
	var s blobs.Store
	maker := party("a", site)

	came := s.Keep(maker, page())
	_, _ = s.Open(maker, came, blobs.Picture{})
	s.Revoke(maker, came, []any{blobs.Picture{}})
	assert.Zero(t, s.Size(), "the picture had come")

	awaited := s.Keep(maker, page())
	s.Revoke(maker, awaited, []any{blobs.Picture{}})
	_, opened := s.Open(maker, awaited, blobs.Picture{})
	assert.True(t, opened, "the picture was still to come")
	assert.Zero(t, s.Size())
}

func TestAPictureIsForNoFrame(t *testing.T) {
	var s blobs.Store
	maker := party("a", site)

	assert.True(t, s.Frames(s.Keep(maker, page())))
	assert.True(t, s.Frames(s.Keep(maker, blobs.Blob{})), "of no type")
	assert.False(t, s.Frames(s.Keep(maker, blobs.Blob{Type: "image/png"})))
	assert.False(t, s.Frames("blob:"+site+"/unknown"))
}

func TestABlobGoesWithTheDocumentThatMadeIt(t *testing.T) {
	var s blobs.Store
	gone, stays := s.Keep(party("a", site), page()), s.Keep(party("b", site), page())

	s.Forget("a")

	_, opened := s.Open(party("b", site), gone, nil)
	assert.False(t, opened)
	_, opened = s.Open(party("b", site), stays, nil)
	assert.True(t, opened)
}

func TestATabKeepsNoMoreThanItsShare(t *testing.T) {
	var s blobs.Store
	maker := party("a", site)
	large := blobs.Blob{Data: make([]byte, 200<<20)}

	first, second := s.Keep(maker, large), s.Keep(maker, large)

	_, opened := s.Open(maker, second, nil)
	assert.False(t, opened, "past what a tab keeps")

	s.Revoke(maker, first, nil)
	_, opened = s.Open(maker, s.Keep(maker, large), nil)
	assert.True(t, opened, "once the first has gone")
}
