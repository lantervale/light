package app //nolint:testpackage // reads the unexported cache of the screen's loader

import (
	"net/http"
	"testing"

	"github.com/lantervale/light/pkg/httpcache"
)

func TestTheFontsKeptAreForgottenWithTheTracesOfASite(t *testing.T) {
	s := show(t)
	key := httpcache.Key{Top: "https://site.test", Asker: "https://site.test", Address: "https://site.test/f.woff2"}
	hour := http.Header{"Cache-Control": {"max-age=3600"}}

	for name, forget := range map[string]func(){
		"the cookies cleared": s.clearCookies,
		"the history cleared": s.clearHistory,
		"a setting changed":   s.Profile.settle,
	} {
		s.current().Fonts.Put(key, hour, []byte("font"))
		if _, ok := s.current().Fonts.Get(key); !ok {
			t.Fatalf("%s: the font was not kept to begin with", name)
		}

		forget()

		if _, ok := s.current().Fonts.Get(key); ok {
			t.Errorf("%s: the font is still kept", name)
		}
	}
}

func TestTheFontCacheIsTunedByTheSettings(t *testing.T) {
	s := show(t)
	key := httpcache.Key{Top: "https://site.test", Asker: "https://site.test", Address: "https://site.test/f.woff2"}
	hour := http.Header{"Cache-Control": {"max-age=3600"}}

	for megabytes, want := range map[int]bool{0: false, 1: true} {
		s.config.FontCache = megabytes
		s.Profile.settle()
		s.current().Fonts.Put(key, hour, make([]byte, 1<<20))
		if _, ok := s.current().Fonts.Get(key); ok != want {
			t.Errorf("at %d MB, a font of 1 MB is kept: %v", megabytes, ok)
		}
	}
}
