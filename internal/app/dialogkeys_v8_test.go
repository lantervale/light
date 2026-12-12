//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the keys are pressed in the screen's window and read in its page

import (
	"testing"

	"github.com/lantervale/ember/input"
)

func TestEscReachesAPageWhoseDialogIsShownModal(t *testing.T) {
	for _, c := range []struct{ closedBy, want string }{
		{"closerequest", `"keydown Escape,cancel false"`},
		{"none", `"keydown Escape true"`},
	} {
		page := `<button id="b">b</button><dialog id="d" closedby="` + c.closedBy + `"><p>in</p></dialog>
			<script>var seen = [];
			document.addEventListener("keydown", (e) => seen.push("keydown " + e.key));
			d.addEventListener("cancel", () => seen.push("cancel"));</script>`
		srv, _ := answers(t, map[string]answer{"/": typed("text/html", page)})
		s := show(t)
		s.visit(srv.URL + "/")
		s.until("the page's scripts run", func() bool { return s.session().scripts != nil })
		s.clickAt(s.inPage("b"))
		s.pageSays(`d.showModal()`)
		s.frame()
		s.press(input.KeyEscape)
		if got := s.pageSays(`seen.join() + " " + d.open`); got != c.want {
			t.Errorf("closedby %s: Esc with the dialog modal: %s, want %s", c.closedBy, got, c.want)
		}
	}
}
