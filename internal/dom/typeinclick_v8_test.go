//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAClickActsByTheTypeItsListenersLeave has each kind of input become each other as a script
// clicks it. What it then does is what Chrome 159 does, asked of the same page.
func TestAClickActsByTheTypeItsListenersLeave(t *testing.T) {
	does := map[string]string{"submit": "submit", "reset": "reset"}
	kinds := []string{"checkbox", "radio", "submit", "reset", "button", "text"}
	s := run(t, `<body><script>
		const become = (from, to) => {
			const form = document.createElement("form"), told = [];
			form.innerHTML = "<input name=n value=v1 type=" + from + ">";
			document.body.append(form);
			for (const name of ["input", "change", "submit", "reset"]) {
				form.addEventListener(name, (e) => { told.push(name); if (name === "submit") e.preventDefault(); });
			}
			const field = form.firstChild;
			field.addEventListener("click", () => { field.type = to; });
			field.click();
			return told.join();
		};
		</script>`)

	for _, from := range kinds {
		for _, to := range kinds {
			if from == to {
				continue
			}
			want := does[to]
			if checks(from) && checks(to) {
				want = "input,change"
			}

			assert.Equal(t, want, s.eval(`become("`+from+`", "`+to+`")`), "%s that becomes %s", from, to)
		}
	}
}

func checks(kind string) bool { return kind == "checkbox" || kind == "radio" }

// TestAFieldThatBecomesASubmitButtonInItsClickSendsItsForm has the listener send the form too: what
// the click sends comes last, and is what the tab goes to.
func TestAFieldThatBecomesASubmitButtonInItsClickSendsItsForm(t *testing.T) {
	const to = "script https://site.test/go application/x-www-form-urlencoded "
	for _, from := range []string{"checkbox", "radio", "text"} {
		t.Run(from, func(t *testing.T) {
			s := run(t, `<form method="post" action="/go"><input id="field" name="n" value="v1" type="`+from+`"></form>
				<script>
				const field = document.getElementById("field");
				field.addEventListener("click", () => {
					field.type = "submit";
					field.value = "v2";
					field.form.submit();
					field.value = "v3";
				});
				field.click();
				</script>`)

			if assert.NotEmpty(t, s.posted) {
				assert.Equal(t, to+"n=v3", s.posted[len(s.posted)-1])
			}
		})
	}
}
