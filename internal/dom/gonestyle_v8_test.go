//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

const goingPage = `<!DOCTYPE html><style>
	#card { color: rgb(255, 0, 0); transition: color 10s }
	#card.blue { color: rgb(0, 0, 255) }
</style><body><div id="list"><p id="card"><b>x</b></p><i></i></div><script>
	const list = document.getElementById("list"), card = document.getElementById("card");
	const color = (node) => getComputedStyle(node).color;
	const turn = () => { color(card); card.classList.toggle("blue"); };
	const running = () => { color(card); return card.getAnimations().length; };
</script>`

// TestAnElementOutOfThePageHasNoStyle asks what Chrome 158 answers so.
func TestAnElementOutOfThePageHasNoStyle(t *testing.T) {
	for _, c := range []struct{ name, asks, want string }{
		{"taken out", `card.remove(); return [color(card), getComputedStyle(card).length].join()`, ",0"},
		{"inside one taken out", `card.remove(); return color(card.firstChild)`, ""},
		{"by a style asked before", `const style = getComputedStyle(card); card.remove(); return style.display`, ""},
		{"its ::before", `card.remove(); return getComputedStyle(card, "::before").color`, ""},
		{"never in", `return color(document.createElement("p"))`, ""},
		{"with a style attribute", `card.style.width = "5px"; card.remove(); return getComputedStyle(card).width`, ""},
		{"back in", `card.remove(); color(card); list.append(card); return color(card)`, "rgb(255, 0, 0)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, goingPage)

			if got := s.eval(`(() => { ` + c.asks + ` })()`); got != c.want {
				t.Errorf("%q, want %q", got, c.want)
			}
		})
	}
}

// TestOnlyAMoveKeepsWhatRuns asks what Chrome 158 answers so.
func TestOnlyAMoveKeepsWhatRuns(t *testing.T) {
	for _, c := range []struct{ name, does, want string }{
		{"it stays", ``, "1"},
		{"out and in", `card.remove(); list.append(card)`, "0"},
		{"put in elsewhere", `document.body.append(card)`, "0"},
		{"put in where it stands", `list.insertBefore(card, card.nextSibling)`, "0"},
		{"moved", `list.moveBefore(card, null)`, "1"},
		{"moved elsewhere", `document.body.moveBefore(card, list)`, "1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, goingPage)

			if got := s.eval(`(() => { turn(); ` + c.does + `; return String(running()); })()`); got != c.want {
				t.Errorf("%s run, want %s", got, c.want)
			}
		})
	}
}
