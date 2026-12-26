//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestLoadWaitsForAFontTheScriptJustAdded(t *testing.T) {
	address, release := heldFont(t)
	s := run(t, `<body><script>
		window.settled = false;
		const added = document.createElement("style");
		added.textContent = "@font-face { font-family: Added; src: url(`+address+`/late.ttf); }";
		document.head.append(added);
		window.ready = document.fonts.check("20px Added");
		document.fonts.load("20px Added").then(() => {
			settled = true;
			ready = document.fonts.check("20px Added");
		});
	</script>`)

	if got := s.eval(`String(ready)`); got != "false" {
		t.Errorf("check says %s of a font not asked for yet", got)
	}
	for range 5 {
		s.rt.Frame()
		s.layout()
	}
	if got := s.eval(`String(settled)`); got != "false" {
		t.Error("load settled while the font was on its way")
	}

	close(release)
	s.frames("the load", func() bool { return s.eval(`String(settled)`) == "true" })
	if got := s.eval(`String(ready)`); got != "true" {
		t.Error("the load settled without the font")
	}
	s.quiet()
}
