//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestAnElementsLogicalSizesAreThoseOfItsBox(t *testing.T) {
	s := run(t, `<style>
			body { margin: 0; width: 400px; }
			.box { width: 50%; height: calc(10px + 20px); }
			#tall { writing-mode: vertical-rl; }
			#padded { padding: 5px; box-sizing: border-box; }
			#none { display: none; }
		</style>
		<div id="wide" class="box"></div><div id="tall" class="box"></div>
		<div id="padded" class="box"></div><div id="none" class="box"></div>
		<script>
			const sizes = (id) => {
				const style = getComputedStyle(document.getElementById(id));
				return [style.inlineSize, style.blockSize].join();
			};
		</script>`)
	s.rt.Frame()
	s.layout()
	for _, c := range []struct{ id, want string }{
		{"wide", "200px,30px"},
		{"tall", "30px,200px"},
		{"padded", "200px,30px"},
		{"none", "50%,30px"},
	} {
		if got := s.eval(`sizes("` + c.id + `")`); got != c.want {
			t.Errorf("#%s: its inline and block sizes are %q, want %q", c.id, got, c.want)
		}
	}
}
