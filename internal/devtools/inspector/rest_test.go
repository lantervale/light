package inspector_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// rebuilt is how many of n frames find a pane made anew, step run
// before each.
func (s *shown) rebuilt(n int, step func(frame int)) int {
	s.t.Helper()
	first := func(id string) *ui.Node {
		kids := s.node(id).Children()
		if len(kids) == 0 {
			return nil
		}
		return kids[0]
	}
	count := 0
	for i := range n {
		rules, box, computed := first("dt-insp-rules"), first("dt-insp-box"), first("dt-insp-computed")
		step(i)
		s.frames(1)
		if rules != first("dt-insp-rules") || box != first("dt-insp-box") || computed != first("dt-insp-computed") {
			count++
		}
	}
	return count
}

func TestThePanesAreMadeAnewOnlyAsWhatTheyShowChanges(t *testing.T) {
	rest := func(*shown, int) {}
	scroll := func(s *shown, frame int) {
		page := s.page.Doc
		page.SetScroll(page.HTML(), geom.V2(0, float32(frame*5)))
	}
	for _, c := range []struct {
		name     string
		selected bool
		step     func(*shown, int)
	}{
		{"nothing selected, at rest", false, rest},
		{"nothing selected, the page scrolls", false, scroll},
		{"an element selected, at rest", true, rest},
		{"an element selected, the page scrolls", true, scroll},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := show(t, false)
			if c.selected {
				s.in.Select(s.card)
			}
			s.frames(20)
			if got := s.rebuilt(60, func(frame int) { c.step(s, frame) }); got != 0 {
				t.Errorf("the panes were made anew %d times in 60 frames", got)
			}
		})
	}
}

func TestThePanesFollowWhatTheElementBecomes(t *testing.T) {
	for name, change := range map[string]func(s *shown){
		"its size":          func(s *shown) { s.deep.SetText("a longer text of it") },
		"its class":         func(s *shown) { s.card.AddClass("chosen") },
		"an attribute":      func(s *shown) { s.card.SetAttr("data-kind", "vault") },
		"its inline style":  func(s *shown) { css.SetStyle(s.card, "width: 200px") },
		"a class above it":  func(s *shown) { s.page.Doc.Body().AddClass("night") },
		"another selection": func(s *shown) { s.in.Select(s.words) },
		"none selected":     func(s *shown) { s.in.Select(s.words.Children()[0]) },
	} {
		t.Run(name, func(t *testing.T) {
			s := show(t, false)
			s.in.Select(s.card)
			if name == "its size" {
				s.in.Select(s.deep)
			}
			s.frames(20)
			if got := s.rebuilt(20, func(frame int) {
				if frame == 0 {
					change(s)
				}
			}); got == 0 {
				t.Error("the panes show what the element was")
			}
		})
	}
}

func TestTheBoxIsPlacedInThePageHoweverItIsScrolled(t *testing.T) {
	s := show(t, false)
	s.in.Select(s.card)
	s.frames(20)
	const want = "300 × 60 at 20, 10 · static · border-box"
	place := func() string { return s.node("dt-insp-box-at").Text() }
	if got := place(); got != want {
		t.Fatalf("the box is %q, want %q", got, want)
	}

	page := s.page.Doc
	page.SetScroll(page.HTML(), geom.V2(0, 200))
	s.frames(20)
	if got := place(); got != want {
		t.Errorf("on a scrolled page the box is %q, want %q", got, want)
	}
	css.SetStyle(s.card, "position: fixed; top: 30px; left: 0")
	s.frames(20)
	const held = "300 × 60 at 20, 40 · fixed · border-box"
	if got := place(); got != held {
		t.Errorf("fixed, the box is %q, want %q", got, held)
	}
	css.SetStyle(s.card, "position: relative; top: 30px")
	s.frames(20)
	if got := place(); got != "300 × 60 at 20, 40 · relative · border-box" {
		t.Errorf("moved, the box is %q", got)
	}
}

func TestTheBoxFollowsWhatScrollsItInThePage(t *testing.T) {
	s := show(t, false)
	css.SetStyle(s.list, "height: 40px; overflow: auto")
	row := html.Li(ui.Text("a row"))
	s.list.Append(row, html.Li(css.Style("height: 400px"), ui.Text("a tall one")))
	s.frames(20)
	s.in.Select(row)
	s.frames(20)
	line := s.node("dt-insp-box-at")
	before := line.Text()

	s.page.Doc.SetScroll(s.list, geom.V2(0, 25))
	remade := s.rebuilt(20, func(int) {})
	after := s.node("dt-insp-box-at")
	if after.Text() == before {
		t.Errorf("scrolled in its list, the box is still %q", before)
	}
	if after != line || remade != 0 {
		t.Errorf("scrolled in its list, the panes were made anew %d times", remade)
	}
}
