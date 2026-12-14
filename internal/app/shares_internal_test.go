package app

import (
	"reflect"
	"testing"
	"time"

	"github.com/lantervale/light/internal/profiler"
	"github.com/lantervale/light/pkg/script"
)

func TestAnEntrysSamplesBecomeThePagesFunctionsByShare(t *testing.T) {
	sampled := script.Sampled{Name: "(root)", Children: []script.Sampled{
		{Name: "dispatch", Source: "light:dom", Line: 40, Hits: 2, Children: []script.Sampled{
			{Name: "next", Source: "https://site.test/carousel.js", Line: 12, Hits: 4, Children: []script.Sampled{
				{Name: "slide", Source: "https://site.test/carousel.js", Line: 30, Hits: 2},
			}},
			{Name: "render", Source: "https://site.test/app.js", Line: 7, Hits: 2},
		}},
		{Name: "(program)", Hits: 0},
	}}
	shares, name := sharesOf(sampled, 0)
	want := []profiler.Share{
		{Name: "next · carousel.js:12", Share: 0.6, Children: []profiler.Share{
			{Name: "slide · carousel.js:30", Share: 1.0 / 3},
		}},
		{Name: "render · app.js:7", Share: 0.2},
	}
	if !reflect.DeepEqual(shares, want) {
		t.Fatalf("the shares are %+v\nwant %+v", shares, want)
	}
	if name != "next · carousel.js:12" {
		t.Fatalf("the entry is named %q", name)
	}
	if none, _ := sharesOf(script.Sampled{Name: "(root)"}, 0); none != nil {
		t.Fatalf("an entry sampled nothing in has shares %+v", none)
	}
}

func TestAnEntrysSamplesPlaceThePagesFunctionsWhenTheyRan(t *testing.T) {
	ms := func(n float64) time.Duration { return time.Duration(n * float64(time.Millisecond)) }
	// next ran from 1 to 3 ms, calling slide at 2; light's own dispatch
	// held the engine at 3, and render ran from 4 to the entry's end, 6.
	sampled := script.Sampled{Name: "(root)", Children: []script.Sampled{
		{Name: "dispatch", Source: "light:dom", Line: 40, Hits: 1, At: []time.Duration{ms(3)}, Children: []script.Sampled{
			{Name: "next", Source: "https://site.test/carousel.js", Line: 12, Hits: 1, At: []time.Duration{ms(1)},
				Children: []script.Sampled{
					{Name: "slide", Source: "https://site.test/carousel.js", Line: 30, Hits: 1, At: []time.Duration{ms(2)}},
				}},
			{Name: "render", Source: "https://site.test/app.js", Line: 7, Hits: 2, At: []time.Duration{ms(4), ms(5)}},
		}},
	}}
	shares, _ := sharesOf(sampled, ms(6))
	want := []profiler.Share{
		{Name: "next · carousel.js:12", Share: 0.4, Ran: []profiler.Stretch{{Begin: ms(1), Took: ms(2)}},
			Children: []profiler.Share{
				{Name: "slide · carousel.js:30", Share: 0.5, Ran: []profiler.Stretch{{Begin: ms(2), Took: ms(1)}}},
			}},
		{Name: "render · app.js:7", Share: 0.4, Ran: []profiler.Stretch{{Begin: ms(4), Took: ms(2)}}},
	}
	if !reflect.DeepEqual(shares, want) {
		t.Fatalf("the shares are %+v\nwant %+v", shares, want)
	}
}

func TestAFunctionThatRanTwiceInAnEntryIsPlacedTwice(t *testing.T) {
	ms := func(n float64) time.Duration { return time.Duration(n * float64(time.Millisecond)) }
	sampled := script.Sampled{Name: "(root)", Children: []script.Sampled{
		{Name: "tick", Source: "https://site.test/a.js", Line: 1, Hits: 2, At: []time.Duration{ms(0), ms(4)}},
		{Name: "(program)", Hits: 1, At: []time.Duration{ms(2)}},
	}}
	shares, _ := sharesOf(sampled, ms(5))
	want := []profiler.Stretch{{Begin: 0, Took: ms(2)}, {Begin: ms(4), Took: ms(1)}}
	if len(shares) != 1 || !reflect.DeepEqual(shares[0].Ran, want) {
		t.Fatalf("tick ran %+v, want %+v", shares, want)
	}
}
