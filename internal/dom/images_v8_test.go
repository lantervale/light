//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

// dot is a picture of one pixel, in a data: URL.
const dot = "data:image/png;base64," +
	"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="

func TestAnImgTellsOfItsPictureByLoadOrErrorOnceUIHasItOrNot(t *testing.T) {
	s := run(t, `<img id="good" src="`+dot+`"><img id="gone" src="https://nowhere.test/gone.png"><img id="none">
		<script>var seen = [];
		for (const img of document.images) {
			for (const type of ["load", "error"]) img.addEventListener(type, () => seen.push(type + " " + img.id));
		}
		var before = [document.getElementById("gone").complete, document.getElementById("none").complete].join();
		var decoded = [];
		for (const img of document.images) {
			img.decode().then(() => decoded.push("decoded " + img.id), (e) => decoded.push(e.name + " " + img.id));
		}</script>`)
	if got := s.eval(`before`); got != "false,true" {
		t.Errorf("complete before ui has the pictures: %s", got)
	}
	s.frames("load and error", func() bool {
		s.layout()
		return s.eval(`seen.length`) == "2"
	})
	if got := s.eval(`seen.sort().join()`); got != "error gone,load good" {
		t.Errorf("the imgs told: %s", got)
	}
	if got := s.eval(`[...document.images].map((img) => img.complete).join()`); got != "true,true,true" {
		t.Errorf("complete once ui has them or not: %s", got)
	}
	if got := s.eval(`decoded.sort().join()`); got != "EncodingError gone,EncodingError none,decoded good" {
		t.Errorf("decode(): %s", got)
	}
}

func TestAnImgGivenANewSrcTellsOfItsNewPicture(t *testing.T) {
	s := run(t, `<img id="i"><script>var seen = [];
		const img = document.getElementById("i");
		img.addEventListener("load", () => seen.push("load"));</script>`)
	s.eval(`img.src = "` + dot + `"`)
	s.frames("load", func() bool {
		s.layout()
		return s.eval(`seen.join()`) == "load"
	})
}

func TestAnImgOutOfThePageIsDecodedAtOnceAndALazyOneIsToldOnceLaidOut(t *testing.T) {
	s := run(t, `<picture><source srcset="`+dot+`"><img id="sourced"></picture>
		<img id="lazy" loading="lazy" style="display: none" src="`+dot+`">
		<img id="shown" loading="lazy" src="`+dot+`">
		<script>var seen = [];
		for (const img of document.images) img.addEventListener("load", () => seen.push(img.id));
		var decoded = [];
		const out = new Image();
		out.src = "`+dot+`";
		out.width;
		out.decode().then(() => decoded.push("out"), (e) => decoded.push(e.name));</script>`)
	s.frames("the sourced img's load", func() bool {
		s.layout()
		return s.eval(`seen.sort().join()`) == "shown,sourced"
	})
	if got := s.eval(`decoded.join()`); got != "out" {
		t.Errorf("an img out of the page decodes as %q", got)
	}
	s.layout()
	if got := s.eval(`seen.sort().join()`); got != "shown,sourced" {
		t.Errorf("the imgs told: %s", got)
	}
}
