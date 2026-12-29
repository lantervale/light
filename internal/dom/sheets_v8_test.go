//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/internal/dom"
)

// styledPage is a box 100 wide by the page's own style element, for
// scripts to style otherwise.
const styledPage = `<head><style id="own">#box { width: 100px; height: 10px; }</style></head>
	<body style="margin: 0"><div id="box" class="box">box</div>`

// boxWidth is how wide the page's box is laid out, a frame after what
// scripts did.
func (s *scripted) boxWidth() float32 {
	s.t.Helper()
	s.rt.Frame()
	s.layout()
	return s.page.Doc.BorderBox(s.byID("box")).W
}

func (s *scripted) wide(want float32, when string) {
	s.t.Helper()
	if got := s.boxWidth(); got != want {
		s.t.Errorf("%s: the box is %v wide, want %v", when, got, want)
	}
}

func TestAStyleElementAScriptAddsIsApplied(t *testing.T) {
	s := run(t, styledPage+`<script>
		var added = document.createElement("style");
		added.textContent = "#box { width: 200px }";
		document.head.appendChild(added);</script>`)
	s.wide(200, "a style element appended to the head")

	s.eval(`added.textContent = "#box { width: 210px }"`)
	s.wide(210, "its textContent set")
	s.eval(`added.appendChild(document.createTextNode(" #box { width: 220px }"))`)
	s.wide(220, "a text node appended to it")
	s.eval(`added.firstChild.data = "#box { width: 225px }"`)
	s.wide(220, "its first text node changed, the second still after it")
	s.eval(`added.innerHTML = "#box { width: 230px }"`)
	s.wide(230, "its innerHTML set")
	s.eval(`added.media = "(min-width: 5000px)"`)
	s.wide(100, "its media set to one that does not hold")
	s.eval(`added.removeAttribute("media")`)
	s.wide(230, "its media removed")

	s.eval(`added.remove()`)
	s.wide(100, "the element removed")
	s.eval(`document.body.appendChild(added)`)
	s.wide(230, "the element put back, in the body")
	s.eval(`added.type = "text/plain"`)
	s.wide(100, "a style element of another type styles nothing")
	s.quiet()
}

//nolint:lll // a script is one line of its table
func TestStyleElementsCascadeInThePagesOrder(t *testing.T) {
	s := run(t, styledPage+`<script>
		var early = document.createElement("style");
		early.textContent = "#box { width: 200px }";
		document.head.insertBefore(early, own);
		var late = document.createElement("style");
		late.textContent = "#box { width: 300px }";
		document.head.appendChild(late);</script>`)
	s.wide(300, "the last style element of the page wins")
	s.eval(`late.remove()`)
	s.wide(100, "one put before the page's own loses to it")
	s.eval(`document.head.appendChild(early)`)
	s.wide(200, "moved after the page's own, it wins")
	s.eval(`document.head.insertBefore(early, own); own.sheet.insertRule("#box { width: 150px }", 1)`)
	s.wide(150, "moved back before it, it loses again, to a rule added to the page's own meanwhile")
	if got := s.eval(`[...document.styleSheets].map((sheet) => sheet.ownerNode.id || "early").join()`); got != "early,own" {
		t.Errorf("document.styleSheets are %s", got)
	}
	s.quiet()
}

func TestThePagesOwnStyleElementIsEditedAndRemovedByAScript(t *testing.T) {
	s := run(t, styledPage)
	s.wide(100, "as loaded")
	s.eval(`own.textContent = "#box { width: 140px }"`)
	s.wide(140, "its text changed")
	s.eval(`own.remove()`)
	if got := s.boxWidth(); got != 800 {
		t.Errorf("the page's style element removed, the box is %v wide, want the page's 800", got)
	}
	s.quiet()
}

func TestANestedRuleIsOneRuleOfItsSheet(t *testing.T) {
	s := run(t, `<head><style id="own">body { margin: 0; .box { width: 120px; } }</style></head>
		<body><div id="box" class="box">box</div>`)
	s.wide(120, "a rule nested in the page's own")
	if got := s.eval(`own.sheet.cssRules.length + " " + own.sheet.cssRules[0].selectorText`); got != "1 body" {
		t.Errorf("the sheet's rules are %q", got)
	}
	s.eval(`own.sheet.insertRule("#box { & { width: 60px; } }", 1)`)
	s.wide(60, "a nested rule inserted")
	if got := s.eval(`own.sheet.cssRules.length`); got != "2" {
		t.Errorf("with a nested rule inserted the sheet has %s rules", got)
	}
	s.eval(`own.sheet.deleteRule(1)`)
	s.wide(120, "the nested rule deleted")
}

//nolint:lll // a script is one line of its table
func TestRulesAreInsertedAndDeletedThroughASheet(t *testing.T) {
	s := run(t, styledPage+`<script>var sheet = own.sheet;</script>`)
	for _, c := range []struct{ name, script, want string }{
		{"a style element has a sheet", `sheet instanceof CSSStyleSheet && own.sheet === sheet && sheet.ownerNode === own`, "true"},
		{"its rules", `sheet.cssRules.length + " " + sheet.cssRules[0].cssText + " " + sheet.rules.item(0).selectorText`,
			"1 #box { width: 100px; height: 10px; } #box"},
		{"a rule's style", `sheet.cssRules[0].style.width + sheet.cssRules[0].style.getPropertyValue("height")`, "100px10px"},
		{"a rule is a CSSStyleRule", `sheet.cssRules[0] instanceof CSSStyleRule && sheet.cssRules[0].type === CSSRule.STYLE_RULE &&
			sheet.cssRules[0].parentStyleSheet === sheet`, "true"},
		{"insertRule answers the index", `sheet.insertRule("#box { width: 250px }", 1)`, "1"},
		{"insertRule defaults to the first place", `sheet.insertRule(".none { color: red }") + " " + sheet.cssRules[0].selectorText +
			" " + sheet.cssRules.length`, "0 .none 3"},
		{"the list is live", `(list => { sheet.insertRule("@media (min-width: 1px) { .a { color: red } }", 3);
			return list.length + " " + (list[3] instanceof CSSMediaRule) + " " + list[3].media.mediaText + " " +
			list[3].cssRules[0].selectorText })(sheet.cssRules)`, "4 true (min-width: 1px) .a"},
		{"a rule no browser reads throws", `try { sheet.insertRule("#box { width: 1px") } catch (e) { e.name + (e instanceof DOMException) }`,
			"SyntaxErrortrue"},
		{"two rules at once throw", `try { sheet.insertRule("a { } b { }") } catch (e) { e.name }`, "SyntaxError"},
		{"an index past the end throws", `try { sheet.insertRule("a { }", 9) } catch (e) { e.name }`, "IndexSizeError"},
		{"a property ui does not know is taken", `sheet.insertRule("#box { -x-unknown: 1; height: 33px }", sheet.cssRules.length)`, "4"},
		{"deleteRule out of range throws", `try { sheet.deleteRule(9) } catch (e) { e.name }`, "IndexSizeError"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.wide(250, "a rule inserted after the page's own")
	if got := s.page.Doc.BorderBox(s.byID("box")).H; got != 33 {
		t.Errorf("the box is %v high, want 33", got)
	}
	s.eval(`sheet.deleteRule(2)`)
	s.wide(100, "the rule deleted")
	s.eval(`sheet.cssRules[1].style.width = "175px"`)
	s.wide(175, "a rule's style changed")
	s.eval(`sheet.cssRules[1].style.setProperty("width", "176px", "important")`)
	s.wide(176, "a rule's style set with setProperty")
	s.eval(`sheet.cssRules[1].selectorText = ".elsewhere"`)
	if got := s.boxWidth(); got != 800 {
		t.Errorf("a rule's selector changed, the box is %v wide, want the page's 800", got)
	}
	s.eval(`sheet.cssRules[2].insertRule("#box { width: 180px !important }", 1)`)
	s.wide(180, "a rule inserted in a media rule")
	s.eval(`sheet.cssRules[2].cssRules[1].style.width = "181px"`)
	s.wide(181, "a rule's style in a media rule changed")
	s.eval(`sheet.cssRules[2].deleteRule(1); sheet.cssRules[2].cssRules[0].selectorText = "#box"; sheet.cssRules[2].cssRules[0].style.cssText = "width: 190px !important"`)
	s.wide(190, "a rule of a media rule rewritten")
	s.eval(`sheet.disabled = true`)
	if got := s.boxWidth(); got != 800 {
		t.Errorf("the sheet disabled, the box is %v wide, want the page's 800", got)
	}
	s.eval(`sheet.disabled = false`)
	s.wide(190, "the sheet enabled again")
	if got := s.eval(`own.textContent = "#box { width: 120px }"; own.sheet === sheet && sheet.cssRules.length + sheet.cssRules[0].cssText`); got != "1#box { width: 120px; }" {
		t.Errorf("the element's text set, its sheet says %q", got)
	}
	if got := s.eval(`(e => e.sheet)(document.createElement("style"))`); got != "null" {
		t.Errorf("a style element out of the page has the sheet %s", got)
	}
	for _, m := range s.console {
		if m.Level == "error" {
			t.Errorf("the console says %s", m.Text)
		}
	}
}

func TestALinkAScriptAddsIsFetchedAndApplied(t *testing.T) {
	s := &scripted{t: t, answers: map[string]dom.Response{
		"https://site.test/dir/wide.css":  {Status: 200, StatusText: "200 OK", Text: `#box { width: 300px }`},
		"https://site.test/dir/wider.css": {Status: 200, StatusText: "200 OK", Text: `#box { width: 400px }`},
	}}
	s.start(styledPage+`<script>var said = [];
		var link = document.createElement("link");
		link.rel = "stylesheet";
		link.href = "wide.css";
		link.onload = () => said.push("load " + link.sheet.cssRules.length + " " + link.sheet.href);
		link.onerror = () => said.push("error");
		document.head.appendChild(link);
		said.push("sheet " + link.sheet);</script>`, dom.Host{})
	s.frames("the link's load", func() bool { return strings.HasPrefix(s.eval(`said.join()`), "sheet null,load") })
	if got := s.eval(`said.join()`); got != "sheet null,load 1 https://site.test/dir/wide.css" {
		t.Errorf("the link told %q", got)
	}
	s.wide(300, "a linked sheet added by a script")
	if len(s.fetched) != 1 || !s.fetched[0].Sheet || s.fetched[0].Address != "https://site.test/dir/wide.css" {
		t.Errorf("the page fetched %+v", s.fetched)
	}

	s.eval(`link.media = "(max-width: 10px)"`)
	s.wide(100, "the link's media set to one that does not hold")
	s.eval(`link.media = "all"`)
	s.wide(300, "the link's media set to all")
	s.eval(`link.disabled = true`)
	s.wide(100, "the link disabled")
	s.eval(`link.disabled = false`)
	s.frames("the link's sheet again", func() bool { return s.boxWidth() == 300 })

	s.eval(`said.length = 0; link.href = "wider.css"`)
	s.frames("the link's second load", func() bool { return s.eval(`said.join()`) != "" })
	s.wide(400, "the link's href changed")

	s.eval(`said.length = 0; link.href = "missing.css"`)
	s.frames("the link's error", func() bool { return s.eval(`said.join()`) == "error" })
	s.wide(400, "a sheet that did not load leaves the one before")
	s.eval(`link.remove()`)
	s.wide(100, "the link removed")
	if !strings.Contains(s.said(), "A stylesheet was not loaded") {
		t.Errorf("the console says %q", s.said())
	}
}

//nolint:lll // a script is one line of its table
func TestComputedStylesAreThoseUIComputed(t *testing.T) {
	s := run(t, `<head><style>
		body { margin: 0; color: #336699; font-size: 20px; }
		#box { width: 50%; padding: 1em; display: flex; position: relative; --accent: #ff0000; background-color: var(--accent);
			border: 2px solid rgba(0, 0, 0, 0.5); opacity: 0.5; z-index: 3; }
		.hidden { display: none; }
		</style></head><body><div id="box" class="box" style="margin-top: 4px"><span id="in">in</span></div>
		<p id="gone" class="hidden">gone</p>`)
	for _, c := range []struct{ name, script, want string }{
		{"a declared keyword", `getComputedStyle(box).display + " " + getComputedStyle(box).position`, "flex relative"},
		{"an inherited colour, as rgb()", `getComputedStyle(document.getElementById("in")).color`, "rgb(51, 102, 153)"},
		{"a length in px", `getComputedStyle(box).paddingLeft + " " + getComputedStyle(box).getPropertyValue("padding-top")`, "20px 20px"},
		{"the style attribute", `getComputedStyle(box).marginTop`, "4px"},
		{"a var() replaced", `getComputedStyle(box).backgroundColor`, "rgb(255, 0, 0)"},
		{"a custom property", `getComputedStyle(box).getPropertyValue("--accent").trim()`, "#ff0000"},
		{"a width as laid out", `getComputedStyle(box).width + " " + getComputedStyle(box).height`, "400px 23px"},
		{"numbers", `getComputedStyle(box).opacity + " " + getComputedStyle(box).zIndex`, "0.5 3"},
		{"an initial value", `getComputedStyle(document.getElementById("in")).position + " " + getComputedStyle(box).float`, "static none"},
		{"display: none", `getComputedStyle(gone).display`, "none"},
		{"font size", `getComputedStyle(box).fontSize`, "20px"},
		{"a class a script adds is read at once", `gone.className = ""; getComputedStyle(gone).display`, "block"},
		{"a style a script sets is read at once", `box.style.display = "grid"; getComputedStyle(box).display`, "grid"},
		{"a sheet a script adds is read at once", `(e => { e.textContent = "#in { position: absolute }";
			document.head.appendChild(e); return getComputedStyle(document.getElementById("in")).position })(
			document.createElement("style"))`, "absolute"},
		{"an element a script made is read at once", `(made => made.map(e => getComputedStyle(e).display).join(" "))(
			["div", "span", "p"].map(tag => document.body.appendChild(document.createElement(tag))).map((e, i) => {
				if (i === 2) e.className = "hidden"; return e }))`, "block inline none"},
		{"the properties are listed", `(cs => cs.length > 50 && cs.item(0) !== "" && Object.keys(cs).includes("display"))(
			getComputedStyle(box))`, "true"},
		{"an unknown property", `getComputedStyle(box).getPropertyValue("no-such-thing")`, ""},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.eval(`box.style.boxSizing = "border-box"`)
	s.layout()
	if got := s.eval(`getComputedStyle(box).width`); got != "400px" {
		t.Errorf("a box sized by its border is %s wide once laid out again, want 400px", got)
	}
	s.quiet()
}

//nolint:lll // a script is one line of its table
func TestAPseudoElementsComputedStyleIsItsOwn(t *testing.T) {
	s := run(t, `<head><style>
		body { color: #336699; font-size: 20px; }
		#item::marker { font-size: 1.5em; color: rgb(0, 100, 200); position: absolute; }
		#item::first-line { background-color: rgb(10, 20, 30); }
		#item::before { content: "a"; padding-left: 3px; }
		</style></head><body><ul><li id="item">item</li></ul>`)
	for _, c := range []struct{ name, script, want string }{
		{"a property ::marker takes", `getComputedStyle(item, "::marker").fontSize`, "30px"},
		{"a colour, as rgb()", `getComputedStyle(item, "::marker").color`, "rgb(0, 100, 200)"},
		{"a property ::marker does not take", `getComputedStyle(item, "::marker").position`, "static"},
		{"an inherited property", `getComputedStyle(item, "::first-line").color`, "rgb(51, 102, 153)"},
		{"one colon for the old four", `getComputedStyle(item, ":first-line").backgroundColor`, "rgb(10, 20, 30)"},
		{"by getPropertyValue", `getComputedStyle(item, "::before").getPropertyValue("padding-left")`, "3px"},
		{"what ui computes on the element alone", `getComputedStyle(item, "::first-line").getPropertyValue("--none") + getComputedStyle(item, "::first-line").margin`, "0px"},
		{"a pseudo-element named wrong", `["::marker:", ":marker", "::highlight()", "::nothing", "before"].map(p => getComputedStyle(item, p).color).join()`, ",,,,"},
		{"a highlight", `getComputedStyle(item, "::highlight(mark)").color`, "rgb(51, 102, 153)"},
		{"no pseudo-element", `getComputedStyle(item, null).position + " " + getComputedStyle(item, "").fontSize`, "static 20px"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}

func TestAComputedStylesNamesAreNotAskedForAtEachRead(t *testing.T) {
	s := run(t, `<head><style>#box { --tint: red; }</style></head><body><div id="box"></div>`)
	read := `(cs => { const names = []; for (let i = 0; i < cs.length; ++i) names.push(cs.item(i)); return names })`

	listed := read + `(getComputedStyle(box)).join()`
	keys := `Object.keys(getComputedStyle(box)).join()`
	if got := s.eval(listed + " === " + keys); got != "true" {
		t.Errorf("length and item list %s the names ownKeys does", got)
	}

	start := time.Now()
	s.eval(`(cs => { for (let round = 0; round < 10; ++round) ` + read + `(cs) })(getComputedStyle(box))`)
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("ten reads of every property took %v: the names are asked for at each read", took)
	}

	s.eval(`window.cs = getComputedStyle(box); window.before = cs.length; box.style.setProperty("--more", "1")`)
	s.frames("a custom property set in an earlier task listed", func() bool {
		return s.eval(`String(cs.length === before + 1)`) == "true"
	})
	s.quiet()
}

func TestAComputedStylesNamesFollowAChangeInTheSameTask(t *testing.T) {
	s := run(t, `<head><style>#box { --tint: red; } .more { --wide: 1 }</style></head><body><div id="box"></div>`)
	listed := `(cs => { const names = []; for (let i = 0; i < cs.length; ++i) names.push(cs.item(i)); return names })`

	for _, c := range []struct{ change, name string }{
		{`box.style.setProperty("--own", "2")`, "--own"},
		{`box.classList.add("more")`, "--wide"},
		{`document.styleSheets[0].insertRule("#box { --ruled: 3 }", 0)`, "--ruled"},
	} {
		script := `(() => { const cs = getComputedStyle(box); const before = cs.length; ` + c.change + `;
			return [cs.length === before + 1, ` + listed + `(cs).includes("` + c.name + `"),
			Object.keys(cs).includes("` + c.name + `")].join(); })()`
		if got := s.eval(script); got != "true,true,true" {
			t.Errorf("after %s in the same task, length grew, item and the keys list %s: %s", c.change, c.name, got)
		}
	}
	s.quiet()
}

//nolint:lll // a script is one line of its table
func TestASelectorTextIsWrittenAsUIWritesIt(t *testing.T) {
	s := run(t, `<head><style id="sheet">li:nth-child( +n + 7 )   >   .x , p::before { color: red }</style></head><body><ul><li>item</li></ul>`)
	for _, c := range []struct{ name, script, want string }{
		{"a sheet's rule", `sheet.sheet.cssRules[0].selectorText`, "li:nth-child(n+7) > .x, p::before"},
		{"an inserted rule", `(s => { s.insertRule(":nth-of-type(odd){}", 0); return s.cssRules[0].selectorText })(sheet.sheet)`, ":nth-of-type(2n+1)"},
		{"a selector a script sets", `(r => { r.selectorText = "p:NTH-LAST-CHILD(2n + 0)"; return r.selectorText })(sheet.sheet.cssRules[0])`, "p:nth-last-child(2n)"},
		{"the rule's cssText follows", `sheet.sheet.cssRules[0].cssText`, "p:nth-last-child(2n) { }"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}

func TestAnElementsStyleAndClassesRestyleIt(t *testing.T) {
	s := run(t, styledPage+`<style>.wide { width: 300px !important } .box.on { min-height: 44px }</style>`)
	s.eval(`box.style.width = "150px"`)
	s.wide(150, "element.style set")
	s.eval(`box.classList.add("wide", "on")`)
	s.wide(300, "a class added")
	if got := s.page.Doc.BorderBox(s.byID("box")).H; got != 44 {
		t.Errorf("the box is %v high, want 44", got)
	}
	s.eval(`box.className = "box"; box.style.cssText = ""; box.removeAttribute("style")`)
	s.wide(100, "the class and the style removed")
	s.eval(`box.setAttribute("style", "width: 60px")`)
	s.wide(60, "the style attribute set")
	s.quiet()
}

//nolint:lll // a script is one line of its table
func TestAStyleKeepsOnlyTheValuesItsPropertyTakes(t *testing.T) {
	s := run(t, styledPage+`<style>@font-face { font-family: Own; src: url(own.woff) }</style>`)
	for _, c := range []struct{ name, script, want string }{
		{"a value the property takes", `box.style.width = "120px"; box.style.width`, "120px"},
		{"one it does not take keeps the last", `box.style.width = "red"; box.style.width`, "120px"},
		{"a function it cannot be", `box.style.borderLeftWidth = "min(1px, 2%)"; box.style.borderLeftWidth`, ""},
		{"setProperty", `box.style.setProperty("color", "12px"); box.style.getPropertyValue("color")`, ""},
		{"a value set as important", `box.style.color = "red !important"; box.style.color`, ""},
		{"an unknown property", `box.style.setProperty("no-such-thing", "1"); box.style.getPropertyValue("no-such-thing")`, ""},
		{"a shorthand", `box.style.margin = "1px 2px"; box.style.margin`, "1px 2px"},
		{"a custom property keeps any value", `box.style.setProperty("--any", "{ } 12 red"); box.style.getPropertyValue("--any")`, "{ } 12 red"},
		{"an element out of the page", `(e => { e.style.width = "red"; return e.style.width })(document.createElement("div"))`, ""},
		{"a rule's style", `(r => { r.style.width = "nonsense"; return r.style.width })(own.sheet.cssRules[0])`, "100px"},
		{"a font face keeps its descriptors", `(r => { r.style.setProperty("font-display", "swap"); return r.style.getPropertyValue("font-display") })(document.styleSheets[1].cssRules[0])`, "swap"},
		{"CSS.supports refuses important", `CSS.supports("color", "red !important")`, "false"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}

//nolint:lll // a script is one line of its table
func TestAStyleReadsItsValuesAsTheCSSOMWritesThem(t *testing.T) {
	s := run(t, styledPage)
	for _, c := range []struct{ name, script, want string }{
		{"a value serialized", `box.style.color = "#FFF"; box.style.color`, "rgb(255, 255, 255)"},
		{"a shorthand's longhand", `box.style.placeItems = "normal left"; box.style.alignItems + "|" + box.style.justifyItems`, "normal|left"},
		{"the shorthand itself", `box.style.placeItems`, "normal left"},
		{"a longhand set over its shorthand", `box.style.justifyItems = "center"; box.style.placeItems + "|" + box.style.alignItems + "|" + box.style.justifyItems`, "normal center|normal|center"},
		{"a shorthand set over its longhands", `box.style.margin = "1px 2px"; box.style.marginLeft = "3px"; box.style.margin = "4px"; box.style.marginLeft`, "4px"},
		{"a logical shorthand", `box.style.marginInline = "5px 6px"; box.style.marginInlineEnd`, "6px"},
		{"the longhands counted", `box.style.cssText = "margin: 1px; color: red"; box.style.length + " " + box.style[0] + " " + box.style[4]`, "5 margin-top color"},
		{"a shorthand's longhand removed", `box.style.removeProperty("margin-top"); box.style.margin + "|" + box.style.marginBottom`, "|1px"},
		{"a shorthand removed", `box.style.removeProperty("margin"); box.style.marginBottom + "|" + box.style.length`, "|1"},
		{"a custom property as written", `box.style.setProperty("--Any", "  {a}  b "); box.style.getPropertyValue("--Any")`, "{a}  b"},
		{"a priority other than important", `box.style.setProperty("width", "7px", "urgent"); box.style.width`, ""},
		{"a value undefined", `box.style.color = "white"; box.style.setProperty("color", undefined); box.style.color`, "white"},
		{"a value null", `box.style.setProperty("color", null); box.style.color`, ""},
		{"a priority null", `box.style.setProperty("color", "red", null); box.style.color`, "red"},
		{"a rule's style", `(r => { r.style.color = "#000"; return r.style.color })(own.sheet.cssRules[0])`, "rgb(0, 0, 0)"},
		{"a value read to six digits, in px as Chrome simplifies it", `box.style.fontSize = "16px"; box.style.width = "calc(4em + 2.6458333cm)"; box.style.width`, "calc(4em + 100px)"},
		{"a value computed from every digit written", `getComputedStyle(box).width`, "164px"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}

//nolint:lll // a script is one line of its table
func TestSheetsScriptsMakeAreAdopted(t *testing.T) {
	s := run(t, styledPage+`<script>
		var made = new CSSStyleSheet();
		made.replaceSync("#box { width: 260px }");
		var other = new CSSStyleSheet({ media: "(min-width: 1px)" });
		other.insertRule("#box { width: 270px }");</script>`)
	s.wide(100, "a sheet a script made styles nothing until adopted")
	s.eval(`document.adoptedStyleSheets = [made]`)
	s.wide(260, "a sheet adopted")
	s.eval(`document.adoptedStyleSheets = [...document.adoptedStyleSheets, other]`)
	s.wide(270, "a second one adopted after it")
	s.eval(`document.adoptedStyleSheets = [other, made]`)
	s.wide(260, "their order turned")
	s.eval(`document.head.appendChild(Object.assign(document.createElement("style"), { textContent: "#box { width: 280px }" }))`)
	s.wide(260, "an adopted sheet wins over a style element added after it")
	s.eval(`made.replace("#box { width: 290px }")`)
	s.wide(290, "replace")
	s.eval(`document.adoptedStyleSheets = []`)
	s.wide(280, "none adopted any more")
	for _, c := range []struct{ script, want string }{
		{`document.adoptedStyleSheets.length + " " + made.cssRules.length + " " + made.ownerNode + " " + other.media.mediaText`,
			"0 1 null (min-width: 1px)"},
		{`try { own.sheet.replaceSync("") } catch (e) { e.name }`, "NotAllowedError"},
		{`try { document.adoptedStyleSheets = [own.sheet] } catch (e) { e.name }`, "NotAllowedError"},
		{`[CSS.supports("display", "grid"), CSS.supports("display", "nonsense"), CSS.supports("(display: flex) and (not (display: nonsense))"),
			CSS.supports("no-such-property: 1"), CSS.escape("a:b")].join()`, `true,false,true,false,a\:b`},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s is %q, want %q", c.script, got, c.want)
		}
	}
	s.quiet()
}

func TestASheetWhoseElementLeftThePageKeepsItsRules(t *testing.T) {
	s := run(t, styledPage+`<script>
		var made = document.createElement("style");
		made.textContent = "#box { width: 200px }";
		document.head.append(made);
		var left = made.sheet;
		made.remove();</script>`)
	s.wide(100, "the element removed")
	for _, c := range []struct{ name, script, want string }{
		{"its rules", `left.cssRules.length + " " + left.cssRules[0].selectorText`, "1 #box"},
		{"no owner", `String(left.ownerNode)`, "null"},
		{"a rule inserted", `left.insertRule("#box { width: 300px }", 1); left.cssRules[1].style.width`, "300px"},
		{"a rule deleted", `left.deleteRule(0); left.cssRules.length + " " + left.cssRules[0].style.width`, "1 300px"},
		{"not the page's", `[...document.styleSheets].includes(left)`, "false"},
		{"the element's sheet is another", `document.head.append(made); made.sheet !== left`, "true"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.wide(200, "the element put back, with its own text")
}

// TestStyledComponentsRulesAreApplied does what styled-components does
// as a page starts: a style element in the head, its sheet read back,
// then a rule inserted for each component, hundreds of them, each at
// the end of its group; the rules a server sent are read from their
// element's text, inserted again, and the element removed.
func TestStyledComponentsRulesAreApplied(t *testing.T) {
	const components = 800
	var page, server strings.Builder
	for i := range components {
		fmt.Fprintf(&page, `<div id="c%d" class="sc-%d">%d</div>`, i, i, i)
	}
	for i := range 100 {
		fmt.Fprintf(&server, ".sc-%d{height:3px;}/*!sc*/\n", i)
	}
	s := run(t, `<head><style data-styled="true" data-styled-version="6.1.0">`+server.String()+`</style></head>
		<body style="margin: 0"><div id="box">box</div>`+page.String()+`<script>
		function getSheet(tag) {
			if (tag.sheet) return tag.sheet;
			for (const sheet of document.styleSheets) if (sheet.ownerNode === tag) return sheet;
			throw new Error("styled-components error #17: CSSStyleSheet could not be found on HTMLStyleElement");
		}
		function start() {
			const tag = document.createElement("style");
			tag.setAttribute("data-styled", "active");
			tag.appendChild(document.createTextNode(""));
			document.head.appendChild(tag);
			const sheet = getSheet(tag);
			let length = 0;
			const insert = (index, rule) => {
				try { sheet.insertRule(rule, index); length++; return true; } catch (e) { return false; }
			};
			const old = document.querySelector('style[data-styled="true"]');
			for (const rule of old.textContent.split("/*!sc*/\n").filter(Boolean)) insert(length, rule);
			old.parentNode.removeChild(old);
			for (let i = 0; i < `+fmt.Sprint(components)+`; i++) {
				insert(length, ".sc-" + i + "{width:" + (10 + i % 50) + "px;color:red;}");
				insert(Math.floor(length / 2), ".sc-" + i + ":hover{color:blue;}");
			}
			window.inserted = length;
			window.refused = insert(length, ".sc-0::-moz-thing{") === false;
			window.read = sheet.cssRules[0].cssText + " " + sheet.cssRules.length;
		}
		</script>`)
	began := cpu()
	s.eval(`start()`)
	inserting := cpu() - began

	began = cpu()
	s.rt.Frame()
	s.layout()
	frame := cpu() - began
	if got := s.eval(`inserted + " " + refused + " " + read`); got != "1700 true .sc-0 { height: 3px; } 1700" {
		t.Errorf("the page inserted %s", got)
	}
	for i, want := range map[int][2]float32{0: {10, 3}, 49: {59, 3}, 99: {59, 3}, 100: {10, 0}, 799: {59, 0}} {
		box := s.page.Doc.BorderBox(s.byID(fmt.Sprint("c", i)))
		if box.W != want[0] || want[1] != 0 && box.H != want[1] {
			t.Errorf("component %d is %v by %v, want %v by %v", i, box.W, box.H, want[0], want[1])
		}
	}
	t.Logf("1700 rules inserted by the script in %v of CPU, the frame after in %v", inserting, frame)
	if inserting > 2*time.Second || frame > 2*time.Second {
		t.Errorf("inserting the rules took %v of CPU, the frame after %v", inserting, frame)
	}
	s.quiet()
}

func TestThePagesOwnLinksAreEditedAndRemovedByAScript(t *testing.T) {
	s := &scripted{t: t, answers: map[string]dom.Response{
		"https://site.test/dir/wider.css": {Status: 200, StatusText: "200 OK", Text: `#box { width: 400px }`},
		"https://site.test/dir/print.css": {Status: 200, StatusText: "200 OK", Text: `#box { height: 77px }`},
	}}
	s.start(`<head><style>#box { width: 100px; height: 10px }</style>
		<link id="late" rel="stylesheet" href="print.css" media="print" onload="this.media = 'all'">
		<link id="own" rel="stylesheet" href="http://127.0.0.1:1/own.css"></head>
		<body style="margin: 0"><div id="box">box</div>`, dom.Host{})
	s.frames("the sheet a page loads late", func() bool { return s.page.Doc.BorderBox(s.byID("box")).H == 77 })
	s.wide(100, "as loaded")
	s.eval(`own.href = "wider.css"`)
	s.frames("the sheet of the link's new address", func() bool { return s.boxWidth() == 400 })
	if got := s.eval(
		`[...document.styleSheets].map((sheet) => sheet.ownerNode.id || "style").join()`,
	); got != "style,late,own" {
		t.Errorf("document.styleSheets are %s", got)
	}
	s.eval(`own.remove(); late.rel = "alternate stylesheet"`)
	s.wide(100, "the link removed")
	if got := s.page.Doc.BorderBox(s.byID("box")).H; got != 10 {
		t.Errorf("a link that is no stylesheet any more leaves the box %v high, want 10", got)
	}
}

func TestSizesAreReadAsLaidOutAtOnce(t *testing.T) {
	s := run(t, `<head><style>body { margin: 0 } .half { width: 50vw; height: 10vh }</style></head>
		<body><div id="box" style="width: 100px; height: 20px">box</div>`)
	for _, c := range []struct{ name, script, want string }{
		{"an element a script made", `(e => { document.body.appendChild(e); e.className = "half";
			return getComputedStyle(e).width + " " + e.offsetWidth })(document.createElement("div"))`, "400px 400"},
		{"markup a script set", `document.body.innerHTML = '<div id="made" style="width: 30px; height: 5px"></div>';
			getComputedStyle(made).width + " " + made.offsetHeight`, "30px 5"},
		{"a style a script changed", `made.style.width = "70px"; getComputedStyle(made).width + " " + made.offsetWidth`,
			"70px 70"},
		{"a sheet a script added", `document.head.appendChild(Object.assign(document.createElement("style"),
			{ textContent: "#made { height: 9px !important }" }));
			getComputedStyle(made).height + " " + made.offsetHeight`, "9px 9"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: read %q, want %q", c.name, got, c.want)
		}
	}
	s.quiet()
}

func TestAComputedStyleWorksItsMathFunctionsOut(t *testing.T) {
	s := run(t, `<body><div id="box" style="opacity: calc(log(1) + 0.5); z-index: round(up, 2.1);
		margin-left: calc(1px * pow(2, 3))">box</div>`)
	if got := s.eval(`(cs => [cs.opacity, cs.zIndex, cs.marginLeft, cs.getPropertyValue("opacity")].join(" "))(
		getComputedStyle(box))`); got != "0.5 3 8px 0.5" {
		t.Errorf("the computed style reads %q", got)
	}
	s.quiet()
}

//nolint:lll // a script is one line of its table
func TestCustomPropertiesAreRegisteredByScripts(t *testing.T) {
	s := run(t, `<body style="margin: 0"><div id="box">box</div>`)
	for _, c := range []struct{ name, script, want string }{
		{"a length's initial value", `CSS.registerProperty({ name: "--size", syntax: "<length>", inherits: false, initialValue: "calc(1in + 4px)" }); getComputedStyle(box).getPropertyValue("--size")`, "100px"},
		{"a value set computes as its type", `box.style.setProperty("--size", "2em"); getComputedStyle(box).getPropertyValue("--size")`, "32px"},
		{"the universal syntax by default", `CSS.registerProperty({ name: "--any", inherits: true }); getComputedStyle(box).getPropertyValue("--any")`, ""},
		{"a name registered twice", `try { CSS.registerProperty({ name: "--size", inherits: false, initialValue: "1px", syntax: "<length>" }) } catch (e) { e.name }`, "InvalidModificationError"},
		{"no custom property name", `try { CSS.registerProperty({ name: "size", inherits: false }) } catch (e) { e.name }`, "SyntaxError"},
		{"a syntax that does not parse", `try { CSS.registerProperty({ name: "--bad", syntax: "<lemon>", inherits: false, initialValue: "1" }) } catch (e) { e.name }`, "SyntaxError"},
		{"no initial value for a typed syntax", `try { CSS.registerProperty({ name: "--bare", syntax: "<length>", inherits: false }) } catch (e) { e.name }`, "SyntaxError"},
		{"an initial value that depends on the element", `try { CSS.registerProperty({ name: "--em", syntax: "<length>", inherits: false, initialValue: "1em" }) } catch (e) { e.name }`, "SyntaxError"},
		{"no inherits", `try { CSS.registerProperty({ name: "--loose" }) } catch (e) { e.name }`, "TypeError"},
		{"no definition", `try { CSS.registerProperty() } catch (e) { e.name }`, "TypeError"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}

//nolint:lll // a script is one line of its table
func TestAnAtPropertyRuleIsACSSPropertyRule(t *testing.T) {
	s := run(t, `<head><style>
		@property --size { initial-value: 0px; inherits: true; syntax: "<length>"; }
		@property --bare { }
		@property --tab\9 tab { syntax: "I\\ dent|none"; inherits: FALSE; initial-value: I\ dent; }
	</style></head><body></body>`)
	for _, c := range []struct{ name, script, want string }{
		{"its class", `document.styleSheets[0].cssRules[0].constructor.name + " " + document.styleSheets[0].cssRules[0].type`, "CSSPropertyRule 0"},
		{"its descriptors", `(r => [r.name, r.syntax, r.inherits, r.initialValue].join("|"))(document.styleSheets[0].cssRules[0])`, "--size|<length>|true|0px"},
		{"its text in the order of the descriptors", `document.styleSheets[0].cssRules[0].cssText`, `@property --size { syntax: "<length>"; inherits: true; initial-value: 0px; }`},
		{"descriptors missing", `(r => [r.syntax, r.inherits, r.initialValue, r.cssText].join("|"))(document.styleSheets[0].cssRules[1])`, `*|true||@property --bare { syntax: "*"; inherits: true; }`},
		{"escapes read", `(r => JSON.stringify([r.name, r.syntax, r.inherits]))(document.styleSheets[0].cssRules[2])`, `["--tab\ttab","I\\ dent|none",false]`},
		{"escapes written", `document.styleSheets[0].cssRules[2].cssText`, `@property --tab\9 tab { syntax: "I\\ dent|none"; inherits: false; initial-value: I\ dent; }`},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}

//nolint:lll // a script is one line of its table
func TestAStyleRuleWritesOnlyTheDeclarationsUITakes(t *testing.T) {
	s := run(t, `<head><style>
		#a { font-family: simple; color: nonsense; width: 10px !important }
		#b { color: nonsense }
		#c { color: red; & .d { color: blue } }
	</style></head><body></body>`)
	for _, c := range []struct{ name, script, want string }{
		{"a refused declaration left out", `document.styleSheets[0].cssRules[0].cssText`, "#a { font-family: simple; width: 10px !important; }"},
		{"no declaration left", `document.styleSheets[0].cssRules[1].cssText`, "#b { }"},
		{"a rule inserted", `(s => { s.insertRule("#e { font-family: a, 3b }", 0); return s.cssRules[0].cssText })(document.styleSheets[0])`, "#e { }"},
		{"its style the same", `document.styleSheets[0].cssRules[1].style.cssText`, "font-family: simple; width: 10px !important;"},
		{"a rule with rules in it kept as written", `document.styleSheets[0].cssRules[3].cssText.includes("& .d")`, "true"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}
