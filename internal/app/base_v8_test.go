//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // reads the frames' pages

import (
	"testing"
)

func TestWhatAPageWithABaseShowsIsAskedForThere(t *testing.T) {
	drawn := typed("image/png", string(picture(t, 4, 4)))
	f, transport := framingOf(t, map[string]answer{
		"site.test/": page(`<base href="https://other.test/skin/">
			<style>#written { background: url(written.png); height: 9px }</style>
			<p id="written"></p><p id="made"></p><img src="img.png">
			<iframe id="framed" src="inner"></iframe>
			<iframe id="inline" srcdoc="&lt;p&gt;in place &lt;img src=inline.png&gt;"></iframe>
			<script>
				const made = document.createElement("style");
				made.textContent = "#made { background: url(made.png); height: 9px }";
				document.head.append(made);
			</script>`),
		"other.test/skin/inner":       page(`<p>an inner page`),
		"other.test/skin/written.png": drawn,
		"other.test/skin/made.png":    drawn,
		"other.test/skin/img.png":     drawn,
		"other.test/skin/inline.png":  drawn,
	})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
	s.visit("https://site.test/")

	for id, want := range map[string]string{"framed": "an inner page", "inline": "in place"} {
		if got := s.framedText(id); got != want {
			t.Errorf("the frame %s shows %q, want %q", id, got, want)
		}
	}
	s.quiet()
	for _, name := range []string{"written", "made", "img", "inline"} {
		if !f.came("other.test/skin/" + name + ".png") {
			t.Errorf("%s.png was not asked for at the page's base", name)
		}
	}
	if origin := s.frameAt("framed").origin; origin != "https://other.test" {
		t.Errorf("the frame's origin is %s", origin)
	}
}
