//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // what a page holds is read by its own scripts

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// fieldsPage has a field of each kind, and tells what is in them and what it heard. The answers
// wanted of it are those of Chrome 158, where its cache of living pages is not used.
const fieldsPage = `<!DOCTYPE html><title>Fields</title><script>
	const heard = [];
	const inside = () => document.getElementById("a").value;
	addEventListener("load", () => heard.push("load " + inside()));
	addEventListener("pageshow", () => heard.push("pageshow " + inside()));
	for (const type of ["input", "change"]) addEventListener(type, (e) => heard.push(type + " " + e.target.id), true);
</script>
<form><input id="a" name="a" value="was"><input id="noname"><input id="off" autocomplete="off">
<input type="password" id="p">
<input type="checkbox" id="c"><input type="checkbox" id="c2" checked><input type="radio" name="r" id="r1">
<input type="radio" name="r" id="r2"><select id="s"><option>1<option>2<option>3</select>
<select id="m" multiple><option>1<option>2<option>3</select><textarea id="t">old</textarea><input type="range" id="g">
<input type="date" id="d"><input type="color" id="col" value="#000000"><input type="hidden" id="h" value="x">
<input id="e" autocomplete="cc-number"></form>
<form autocomplete="off"><input id="fo"></form><input id="free"><input id="twin"><input id="twin2">
<script>
	const made = document.createElement("input");
	made.id = "made";
	document.body.append(made);
	const texts = ["a", "noname", "off", "p", "t", "h", "e", "fo", "free", "twin2", "made"];
	const $ = (id) => document.getElementById(id);
	const fill = () => {
		for (const id of texts) $(id).value = "7";
		$("c").checked = true;
		$("c2").checked = false;
		$("r2").checked = true;
		$("s").selectedIndex = 1;
		$("m").options[2].selected = true;
		$("g").value = 80;
		$("d").value = "2026-01-02";
		$("col").value = "#ff0000";
	};
	const read = () => [...texts, "twin", "g", "d", "col", "s"].map((id) => id + "=" + $(id).value).join(" ") +
		" checked=" + ["c", "c2", "r1", "r2"].filter((id) => $(id).checked) +
		" m=" + [...$("m").selectedOptions].map((o) => o.value);
	const told = () => heard.join(", ");
</script>`

const (
	fieldsFilled = "a=7 noname=7 off= p= t=7 h=x e=7 fo= free=7 twin2=7 made=7 twin= g=80 d=2026-01-02 col=#ff0000 s=2 " +
		"checked=c,r2 m=3"
	fieldsNew = "a=was noname= off= p= t=old h=x e= fo= free= twin2= made= twin= g=50 d= col=#000000 s=1 checked=c2 m="
)

func fieldsAt(t *testing.T) (*shown, string) {
	t.Helper()
	srv, _ := answers(t, map[string]answer{
		"/fields": typed("text/html", fieldsPage),
		"/other":  typed("text/html", `<title>Other</title><script>made = 1</script>`),
	})
	s := showWith(t, Options{Downloads: t.TempDir(), ScriptBudget: waitAtMost})
	s.visit(srv.URL + "/fields")
	s.heardOfLoad()
	assert.Equal(t, fieldsNew, s.within("", `read()`))

	return s, srv.URL
}

// heardOfLoad is what the page heard, once it is shown.
func (s *shown) heardOfLoad() string {
	s.t.Helper()
	s.until("the page is shown", func() bool {
		live := s.session().scripts
		return live != nil && live.page == s.shownPage() && live.rt.Loaded()
	})
	s.frame()

	return s.within("", `told()`)
}

func TestBackGivesTheFieldsWhatWasLeftInThem(t *testing.T) {
	s, at := fieldsAt(t)
	s.does("", `fill()`)
	assert.Contains(t, s.within("", `read()`), "checked=c,r2 m=3")
	s.visit(at + "/other")

	s.goesBack()

	assert.Equal(t, "load was, pageshow 7", s.heardOfLoad(), "between the two, and with no event of their own")
	assert.Equal(t, fieldsFilled, s.within("", `read()`))
}

func TestReloadGivesTheFieldsNothing(t *testing.T) {
	s, _ := fieldsAt(t)
	s.does("", `fill()`)
	page := s.shownPage()

	s.click("reload")
	s.until("it is another page", func() bool { return s.shownPage() != nil && s.shownPage() != page })

	assert.Equal(t, "load was, pageshow was", s.heardOfLoad())
	assert.Equal(t, fieldsNew, s.within("", `read()`))
}

func TestAnAddressVisitedAgainHasEmptyFields(t *testing.T) {
	s, at := fieldsAt(t)
	s.does("", `fill()`)
	s.visit(at + "/other")

	s.visit(at + "/fields")

	s.heardOfLoad()
	assert.Equal(t, fieldsNew, s.within("", `read()`), "a new step is no way back")
}

func TestTheReadersOwnTextIsGivenBack(t *testing.T) {
	s, at := fieldsAt(t)
	s.clickAt(s.inPage("free"))
	s.types("cats")
	s.visit(at + "/other")

	s.goesBack()

	s.heardOfLoad()
	assert.Equal(t, "cats", s.within("", `$("free").value`))
}

func TestAPageWithoutScriptsIsGivenBackItsFields(t *testing.T) {
	srv, _ := answers(t, map[string]answer{
		"/plain": typed("text/html", `<!DOCTYPE html><title>Plain</title><form><input id="q" name="q"></form>`),
		"/other": typed("text/html", `<title>Other</title>`),
	})
	s := showWith(t, Options{Downloads: t.TempDir(), ScriptBudget: waitAtMost})
	s.visit(srv.URL + "/plain")
	page := s.shownPage()
	page.Doc.SetValue(page.Doc.ByID("q"), "cats")
	s.visit(srv.URL + "/other")
	delete(s.session().pages, srv.URL+"/plain")

	s.goesBack()
	s.until("the page is fetched anew", func() bool { return s.shownPage() != nil && s.shownPage() != page })
	s.frame()

	again := s.shownPage()
	assert.Equal(t, "cats", again.Doc.Value(again.Doc.ByID("q")))
	assert.Nil(t, s.session().refilling.page, "nothing holds the page any longer")
}
