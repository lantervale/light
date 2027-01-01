//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	_ "embed"
	"encoding/json"
	"reflect"
	"testing"
)

// soFarPage looks at itself from each of its scripts, and soFarInChrome is what Chrome 159 finds.
var (
	//go:embed testdata/sofar.html
	soFarPage string
	//go:embed testdata/sofar.chrome.json
	soFarInChrome []byte
)

func TestAScriptSeesThePageUpToItselfAsInChrome(t *testing.T) {
	s := run(t, soFarPage)
	s.frames("the page's answer", func() bool { return s.eval("document.title") == "done" })

	told := s.eval(`document.getElementById("out").textContent`)
	got := map[string]any{}
	if err := json.Unmarshal([]byte(told), &got); err != nil {
		t.Fatal(err)
	}

	want := map[string]any{}
	if err := json.Unmarshal(soFarInChrome, &want); err != nil {
		t.Fatal(err)
	}

	for name, chrome := range want {
		if !reflect.DeepEqual(got[name], chrome) {
			t.Errorf("%s is\n%v\nand in Chrome\n%v", name, got[name], chrome)
		}
	}
}
