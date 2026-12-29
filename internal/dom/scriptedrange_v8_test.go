//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

// A corner radius a script's typed OM sets below zero reads back as set, as Chrome's
// does, and the rest of a value past its property's range is held to 0 (ember's
// decision 0309).
//
//nolint:lll // a script is one line of its table
func TestARadiusAScriptSetsBelowZeroReadsBackAsSet(t *testing.T) {
	s := run(t, `<body style="margin: 0"><div id="box" style="width: 100px; height: 100px">box</div>`)
	for _, c := range []struct{ name, script, want string }{
		{"a percentage is kept", `box.attributeStyleMap.set("border-end-end-radius", CSS.percent(-3.14)); String(box.computedStyleMap().get("border-end-end-radius"))`, "-3.14%"},
		{"its specified value is a sum", `box.attributeStyleMap.get("border-end-end-radius").constructor.name + " " + box.style.borderEndEndRadius`, "CSSMathSum calc(-3.14%)"},
		{"a length is kept", `box.attributeStyleMap.set("border-top-left-radius", CSS.px(-30)); String(box.computedStyleMap().get("border-top-left-radius"))`, "-30px"},
		{"kept when another property is written", `box.style.color = "red"; String(box.computedStyleMap().get("border-top-left-radius"))`, "-30px"},
		{"the text written in its place wins", `box.style.borderTopLeftRadius = "5px"; String(box.computedStyleMap().get("border-top-left-radius"))`, "5px"},
		{"a script writing the attribute forgets it", `box.attributeStyleMap.set("border-top-left-radius", CSS.px(-30)); box.setAttribute("style", box.getAttribute("style")); String(box.computedStyleMap().get("border-top-left-radius"))`, "0px"},
		{"so does one writing it by namespace", `box.attributeStyleMap.set("border-top-left-radius", CSS.px(-30)); box.setAttributeNS(null, "style", box.getAttribute("style")); box.style.color = "red"; String(box.computedStyleMap().get("border-top-left-radius"))`, "0px"},
		{"or through its Attr node", `box.attributeStyleMap.set("border-top-left-radius", CSS.px(-30)); box.getAttributeNode("style").value = box.getAttribute("style"); box.style.color = "blue"; String(box.computedStyleMap().get("border-top-left-radius"))`, "0px"},
		{"removing it by namespace forgets it", `box.attributeStyleMap.set("border-top-left-radius", CSS.px(-30)); box.removeAttributeNS(null, "style"); box.style.borderTopLeftRadius = "calc(-30px)"; box.style.width = "100px"; box.style.height = "100px"; String(box.computedStyleMap().get("border-top-left-radius"))`, "0px"},
		{"a width below zero is held to 0", `box.attributeStyleMap.set("width", CSS.px(-30)); String(box.computedStyleMap().get("width"))`, "0px"},
		{"the corner is drawn square", `box.attributeStyleMap.set("width", CSS.px(100)); box.attributeStyleMap.set("border-end-end-radius", CSS.px(-30)); document.elementFromPoint(99, 99) === box`, "true"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}
