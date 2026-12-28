package httpcache_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/lantervale/ember/caches"

	"github.com/lantervale/light/pkg/httpcache"
)

func noon() time.Time { return time.Date(2026, time.December, 25, 12, 0, 0, 0, time.UTC) }

func said(lines ...string) http.Header {
	header := http.Header{}
	for i := 0; i < len(lines); i += 2 {
		header.Add(lines[i], lines[i+1])
	}
	return header
}

func at(moment time.Time) string { return moment.UTC().Format(http.TimeFormat) }

func TestAnAnswerIsFreshAsLongAsItsHeadersSay(t *testing.T) {
	for name, c := range map[string]struct {
		header http.Header
		want   time.Duration
	}{
		"nothing said":             {said(), 0},
		"max-age":                  {said("Cache-Control", "public, max-age=60"), time.Minute},
		"in capitals and quotes":   {said("Cache-Control", `Max-Age="60"`), time.Minute},
		"on two lines":             {said("Cache-Control", "public", "Cache-Control", "max-age=60"), time.Minute},
		"no-store":                 {said("Cache-Control", "max-age=60, no-store"), 0},
		"no-cache":                 {said("Cache-Control", "no-cache, max-age=60"), 0},
		"max-age that is no count": {said("Cache-Control", "max-age=soon"), 0},
		"max-age past any clock":   {said("Cache-Control", "max-age=99999999999999"), 10 * 365 * 24 * time.Hour},
		"kept a while by a proxy":  {said("Cache-Control", "max-age=60", "Age", "20"), 40 * time.Second},
		"Expires":                  {said("Date", at(noon()), "Expires", at(noon().Add(time.Hour))), time.Hour},
		"Expires that is no date":  {said("Expires", "0"), 0},
		"max-age before Expires":   {said("Cache-Control", "max-age=60", "Expires", at(noon().Add(time.Hour))), time.Minute},
		"a tenth of its age":       {said("Date", at(noon()), "Last-Modified", at(noon().Add(-10*time.Hour))), time.Hour},
		"varies with its origin":   {said("Cache-Control", "max-age=60", "Vary", "Origin, accept-encoding"), time.Minute},
		"varies with a cookie":     {said("Cache-Control", "max-age=60", "Vary", "Cookie"), 0},
		"varies with anything":     {said("Cache-Control", "max-age=60", "Vary", "*"), 0},
	} {
		got := max(httpcache.Fresh(c.header, noon()), 0)
		if got != c.want {
			t.Errorf("%s: fresh for %s, want %s", name, got, c.want)
		}
	}
}

func TestAnAnswerIsKeptUntilItIsStale(t *testing.T) {
	clock := noon()
	cache := httpcache.New(100, func() time.Time { return clock })
	key := httpcache.Key{Top: "a.test", Asker: "https://a.test", Address: "https://a.test/f.woff2"}
	cache.Put(key, said("Cache-Control", "max-age=60"), []byte("font"))

	clock = noon().Add(59 * time.Second)
	if body, ok := cache.Get(key); !ok || string(body) != "font" {
		t.Errorf("after 59 s: %q, %v", body, ok)
	}

	clock = noon().Add(60 * time.Second)
	if _, ok := cache.Get(key); ok {
		t.Error("it is still given once stale")
	}
}

func TestAnAnswerKeptUnderOneSiteIsNotGivenToAnother(t *testing.T) {
	cache := httpcache.New(100, noon)
	key := httpcache.Key{Top: "a.test", Asker: "https://a.test", Address: "https://fonts.test/f.woff2"}
	cache.Put(key, said("Cache-Control", "max-age=60"), []byte("font"))

	elsewhere := key
	elsewhere.Top = "b.test"
	framed := key
	framed.Asker = "https://ads.test"
	for name, other := range map[string]httpcache.Key{"another site": elsewhere, "a frame": framed} {
		if _, ok := cache.Get(other); ok {
			t.Errorf("%s is given it", name)
		}
	}
}

func TestTheAnswersUsedLeastLatelyLeaveFirst(t *testing.T) {
	cache := httpcache.New(10, noon)
	hour := said("Cache-Control", "max-age=3600")
	key := func(name string) httpcache.Key { return httpcache.Key{Address: name} }
	cache.Put(key("one"), hour, make([]byte, 4))
	cache.Put(key("two"), hour, make([]byte, 4))
	cache.Get(key("one"))
	cache.Put(key("three"), hour, make([]byte, 4))
	cache.Put(key("large"), hour, make([]byte, 11))

	for name, want := range map[string]bool{"one": true, "two": false, "three": true, "large": false} {
		if _, ok := cache.Get(key(name)); ok != want {
			t.Errorf("%s is kept: %v, want %v", name, ok, want)
		}
	}
}

func TestANewAnswerTakesThePlaceOfTheOneBefore(t *testing.T) {
	cache := httpcache.New(10, noon)
	hour := said("Cache-Control", "max-age=3600")
	key := httpcache.Key{Address: "font"}
	for range 5 {
		cache.Put(key, hour, make([]byte, 6))
	}
	if _, ok := cache.Get(key); !ok {
		t.Error("the same answer put again is not kept")
	}

	cache.Put(key, said("Cache-Control", "no-store"), []byte("new"))
	if body, ok := cache.Get(key); ok {
		t.Errorf("%d bytes are still given after an answer that is not to be kept", len(body))
	}
}

func TestAnEmptiedCacheHoldsNothing(t *testing.T) {
	cache := httpcache.New(10, noon)
	key := httpcache.Key{Address: "font"}
	cache.Put(key, said("Cache-Control", "max-age=60"), make([]byte, 6))
	cache.Empty()
	if _, ok := cache.Get(key); ok {
		t.Error("it still holds an answer")
	}

	cache.Put(key, said("Cache-Control", "max-age=60"), make([]byte, 6))
	if _, ok := cache.Get(key); !ok {
		t.Error("it keeps nothing after")
	}
}

func TestALowerLimitHoldsForWhatIsKept(t *testing.T) {
	cache := httpcache.New(10, noon)
	hour := said("Cache-Control", "max-age=3600")
	old, recent := httpcache.Key{Address: "old"}, httpcache.Key{Address: "recent"}
	cache.Put(old, hour, make([]byte, 4))
	cache.Put(recent, hour, make([]byte, 4))

	cache.SetLimit(5)
	if _, ok := cache.Get(old); ok {
		t.Error("the older answer is still kept past the limit")
	}
	if _, ok := cache.Get(recent); !ok {
		t.Error("the last answer is gone though it fits")
	}

	cache.SetLimit(0)
	cache.Put(recent, hour, make([]byte, 4))
	if _, ok := cache.Get(recent); ok {
		t.Error("a limit of 0 keeps an answer")
	}
}

func TestACacheTellsWhatItHoldsAndDid(t *testing.T) {
	now := noon()
	cache := httpcache.New(10, func() time.Time { return now })
	first := httpcache.Key{Address: "first"}
	second := httpcache.Key{Address: "second"}
	third := httpcache.Key{Address: "third"}
	fresh := said("Cache-Control", "max-age=60")

	cache.Put(first, fresh, make([]byte, 4))
	cache.Put(second, fresh, make([]byte, 5))
	cache.Get(first)
	cache.Get(third)
	cache.Put(third, fresh, make([]byte, 3))

	want := caches.Stats{
		Name:       "answers",
		Entries:    2,
		Bytes:      7,
		Limit:      10,
		LimitBytes: true,
		Hits:       1,
		Misses:     1,
		Drops:      1,
	}
	if got := cache.Stats(); got != want {
		t.Errorf("one hit, one miss and one left for want of room: %+v", got)
	}

	now = now.Add(time.Hour)
	cache.Get(first)
	if got := cache.Stats(); got.Misses != 2 || got.Drops != 2 || got.Entries != 1 {
		t.Errorf("one gone stale is a miss and a drop: %+v", got)
	}

	cache.Empty()
	want = caches.Stats{Name: "answers", Limit: 10, LimitBytes: true}
	if got := cache.Stats(); got != want {
		t.Errorf("emptied, it tells %+v", got)
	}
}
