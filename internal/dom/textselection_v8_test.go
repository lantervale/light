//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"
	"time"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

const selectionPage = `<p id="first">one <b id="bold">two</b> three</p>
	<p id="second" style="text-transform: uppercase">four</p>
	<script>
		const chosen = getSelection();
		const ends = () => [chosen.anchorNode && (chosen.anchorNode.data || chosen.anchorNode.id), chosen.anchorOffset,
			chosen.focusNode && (chosen.focusNode.data || chosen.focusNode.id), chosen.focusOffset].join("|");
		const refused = (act) => { try { act(); return "taken"; } catch (error) { return error.name; } };
	</script>`

//nolint:lll // a script is one line of its table
func TestAScriptSelectsTextAndReadsItBack(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{"nothing", `[ends(), chosen.rangeCount, chosen.type, chosen.isCollapsed, chosen.direction, String(chosen)].join()`, "|0||0,0,None,true,none,"},
		{"in one text", `chosen.setBaseAndExtent(bold.firstChild, 1, bold.firstChild, 3); ends() + " " + chosen`, "two|1|two|3 wo"},
		{"as the page shows it", `chosen.setBaseAndExtent(second.firstChild, 0, second.firstChild, 2); String(chosen)`, "FO"},
		{"over elements", `chosen.setBaseAndExtent(first.firstChild, 2, bold.nextSibling, 3); String(chosen)`, "e two th"},
		{"backward", `chosen.setBaseAndExtent(bold.firstChild, 3, bold.firstChild, 1); [ends(), chosen, chosen.direction, chosen.getRangeAt(0).startOffset].join(" ")`, "two|3|two|1 wo backward 1"},
		{"an element's children", `chosen.selectAllChildren(bold); [ends(), chosen, chosen.type].join(" ")`, "bold|0|bold|1 two Range"},
		{"a range", `(() => { const range = document.createRange(); range.selectNodeContents(bold); chosen.addRange(range); return [chosen, chosen.rangeCount, chosen.getRangeAt(0) === range].join(); })()`, "two,1,true"},
		{"a place", `chosen.collapse(bold.firstChild, 1); [ends(), chosen.type, chosen.isCollapsed, String(chosen)].join()`, "two|1|two|1,Caret,true,"},
		{"extended", `chosen.collapse(bold.firstChild, 1); chosen.extend(bold.firstChild, 3); String(chosen)`, "wo"},
		{"collapsed to its end", `chosen.selectAllChildren(bold); chosen.collapseToEnd(); ends()`, "bold|1|bold|1"},
		{"taken off", `chosen.selectAllChildren(bold); chosen.removeAllRanges(); [ends(), chosen].join()`, "|0||0,"},
		{"followed by its text", `chosen.setBaseAndExtent(bold.firstChild, 1, bold.firstChild, 3); bold.firstChild.insertData(0, "xx"); [ends(), chosen].join(" ")`, "xxtwo|3|xxtwo|5 wo"},
		{"with its text gone", `chosen.selectAllChildren(bold); bold.remove(); [chosen.rangeCount, chosen.isCollapsed, chosen].join()`, "1,true,"},
		{"deleted", `chosen.setBaseAndExtent(bold.firstChild, 0, bold.firstChild, 2); chosen.deleteFromDocument(); bold.textContent + chosen`, "o"},
		{"holding a node", `chosen.selectAllChildren(first); [bold, second].map((node) => chosen.containsNode(node)).join()`, "true,false"},
		{"past the end", `refused(() => chosen.setBaseAndExtent(bold.firstChild, 9, bold.firstChild, 9))`, "IndexSizeError"},
		{"extended from nothing", `refused(() => chosen.extend(bold))`, "InvalidStateError"},
		{"out of the page", `chosen.setBaseAndExtent(document.createTextNode("x"), 0, bold, 0); chosen.rangeCount`, "0"},
		{"made by a script", `refused(() => new Selection())`, "TypeError"},
		{"an astral character", `bold.textContent = "a😀b"; chosen.setBaseAndExtent(bold.firstChild, 1, bold.firstChild, 3); [ends(), chosen].join(" ")`, "a😀b|1|a😀b|3 😀"},
	} {
		s := run(t, selectionPage)
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
		s.quiet()
	}
}

// sharp is a page whose "ß" shows as "SS": what its texts hold and what
// they show are of two lengths.
const sharp = `<p id="p" style="text-transform: uppercase; font: 20px monospace">aßbc</p>
	<script>
		const chosen = getSelection(), text = p.firstChild;
		const width = (from, to) => {
			const range = document.createRange();
			range.setStart(text, from);
			range.setEnd(text, to);
			return Math.round(range.getBoundingClientRect().width / 12);
		};
	</script>`

func TestAnOffsetCountsTheTextAsItIsWritten(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{"the ß alone", `chosen.setBaseAndExtent(text, 1, text, 2); String(chosen)`, "SS"},
		{"past the ß", `chosen.setBaseAndExtent(text, 2, text, 3); String(chosen)`, "B"},
		{"read back", `chosen.setBaseAndExtent(text, 3, text, 1); [chosen.anchorOffset, chosen.focusOffset].join()`, "3,1"},
		{"its rectangles", `[width(0, 1), width(1, 2), width(2, 4)].join()`, "1,2,2"},
	} {
		s := run(t, sharp)
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
		s.quiet()
	}
}

func TestAScriptReadsTheReadersOffsetsInTheTextAsWritten(t *testing.T) {
	s := run(t, sharp)
	s.layout()

	doc := s.page.Doc
	text := s.page.Tree.Node(webdom.FirstChild(s.page.Tree.ByID("p")))
	doc.Select(ui.Position{Node: text, Offset: 1}, ui.Position{Node: text, Offset: 4})
	if got := s.eval(`[chosen.anchorOffset, chosen.focusOffset, chosen].join()`); got != "1,3,SSB" {
		t.Errorf("the script reads %q of what the reader selected", got)
	}
}

func TestAScriptReadsWhatTheReaderSelected(t *testing.T) {
	s := run(t, selectionPage)
	s.eval(`chosen.selectAllChildren(second)`)

	doc := s.page.Doc
	text := s.page.Tree.Node(webdom.FirstChild(s.page.Tree.ByID("bold")))
	doc.Select(ui.Position{Node: text, Offset: 3}, ui.Position{Node: text, Offset: 1})
	if got := s.eval(`[ends(), chosen, chosen.direction].join(" ")`); got != "two|3|two|1 wo backward" {
		t.Errorf("the script reads %q of what the reader selected", got)
	}

	doc.ClearSelection()
	if got := s.eval(`chosen.rangeCount`); got != "0" {
		t.Errorf("the script reads %s ranges once the reader let the selection go, want 0", got)
	}
}

func TestAPageHearsOfItsSelection(t *testing.T) {
	const counted = selectionPage + `<script>
		let heard = 0, byHandler = 0;
		document.addEventListener("selectionchange", () => heard++);
		document.onselectionchange = () => byHandler++;
	</script>`
	const told = `[heard, byHandler].join()`

	s := run(t, counted)
	draw := s.window()
	frame := func() {
		for range 3 {
			draw()
			s.rt.Frame()
			time.Sleep(2 * time.Millisecond)
		}
	}
	s.eval(`chosen.selectAllChildren(second); chosen.selectAllChildren(bold); 0`)
	if got := s.eval(told); got != "0,0" {
		t.Errorf("the script that selects heard %s of it at once, want 0,0", got)
	}

	frame()
	if got := s.eval(told); got != "1,1" {
		t.Errorf("after two selections in one task the page heard %s, want 1,1", got)
	}

	s.eval(`chosen.selectAllChildren(bold); 0`)
	frame()
	if got := s.eval(told); got != "1,1" {
		t.Errorf("after the same selection again the page heard %s, want 1,1", got)
	}

	text := s.page.Tree.Node(webdom.FirstChild(s.page.Tree.ByID("bold")))
	s.page.Doc.Select(ui.Position{Node: text, Offset: 0}, ui.Position{Node: text, Offset: 2})
	frame()
	if got := s.eval(told + ` + " " + chosen`); got != "2,2 tw" {
		t.Errorf("after the reader selected the page heard %q, want 2,2 tw", got)
	}

	s.page.Doc.ClearSelection()
	frame()
	if got := s.eval(told); got != "3,3" {
		t.Errorf("after the reader let the selection go the page heard %s, want 3,3", got)
	}
}
