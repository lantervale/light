package devtools_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/google/pprof/profile"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/profiler"
)

// stack is a sample of a CPU profile: the functions, the innermost
// first, and the time it was seen for.
type stack struct {
	spent time.Duration
	names []string
}

// loadProfile shows a recording of one frame whose CPU profile holds
// stacks, as a .pprof opened would.
func (s *shown) loadProfile(stacks ...stack) {
	s.t.Helper()
	p := &profile.Profile{
		SampleType: []*profile.ValueType{{Type: "cpu", Unit: "nanoseconds"}},
		PeriodType: &profile.ValueType{Type: "cpu", Unit: "nanoseconds"},
	}
	functions := map[string]*profile.Function{}
	for _, taken := range stacks {
		var at []*profile.Location
		for _, name := range taken.names {
			f := functions[name]
			if f == nil {
				f = &profile.Function{ID: uint64(len(functions) + 1), Name: name}
				functions[name] = f
				p.Function = append(p.Function, f)
			}
			l := &profile.Location{ID: uint64(len(p.Location) + 1), Line: []profile.Line{{Function: f}}}
			p.Location = append(p.Location, l)
			at = append(at, l)
		}
		p.Sample = append(p.Sample, &profile.Sample{Location: at, Value: []int64{int64(taken.spent)}})
	}
	var cpu bytes.Buffer
	if err := p.Write(&cpu); err != nil {
		s.t.Fatal(err)
	}
	saved, err := profiler.Save(cpu.Bytes(), &profiler.Recording{Frames: []profiler.Frame{{At: ms(16), Took: ms(9)}}})
	if err != nil {
		s.t.Fatal(err)
	}
	if err := s.recorder.Load(saved); err != nil {
		s.t.Fatal(err)
	}
	s.panel.Refresh()
	s.frame()
	s.frame()
}

// clickNode clicks the middle of n.
func (s *shown) clickNode(n *ui.Node) {
	s.t.Helper()
	box, ok := s.doc.BoxOf(n)
	if !ok {
		s.t.Fatal("the element clicked is not shown")
	}
	s.clickAt(box.Center())
}

// clickAt presses and lets go of the main button at at.
func (s *shown) clickAt(at geom.Vec2) {
	s.in.SetMouse(at)
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, true)
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, false)
	s.frame()
	s.frame()
}

// treeRow is the row of the Go call tree that names fn, and its place.
func (s *shown) treeRow(fn string) (*ui.Node, int) {
	s.t.Helper()
	for i, row := range s.node("dt-perf-tree").Children()[1:] {
		if strings.HasSuffix(row.Text(), fn) {
			return row, i
		}
	}
	return nil, -1
}

func TestTheGoCallTreeIndentsEachCallUnderItsCallerAndOpensAndFoldsIt(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.loadProfile(
		stack{30 * time.Millisecond, []string{"ui.paint", "ui.draw", "app.main"}},
		stack{20 * time.Millisecond, []string{"ui.layout", "ui.draw", "app.main"}},
		stack{40 * time.Millisecond, []string{"script.call", "app.main"}},
		stack{10 * time.Millisecond, []string{"app.main"}},
	)
	s.click("dt-perf-pane-go")
	rows := s.texts("dt-perf-tree")
	want := []string{"SelfTotal%Function", "10.0 ms100.0 ms100.0▾app.main", "0.0 ms50.0 ms50.0▾ui.draw",
		"30.0 ms30.0 ms30.0ui.paint", "20.0 ms20.0 ms20.0ui.layout", "40.0 ms40.0 ms40.0script.call"}
	if strings.Join(rows, "|") != strings.Join(want, "|") {
		t.Fatalf("the tree reads\n%s\nwant\n%s", strings.Join(rows, "\n"), strings.Join(want, "\n"))
	}
	draw, _ := s.treeRow("draw")
	paint, _ := s.treeRow("paint")
	if indent(s, draw) >= indent(s, paint) {
		t.Fatal("a call is not indented under its caller")
	}
	s.clickNode(draw)
	if _, at := s.treeRow("paint"); at >= 0 {
		t.Fatalf("a click on draw does not fold it: %q", s.texts("dt-perf-tree"))
	}
	draw, _ = s.treeRow("draw")
	if !strings.Contains(draw.Text(), "▸ui.draw") {
		t.Fatalf("a folded call reads %q", draw.Text())
	}
	s.clickNode(draw)
	if _, at := s.treeRow("paint"); at < 0 {
		t.Fatal("a second click does not open it again")
	}
	s.clean()
}

// indent is where the name of a row of the call tree begins.
func indent(s *shown, row *ui.Node) float32 {
	name := row.Children()[3].Children()[1]
	box, _ := s.doc.BoxOf(name)
	return box.X
}

func TestACallUnderAHalfPercentOfTheProfileIsLeftOut(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.loadProfile(
		stack{1000 * time.Millisecond, []string{"app.main"}},
		stack{4 * time.Millisecond, []string{"app.tiny", "app.main"}},
	)
	s.click("dt-perf-pane-go")
	if _, at := s.treeRow("tiny"); at >= 0 {
		t.Fatalf("a call of 0.4%% is listed: %q", s.texts("dt-perf-tree"))
	}
}
