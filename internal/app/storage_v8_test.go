//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the Storage tab is checked against the window's clipboard

import (
	"strings"
	"testing"
	"time"
)

func TestTheStorageTabCutsALargeValueAndCopiesItWhole(t *testing.T) {
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<title>Modules</title><script>
			localStorage.setItem("modules", "head-" + "x".repeat(999990) + "-tail");
			localStorage.setItem("theme", "dusk");
		</script>`),
	})
	d := drive(t)
	d.begin("{}")
	d.open(srv.URL + "/")
	d.ok("POST", "/{s}/light/devtools", `{"open":true}`)
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)

	began := time.Now()
	d.ok("POST", "/{s}/element/"+d.find("#dt-tab-storage")+"/click", "{}")
	shown := d.text("/{s}/element/" + d.find("#dt-storage") + "/text")
	if took := time.Since(began); took > time.Second {
		t.Errorf("the Storage tab took %v to open on a 1 MB value", took)
	}
	if len(shown) > 4096 {
		t.Fatalf("the Storage tab shows %d characters of a 1 MB value", len(shown))
	}
	for _, said := range []string{"modules", "head-xxx", "1,000,000 characters", "theme", "dusk"} {
		if !strings.Contains(shown, said) {
			t.Errorf("the Storage tab does not say %q: %q", said, shown)
		}
	}

	d.ok("POST", "/{s}/element/"+d.find("#dt-copy-local-modules")+"/click", "{}")
	copied := d.win.Clipboard()
	if len(copied) != 1000000 || !strings.HasSuffix(copied, "-tail") {
		t.Fatalf("Copy put %d characters on the clipboard, not the whole value", len(copied))
	}
	d.clean()
}
