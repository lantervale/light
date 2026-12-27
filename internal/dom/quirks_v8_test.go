//go:build v8

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	oldPage = `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.0 Transitional//EN">`
	tall    = `<style>body { margin: 0 }</style><div style="width:1000px;height:3000px"></div>`
)

func TestABodyAnswersForTheWindowInQuirksMode(t *testing.T) {
	const asked = `(e => [e.clientWidth, e.clientHeight, e.scrollWidth, e.scrollHeight, e.scrollLeft, e.scrollTop].join())`
	s := run(t, oldPage+tall)
	s.layout()
	s.eval(`document.body.scrollTop = 70`)
	s.layout()

	assert.Equal(t, "BackCompat", s.eval(`document.compatMode`))
	assert.Equal(t, "true", s.eval(`String(document.scrollingElement === document.body)`))
	assert.Equal(t, "800,600,1000,3000,0,70", s.eval(asked+`(document.body)`))
	assert.Equal(t, "70,0", s.eval(`[scrollY, document.documentElement.scrollTop].join()`))

	s.eval(`document.documentElement.scrollTop = 10; document.body.scrollBy(0, 5)`)
	s.layout()
	assert.Equal(t, "75", s.eval(`String(scrollY)`), "the html element scrolls nothing")
}

func TestThePageOfTodayAnswersByItsHtmlElement(t *testing.T) {
	s := run(t, "<!DOCTYPE html>"+tall)
	s.layout()
	s.eval(`document.documentElement.scrollTop = 70`)
	s.layout()

	assert.Equal(t, "CSS1Compat", s.eval(`document.compatMode`))
	assert.Equal(t, "true", s.eval(`String(document.scrollingElement === document.documentElement)`))
	assert.Equal(t, "70,0", s.eval(`[document.documentElement.scrollTop, document.body.scrollTop].join()`))
}

func TestAMadeDocumentIsInQuirksModeByItsDoctype(t *testing.T) {
	s := run(t, oldPage)
	const parsed = `new DOMParser().parseFromString('<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2//EN"><p>', "text/html")`

	assert.Equal(t, "BackCompat", s.eval(parsed+`.compatMode`))
	assert.Equal(t, "BackCompat", s.eval(parsed+`.cloneNode().compatMode`))
	assert.Equal(t, "BackCompat", s.eval(`document.cloneNode().compatMode`))
	assert.Equal(t, "CSS1Compat", s.eval(`document.implementation.createHTMLDocument().compatMode`))
}

func TestACellFollowsWhatAScriptMakesOfIt(t *testing.T) {
	const picture = `<img style="width:50px;height:20px">`
	s := run(t, oldPage+`<style>td { padding: 0 }</style>
		<table style="width:120px"><tr><td id="cell">`+picture+picture+picture+picture+picture+`</td></tr></table>
		<script>
			const cell = document.getElementById("cell");
			const whole = () => cell.offsetWidth >= 250;
		</script>`)
	for _, step := range []struct{ name, script, want string }{
		{"as written", ``, "true"},
		{"a word added", `cell.append("a word")`, "false"},
		{"the word emptied", `cell.lastChild.data = " "`, "true"},
		{"a word of a link", `cell.insertAdjacentHTML("beforeend", "<a>link</a>")`, "false"},
		{"the link taken out", `cell.lastChild.remove()`, "true"},
		{"a width given", `cell.style.width = "60px"`, "false"},
		{"the width taken back", `cell.removeAttribute("style")`, "true"},
		{"another style", `cell.style.color = "red"`, "true"},
	} {
		s.eval(step.script)
		s.layout()

		assert.Equal(t, step.want, s.eval(`String(whole())`), step.name)
	}

	assert.Equal(t, "color: red;", s.eval(`cell.getAttribute("style")`))
	assert.Equal(t, "color: red;", s.eval(`cell.style.cssText`))
	assert.Empty(t, s.eval(`cell.style.whiteSpace`))
	assert.Equal(t, "nowrap,nowrap,collapse", s.eval(`(style =>
		[style.whiteSpace, style.textWrapMode, style.whiteSpaceCollapse].join())(getComputedStyle(cell))`))
}

func TestACellLetGoWrapsAsItsStyleSays(t *testing.T) {
	const box = `<img style="width:50px;height:20px">`
	s := run(t, oldPage+`<table style="width:120px"><tr>
		<td id="cell" style="white-space: nowrap">`+box+box+box+`</td></tr></table>
		<script>const cell = document.getElementById("cell");</script>`)
	s.layout()

	s.eval(`cell.append("a few words that would wrap")`)
	s.layout()

	assert.Equal(t, "nowrap", s.eval(`getComputedStyle(cell).textWrapMode`))
}
