//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

func TestAFieldSelectsAsABrowserDoes(t *testing.T) {
	const page = `<input id="p" type="password"><textarea id="t"></textarea><script>
		const said = (e) => [e.type, e.value, e.selectionStart, e.selectionEnd, e.selectionDirection].join("|");
	</script>`

	for _, c := range []struct{ name, script, want string }{
		{
			"a password shown and hidden keeps what is selected, and which way",
			`p.value = "secret word"; p.setSelectionRange(2, 6, "backward"); const seen = [said(p)];
			p.type = "text"; seen.push(said(p)); p.type = "password"; seen.push(said(p)); return seen.join(" ")`,
			"password|secret word|2|6|backward text|secret word|2|6|backward password|secret word|2|6|backward",
		},
		{
			"a start past the end takes the end along, and an end before the start the start",
			`t.value = "abcdefghij"; t.setSelectionRange(0, 5); t.selectionStart = 8; const seen = [said(t)];
			t.selectionEnd = 5; seen.push(said(t)); return seen.join(" ")`,
			"textarea|abcdefghij|8|8|none textarea|abcdefghij|5|5|none",
		},
		{
			"a place below nothing is past the end, and one past the end is the end",
			`t.value = "abcdefghij"; t.setSelectionRange(0, 0); t.selectionStart = -1; const seen = [t.selectionStart];
			t.selectionStart = 2 ** 32; seen.push(t.selectionStart); t.selectionStart = 200;
			seen.push(t.selectionStart, t.selectionEnd); t.selectionEnd = 0; seen.push(t.selectionStart, t.selectionEnd);
			return seen.join()`,
			"10,0,10,10,0,0",
		},
		{
			"a direction is said alone, and only the two are known",
			`t.value = "abcdefghij"; t.setSelectionRange(1, 4, "sideways"); const seen = [t.selectionDirection];
			t.selectionDirection = "backward"; seen.push(said(t)); t.selectionEnd = 6; seen.push(t.selectionDirection);
			t.select(); seen.push(said(t)); return seen.join(" ")`,
			"none textarea|abcdefghij|1|4|backward backward textarea|abcdefghij|0|10|none",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := &scripted{t: t}
			s.start(page, dom.Host{Budget: waitAtMost})
			if got := s.eval(`(() => { ` + c.script + ` })()`); got != c.want {
				t.Errorf("it is\n     %s\nwant %s", got, c.want)
			}
			s.quiet()
		})
	}
}
