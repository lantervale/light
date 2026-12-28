//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"testing"

	"github.com/lantervale/ember/input"
)

// checkedForms has forms with fields left empty or wrong, and tells of what an
// attempt to send them makes. stop is the event a script prevents.
const checkedForms = `<title>Forms</title>
	<form id="plain"><input id="a" required><input id="b" required><button id="send">Send</button>
	<button id="anyway" formnovalidate>Anyway</button><input type="submit" id="inputsend"></form>
	<form id="free" novalidate><input id="c" required><button id="sendfree">Send</button></form>
	<form id="mail"><input id="d" type="email" value="nobody"><input id="off" disabled required>
	<button id="sendmail">Send</button></form>
	<form id="late"><button id="sendlate">Send</button><input id="e" value="ok">
	<input type="checkbox" id="g" required></form>
	<form id="bare"><input id="h" required></form><p id="end">end</p>
	<script>let heard = [], stop = "";
	for (const type of ["click", "invalid", "submit", "focusin"]) addEventListener(type, (e) => {
		const sort = type === "invalid" ? "(" + e.bubbles + e.cancelable + e.isTrusted + ")" : "";
		heard.push(type + ":" + e.target.id + sort);
		if (type === "submit" || type === stop) e.preventDefault();
	}, true);
	const ready = (id, prevented) => { document.getElementById(id).focus(); stop = prevented; };
	const told = () => heard.join(" ") + " | active " + document.activeElement.id;</script>`

func checkedPage(t *testing.T) *shown {
	t.Helper()
	_, transport := framingOf(t, map[string]answer{"site.test/": page(checkedForms)})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
	s.visit("https://site.test/")
	s.running("")
	s.clickAt(s.inPage("end"))

	return s
}

const wrong = "(falsetruetrue)"

// sendings are what Chrome 158 makes of each button pressed (light#463).
func sendings() []struct{ id, heard, active, handled string } {
	return []struct{ id, heard, active, handled string }{
		{"send", "click:send invalid:a" + wrong + " invalid:b" + wrong, "a", ""},
		{"anyway", "click:anyway submit:plain", "anyway", ""},
		{"inputsend", "click:inputsend invalid:a" + wrong + " invalid:b" + wrong, "a", ""},
		{"sendfree", "click:sendfree submit:free", "sendfree", ""},
		{"sendmail", "click:sendmail invalid:d" + wrong, "d", ""},
		{"sendlate", "click:sendlate invalid:g" + wrong, "g", ""},
	}
}

func sendingHeard(heard, before, after string) string {
	if before != after {
		heard += " focusin:" + after
	}

	return heard + " | active " + after
}

func TestAFormIsCheckedBeforeItIsSent(t *testing.T) {
	s := checkedPage(t)
	for _, c := range sendings() {
		for _, prevented := range []string{"", "invalid"} {
			active := c.active
			if prevented != "" {
				active = c.id
			}
			want := sendingHeard(c.heard, c.id, active)

			for name, press := range map[string]func(){
				"a click": func() { s.clickAt(s.inPage(c.id)) },
				"Enter":   func() { s.press(input.KeyEnter) },
				"click()": func() { s.does("", `document.getElementById("`+c.id+`").click()`) },
			} {
				s.does("", `ready("`+c.id+`", "`+prevented+`")`)
				s.frame()
				s.does("", `heard = []`)
				press()
				s.frame()
				if got := s.within("", `told()`); got != want {
					t.Errorf("%s on %s, preventing %q, gave\n%s, want\n%s", name, c.id, prevented, got, want)
				}
			}
		}
	}
}

func TestEnterInAFieldChecksItsForm(t *testing.T) {
	s := checkedPage(t)
	for _, c := range []struct{ id, heard, active string }{
		{"b", "click:send invalid:a" + wrong + " invalid:b" + wrong, "a"},
		{"c", "click:sendfree submit:free", "c"},
		{"d", "click:sendmail invalid:d" + wrong, "d"},
		{"e", "click:sendlate invalid:g" + wrong, "g"},
		{"h", "invalid:h" + wrong, "h"},
	} {
		for _, prevented := range []string{"", "invalid"} {
			active := c.active
			if prevented != "" {
				active = c.id
			}

			s.does("", `ready("`+c.id+`", "`+prevented+`")`)
			s.frame()
			s.does("", `heard = []`)
			s.press(input.KeyEnter)
			s.frame()
			if got, want := s.within("", `told()`), sendingHeard(c.heard, c.id, active); got != want {
				t.Errorf("Enter in %s, preventing %q, gave\n%s, want\n%s", c.id, prevented, got, want)
			}
		}
	}
}

func TestAScriptChecksAFormAsAReaderDoes(t *testing.T) {
	s := checkedPage(t)
	both := "invalid:a" + wrong + " invalid:b" + wrong
	for _, c := range []struct{ asks, want string }{
		{`requestSubmit()`, sendingHeard(both, "send", "a")},
		{`reportValidity()`, sendingHeard(both, "send", "a")},
		{`checkValidity()`, sendingHeard(both, "send", "send")},
	} {
		s.does("", `ready("send", "")`)
		s.frame()
		s.does("", `heard = []; document.getElementById("plain").`+c.asks)
		s.frame()
		if got := s.within("", `told()`); got != c.want {
			t.Errorf("%s gave\n%s, want\n%s", c.asks, got, c.want)
		}
	}
}

func TestAPreventedClickLeavesTheFocus(t *testing.T) {
	s := checkedPage(t)
	s.does("", `ready("send", "click")`)
	s.frame()
	s.does("", `heard = []`)
	s.clickAt(s.inPage("send"))
	s.frame()
	if got, want := s.within("", `told()`), "click:send | active send"; got != want {
		t.Errorf("a click a script prevented gave %s, want %s", got, want)
	}
}

func TestAFormFilledInIsSent(t *testing.T) {
	s := checkedPage(t)
	s.does("", `document.getElementById("a").value = "1"; document.getElementById("b").value = "2"; ready("send", "")`)
	s.frame()
	s.does("", `heard = []`)
	s.clickAt(s.inPage("send"))
	if got, want := s.within("", `told()`), "click:send submit:plain | active send"; got != want {
		t.Errorf("a form filled in gave %s, want %s", got, want)
	}
}
