package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"math"
	"testing"
	"time"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/look"
)

// fallenBack is how wide text is in the font of like, laid out by a
// Document that falls back to the machine's faces for the characters
// its own lack. It skips t where the machine has no face for them: the
// width stays the one of a Document without the fallback.
func fallenBack(t *testing.T, doc *ui.Document, like *ui.Node, text string) float32 {
	t.Helper()
	font := ""
	for _, name := range []string{"font-family", "font-size", "font-weight", "font-style"} {
		value, _ := css.ComputedValue(doc, like, name)
		font += name + ": " + value + "; "
	}
	width := func(opts ...ui.DocumentOption) func() float32 {
		d := ui.NewDocument(append(opts, look.Default())...)
		span := html.Span(ui.Text(text), css.Style(font))
		if lang, ok := like.Attr("lang"); ok {
			span.SetAttr("lang", lang)
		}
		d.Body().Append(span)
		return func() float32 { d.Layout(geom.V2(800, 200)); return d.BorderBox(span).W }
	}
	alone := width()()
	fallen := width(ui.SystemFonts())
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if w := fallen(); w != alone {
			return w
		}
	}
	t.Skipf("this machine has no face drawing %q", text)
	return 0
}

func TestATabNamedInAScriptOfNoEngineFaceDrawsItsLetters(t *testing.T) {
	for _, c := range []struct{ name, lang, title string }{
		{"Arabic", "ar", "الصفحة الرئيسية"},
		{"Japanese", "ja", "日本語のメインページ"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := show(t)
			srv, _ := answers(t, map[string]answer{"/": typed("text/html",
				`<html lang="`+c.lang+`"><title>`+c.title+`</title><p>`+c.title)})
			s.visit(srv.URL + "/")
			if got := s.tabNames(); got != c.title {
				t.Fatalf("the tab is named %q, want %q", got, c.title)
			}
			name := s.strip[s.browser.Active].name
			css.AddSheet(s.doc, ".tab .name { flex: none; overflow: visible; }")
			want := fallenBack(t, s.doc, name, c.title)
			var got float32
			drawn := func() bool {
				got = s.doc.BorderBox(name).W
				return math.Abs(float64(got-want)) < 0.5
			}
			if s.framesUntil(drawn) {
				return
			}
			t.Errorf("the tab's name is %v wide, where the machine's faces draw it %v wide: its letters are missing",
				got, want)
		})
	}
}

func TestATabsNameIsInItsPagesLanguage(t *testing.T) {
	srv, _ := answers(t, map[string]answer{
		"/ja": typed("text/html", `<html lang="ja"><title>漢字</title>`),
		"/zh": {header: map[string]string{"Content-Type": "text/html", "Content-Language": "zh-Hans"},
			body: `<title>汉字</title>`},
		"/none": typed("text/html", `<title>漢字</title>`),
	})
	s := show(t)
	for _, c := range []struct{ path, lang string }{{"/ja", "ja"}, {"/zh", "zh-Hans"}, {"/none", ""}} {
		s.visit(srv.URL + c.path)
		for what, n := range map[string]*ui.Node{"strip": s.strip[s.browser.Active].name,
			"list": s.strip[s.browser.Active].listed} {
			if got, _ := n.Attr("lang"); got != c.lang {
				t.Errorf("in the %s the name of %s is in %q, want %q", what, c.path, got, c.lang)
			}
		}
	}
}
