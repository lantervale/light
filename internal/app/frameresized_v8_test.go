//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import "testing"

func TestAFrameJustResizedIsReadAtItsNewSize(t *testing.T) {
	const inner = `<style>
			#target { --width: narrow; }
			@media (min-width: 100px) { #target { --width: wide; } }
		</style>
		<div id="target">inner</div>
		<iframe id="deep" src="/deep" style="width: 50%; border: 0"></iframe>
		<script>window.runs = true;</script>`
	const deep = `<style>
			#target { --width: narrow; }
			@media (min-width: 100px) { #target { --width: wide; } }
		</style>
		<div id="target">deep</div>
		<script>window.runs = true;</script>`
	_, transport := framingOf(t, map[string]answer{
		"site.test/": page(`<iframe id="one" src="/inner" style="width: 50px; height: 80px; border: 0"></iframe>
			<script>
				function read(view) {
					const target = view.document.getElementById("target");
					const style = view.getComputedStyle(target);
					return style.getPropertyValue("--width");
				}
				function resized(width, look) {
					one.style.width = width;
					return look(one.contentWindow);
				}
			</script>`),
		"site.test/inner": page(inner),
		"site.test/deep":  page(deep),
	})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
	s.visit("https://site.test/")
	s.running("", "one", "deep")

	looks := []struct{ name, expression, want string }{
		{"as it came", `read(one.contentWindow)`, "narrow"},
		{"a computed style, wider", `resized("120px", read)`, "wide"},
		{"a computed style, narrower", `resized("50px", read)`, "narrow"},
		{"the width of the window", `resized("140px", (view) => view.innerWidth)`, "140"},
		{"a media query", `resized("50px", (view) => view.matchMedia("(min-width: 100px)").matches)`, "false"},
		{
			"a frame in the frame",
			`resized("240px", (view) => read(view.document.getElementById("deep").contentWindow))`,
			"wide",
		},
		{"by a sheet just added", `(() => {
			const sheet = document.createElement("style");
			sheet.textContent = "#one { width: 60px !important; }";
			document.head.append(sheet);
			return read(one.contentWindow);
		})()`, "narrow"},
	}
	for _, look := range looks {
		got := s.within("", look.expression)
		if got != look.want {
			t.Errorf("%s: %s, want %s", look.name, got, look.want)
		}
	}
}
