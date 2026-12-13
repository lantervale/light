package app

import (
	"reflect"
	"testing"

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
	shares, name := sharesOf(sampled)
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
	if none, _ := sharesOf(script.Sampled{Name: "(root)"}); none != nil {
		t.Fatalf("an entry sampled nothing in has shares %+v", none)
	}
}
