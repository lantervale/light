//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script_test

import (
	"testing"

	"github.com/lantervale/light/pkg/script"
)

// named finds the function called name in s and under it.
func named(s script.Sampled, name string) (script.Sampled, bool) {
	if s.Name == name {
		return s, true
	}
	for _, c := range s.Children {
		if found, ok := named(c, name); ok {
			return found, true
		}
	}
	return script.Sampled{}, false
}

func TestASampledCallTellsTheFunctionsItRanAndWhere(t *testing.T) {
	ctx := open(t, script.Options{})
	if _, err := ctx.Run(`function spin() { const until = Date.now() + 40; while (Date.now() < until) {} }`,
		"page.js"); err != nil {
		t.Fatal(err)
	}
	sampler, ok := ctx.(script.Sampler)
	if !ok {
		t.Fatal("a V8 context samples nothing")
	}
	sampled := sampler.Sample(func() {
		if _, err := ctx.Run(`spin()`, "call.js"); err != nil {
			t.Error(err)
		}
	})
	spin, found := named(sampled, "spin")
	if !found {
		t.Fatalf("spin is not among what ran: %+v", sampled)
	}
	if spin.Source != "page.js" || spin.Line != 1 || spin.Hits == 0 {
		t.Fatalf("spin reads %+v", spin)
	}
}
