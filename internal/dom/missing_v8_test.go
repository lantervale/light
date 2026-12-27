//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestWhatAControlSaysIsWrongWithItsValue(t *testing.T) {
	s := run(t, `<script>
		const control = (markup) => {
			const holder = document.createElement("div");
			holder.innerHTML = markup;
			return holder.firstChild.cloneNode(true);
		};
		const wrong = (markup) => {
			const { validity } = control(markup);
			const flags = ["valueMissing", "typeMismatch", "patternMismatch", "rangeUnderflow", "rangeOverflow"];
			return flags.filter((flag) => validity[flag]).join() || String(validity.valid);
		};
	</script>`)
	for markup, want := range map[string]string{
		`<input required>`:                                          "valueMissing",
		`<input required disabled>`:                                 "true",
		`<input required readonly>`:                                 "true",
		`<textarea required></textarea>`:                            "valueMissing",
		`<textarea required readonly></textarea>`:                   "true",
		`<input type="date" required value="2000-99-99">`:           "valueMissing",
		`<input type="date" required value="2000-12-10">`:           "true",
		`<input type="number" required value="abc">`:                "valueMissing",
		`<input type="number" required disabled value="abc">`:       "true",
		`<input type="checkbox" required readonly>`:                 "valueMissing",
		`<input type="radio" name="one" required>`:                  "valueMissing",
		`<input type="radio" required>`:                             "true",
		`<input type="email" value=" a@site.test ">`:                "true",
		`<input value="de" pattern="a)(b">`:                         "true",
		`<input type="time" min="14:00" max="12:00" value="12:00">`: "true",
		`<input type="time" min="14:00" max="12:00" value="13:00">`: "rangeUnderflow,rangeOverflow",
		`<input type="time" min="14:00" max="12:00" value="15:00">`: "true",
		`<input type="time" min="12:00" max="14:00" value="15:00">`: "rangeOverflow",
	} {
		if got := s.eval("wrong(`" + markup + "`)"); got != want {
			t.Errorf("%s says %s, want %s", markup, got, want)
		}
	}

	if got := s.eval(`String(control("<input>").validity)`); got != "[object ValidityState]" {
		t.Errorf("a validity is written %s", got)
	}
}
