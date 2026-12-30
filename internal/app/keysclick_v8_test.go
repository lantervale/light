//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"testing"

	"github.com/lantervale/ember/input"
)

// keyed has one element of each kind a key may click, and tells of the
// events a key makes there. stop is the event a script prevents.
const keyed = `<title>Keys</title><button id="button">Button</button>
	<input type="button" id="inputbutton" value="Input">
	<form id="form"><button id="submit">Send</button><input type="checkbox" id="inform"></form>
	<input type="checkbox" id="checkbox"><input type="radio" id="radio" name="r"><a id="link" href="#there">Link</a>
	<details id="details"><summary id="summary">Summary</summary>More</details><p id="end">end</p>
	<script>const heard = [];
	let stop = "", away = "";
	for (const type of ["keydown", "keypress", "keyup", "click", "input", "change", "submit"]) {
		addEventListener(type, (e) => {
			heard.push(type + ":" + e.target.id + (type === "click" ? " " + e.detail + e.pointerType + e.isTrusted : ""));
			if (type === "submit" || type === stop) e.preventDefault();
			if (type === "keydown" && away) document.getElementById(away).focus();
		});
	}
	const ready = (id) => { document.getElementById(id).focus(); heard.length = 0; };
	const told = () => heard.splice(0).join(", ");</script>`

func keyedPage(t *testing.T) *shown {
	t.Helper()
	_, transport := framingOf(t, map[string]answer{"site.test/": page(keyed)})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
	s.visit("https://site.test/")
	s.running("")
	s.clickAt(s.inPage("end"))

	return s
}

func (s *shown) typesOn(id string, k input.Key) string {
	s.t.Helper()
	s.does("", `ready("`+id+`")`)
	s.frame()
	if k == input.KeySpace {
		s.in.AddText(' ')
	}
	s.press(k)
	s.frame()

	return s.within("", `told()`)
}

// The orders are Chrome 158's (light#460).
func TestEnterAndSpaceClickAsInChrome(t *testing.T) {
	const click = " 0true"
	enter, space := input.KeyEnter, input.KeySpace
	s := keyedPage(t)
	for _, c := range []struct {
		id   string
		key  input.Key
		want string
	}{
		{"button", enter, "keydown:button, keypress:button, click:button" + click + ", keyup:button"},
		{"inputbutton", enter, "keydown:inputbutton, keypress:inputbutton, click:inputbutton" + click +
			", keyup:inputbutton"},
		{"submit", enter, "keydown:submit, keypress:submit, click:submit" + click + ", submit:form, keyup:submit"},
		{"checkbox", enter, "keydown:checkbox, keypress:checkbox, keyup:checkbox"},
		{"radio", enter, "keydown:radio, keypress:radio, keyup:radio"},
		{"link", enter, "keydown:link, click:link" + click + ", keyup:link"},
		{"summary", enter, "keydown:summary, keypress:summary, click:summary" + click + ", keyup:summary"},
		{"button", space, "keydown:button, keypress:button, keyup:button, click:button" + click},
		{"inputbutton", space, "keydown:inputbutton, keypress:inputbutton, keyup:inputbutton, click:inputbutton" + click},
		{"submit", space, "keydown:submit, keypress:submit, keyup:submit, click:submit" + click + ", submit:form"},
		{"checkbox", space, "keydown:checkbox, keypress:checkbox, keyup:checkbox, click:checkbox" + click +
			", input:checkbox, change:checkbox"},
		{"radio", space, "keydown:radio, keypress:radio, keyup:radio, click:radio" + click + ", input:radio, change:radio"},
		{"link", space, "keydown:link, keypress:link, keyup:link"},
		{"summary", space, "keydown:summary, keypress:summary, keyup:summary, click:summary" + click},
	} {
		if got := s.typesOn(c.id, c.key); got != c.want {
			t.Errorf("key %d on %s:\n got %s\nwant %s", c.key, c.id, got, c.want)
		}
	}

	got := s.within("", `[document.getElementById("checkbox").checked, document.getElementById("radio").checked,
		document.getElementById("details").open, location.hash].join()`)
	if got != "true,true,false,#there" {
		t.Errorf("the keys left the page at %s", got)
	}
}

func TestAKeyPreventedClicksNothing(t *testing.T) {
	enter, space := input.KeyEnter, input.KeySpace
	for _, c := range []struct {
		id, stop string
		key      input.Key
		want     string
	}{
		{"button", "keydown", enter, "keydown:button, keyup:button"},
		{"button", "keypress", enter, "keydown:button, keypress:button, keyup:button"},
		{"button", "keyup", enter, "keydown:button, keypress:button, click:button 0true, keyup:button"},
		{"link", "keydown", enter, "keydown:link, keyup:link"},
		{"summary", "keypress", enter, "keydown:summary, keypress:summary, keyup:summary"},
		{"button", "keydown", space, "keydown:button, keyup:button"},
		{"button", "keypress", space, "keydown:button, keypress:button, keyup:button, click:button 0true"},
		{"button", "keyup", space, "keydown:button, keypress:button, keyup:button"},
		{"checkbox", "keyup", space, "keydown:checkbox, keypress:checkbox, keyup:checkbox"},
		{"checkbox", "click", space, "keydown:checkbox, keypress:checkbox, keyup:checkbox, click:checkbox 0true"},
		{"summary", "click", enter, "keydown:summary, keypress:summary, click:summary 0true, keyup:summary"},
		{"link", "click", enter, "keydown:link, click:link 0true, keyup:link"},
	} {
		s := keyedPage(t)
		s.does("", `stop = "`+c.stop+`"`)
		if got := s.typesOn(c.id, c.key); got != c.want {
			t.Errorf("key %d on %s, its %s prevented:\n got %s\nwant %s", c.key, c.id, c.stop, got, c.want)
		}
		left := s.within("", `[document.getElementById("checkbox").checked, document.getElementById("details").open,
			location.hash].join()`)
		if left != "false,false," {
			t.Errorf("key %d on %s, its %s prevented, left the page at %s", c.key, c.id, c.stop, left)
		}
	}
}

// Chrome 158 has a link follow the keydown it heard, and all else click by the keypress, which goes
// to what has the focus by then.
func TestEnterWhoseFocusMovesClicksWhatTookItButALink(t *testing.T) {
	for _, c := range [][3]string{
		{"button", "link", "keydown:button, keypress:link, keyup:link"},
		{"link", "button", "keydown:link, keypress:button, click:button 0true, keyup:button"},
		{"button", "inputbutton", "keydown:button, keypress:inputbutton, click:inputbutton 0true, keyup:inputbutton"},
	} {
		s := keyedPage(t)
		s.does("", `away = "`+c[1]+`"`)
		if got := s.typesOn(c[0], input.KeyEnter); got != c[2] {
			t.Errorf("from the %s to the %s: %s, want %s", c[0], c[1], got, c[2])
		}
		if got := s.within("", `location.hash`); got != "" {
			t.Errorf("from the %s to the %s, the link was followed to %s", c[0], c[1], got)
		}
	}
}

func TestAFormAKeyMaySendIsSentOnlyWhenItsClickStands(t *testing.T) {
	_, transport := framingOf(t, map[string]answer{
		"site.test/": page(`<title>Form</title><form action="/sent"><input id="name" name="name" value="Ann">
			<button id="send">Send</button></form><p id="end">end</p><script>let clicks = 0, stopped = false;
			document.getElementById("send").addEventListener("click", (e) => { clicks++; if (stopped) e.preventDefault(); });
			</script>`),
		"site.test/sent": page(`<title>Sent</title>`),
	})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
	s.visit("https://site.test/")
	s.running("")
	s.clickAt(s.inPage("end"))
	presses := func() {
		s.does("", `document.getElementById("send").focus()`)
		s.frame()
		s.press(input.KeyEnter)
		s.frame()
	}

	s.does("", `stopped = true`)
	presses()
	s.clickAt(s.inPage("send"))
	s.frame()
	if got := s.within("", `clicks + " " + location.pathname`); got != "2 /" {
		t.Fatalf("two prevented clicks, a key's and the pointer's: %s", got)
	}

	s.does("", `stopped = false`)
	presses()
	s.until("the form was sent", func() bool { return s.doc.Value(s.address) == "site.test/sent?name=Ann" })
}
