//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestAnInvalidCustomPropertyReadsAsEmpty(t *testing.T) {
	s := run(t, `<body style="--above: up"><div id="box"></div>
		<script>
			function read(text, name = "--x") {
				box.setAttribute("style", text);

				return getComputedStyle(box).getPropertyValue(name);
			}

			function readByScript(value) {
				box.removeAttribute("style");
				box.style.setProperty("--x", value);

				return getComputedStyle(box).getPropertyValue("--x");
			}

			function readOffThePage() {
				const made = document.createElement("div");
				made.setAttribute("style", "--x: red");

				return getComputedStyle(made).getPropertyValue("--x");
			}
		</script>`)

	for _, c := range []struct{ name, script, want string }{
		{"one that names itself, set by a script", `readByScript("var(--x)")`, ""},
		{"one that names itself, in the attribute", `read("--x: var(--x)")`, ""},
		{"two that name each other", `read("--x: var(--y); --y: var(--x)", "--y")`, ""},
		{"one that names none", `read("--x: var(--none)")`, ""},
		{"one set to initial", `read("--x: initial")`, ""},
		{"one that is not set", `read("color: red")`, ""},
		{"one with a fallback", `read("--x: var(--none, red)")`, "red"},
		{"one inherited", `read("--x: 1", "--above")`, "up"},
		{"one of an element off the page", `readOffThePage()`, "red"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s reads %q, not %q", c.name, got, c.want)
		}
	}
	s.quiet()
}
