//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// askingPage holds elements no script has asked for: many are divs, the name of a host.
const askingPage = `<body><section id="many"></section><p id="host"></p><script>
	const many = document.getElementById("many");
	const filled = () => {
		const top = document.createElement("div");
		top.innerHTML = "<div><b>a</b><i>b</i><!--c--></div>".repeat(50);
		return top;
	};
	const sorted = (top) => document.evaluate(".//b | .//i", top, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null)
		.snapshotLength;
</script>`

// questions are what a page asks of a tree without being given its nodes.
func questions() []struct{ name, ask, want string } {
	return []struct{ name, ask, want string }{
		{"whether it holds any", `top.hasChildNodes()`, "true"},
		{"how many elements it holds", `top.childElementCount`, "50"},
		{"whether it holds another", `top.contains(many)`, "false"},
		{"its text", `top.textContent.length`, "100"},
	}
}

// TestAQuestionOfATreeNumbersNoNode: a number without an object is never let go of.
func TestAQuestionOfATreeNumbersNoNode(t *testing.T) {
	for _, c := range questions() {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, askingPage)
			s.eval(`(() => { window.top1 = filled(); })()`)
			before := s.rt.Nodes()

			if got := s.eval(`((top) => ` + c.ask + `)(top1)`); got != c.want {
				t.Errorf("it is %s, want %s", got, c.want)
			}
			if s.rt.Nodes() > before {
				t.Errorf("%d nodes were numbered", s.rt.Nodes()-before)
			}
			s.quiet()
		})
	}
}

// TestATreeAPageAskedOfIsLetGoOf asks each question of trees that the page then drops, and has XPath
// put some of their nodes in order, which numbers the others.
func TestATreeAPageAskedOfIsLetGoOf(t *testing.T) {
	asked := questions()
	asked = append(asked, struct{ name, ask, want string }{"an order of elements", `sorted(top)`, "100"})

	for _, c := range asked {
		t.Run(c.name, func(t *testing.T) {
			s := &scripted{t: t}
			s.start(askingPage, dom.Host{Budget: waitAtMost})

			s.eval(`(() => { for (let i = 0; i < 40; i++) ((top) => ` + c.ask + `)(filled()); })()`)

			s.letsGo("the trees", 40)
			s.quiet()
		})
	}
}

// TestAnElementThatLeavesNumbersNoneOfWhatItHolds: light looks through it for the elements of the
// page's classes and for hosts, whose name many of the others have.
func TestAnElementThatLeavesNumbersNoneOfWhatItHolds(t *testing.T) {
	s := run(t, `<body><section id="many">`+
		`<div><div></div><div></div><div></div><div></div><div></div><div></div></div></section><script>
		customElements.define("x-any", class extends HTMLElement {});
		document.createElement("div").attachShadow({ mode: "open" });
		const many = document.getElementById("many");
	</script>`)
	before := s.rt.Nodes()

	s.eval(`(() => { many.remove(); })()`)

	if got := s.rt.Nodes(); got > before {
		t.Errorf("%d nodes were numbered as it left", got-before)
	}
	s.quiet()
}

// TestAnXPathGoesOnAfterOneWithinIt: the first object of an element is made as the evaluation meets
// it, which runs its class's constructor.
func TestAnXPathGoesOnAfterOneWithinIt(t *testing.T) {
	s := run(t, `<body><script>
		const count = (top, path) => document.evaluate(path, top, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null)
			.snapshotLength;
		let within = [];
		customElements.define("x-in", class extends HTMLElement {
			constructor() {
				super();
				within.push(count(document.documentElement, ".//script | .//body"));
			}
		});
		const filled = () => {
			const top = document.createElement("div");
			top.innerHTML = "<section><div><x-in></x-in><b></b></div><div><x-in></x-in><b></b></div></section>".repeat(3);
			return top;
		};
	</script>`)

	for path, want := range map[string]string{
		"(.//section | .//div)/*": "18",
		"(.//section/div | .//section)/descendant::*[self::b or self::x-in]": "12",
	} {
		got := s.eval(`(() => { within = []; return count(filled(), "` + path + `") + " with " + within.join(); })()`)

		if got != want+" with 2,2,2,2,2,2" {
			t.Errorf("%s finds %s, want %s", path, got, want)
		}
	}
	s.quiet()
}
