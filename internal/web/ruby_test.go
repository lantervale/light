package web //nolint:testpackage // the builder is unexported

import "testing"

func TestAPagesRubyElementsAreRubies(t *testing.T) {
	doc, _ := built(t, `<p><ruby id="ruby"><rb id="rb">漢</rb><rp id="rp">(</rp><rt id="rt">kan</rt><rp>)</rp>`+
		`<rtc id="rtc"><rt>ji</rt></rtc></ruby></p>`, nil)
	for id, want := range map[string]string{"ruby": "ruby", "rb": "rb", "rp": "rp", "rt": "rt", "rtc": "rtc"} {
		if n := doc.ByID(id); n == nil || n.Tag().String() != want {
			t.Errorf("#%s is not a %s", id, want)
		}
	}
	if got, _ := doc.ComputedValue(doc.ByID("ruby"), "display"); got != "ruby" {
		t.Errorf("the ruby's display is %q", got)
	}
	if got, _ := doc.ComputedValue(doc.ByID("rt"), "display"); got != "ruby-text" {
		t.Errorf("the rt's display is %q", got)
	}
}
