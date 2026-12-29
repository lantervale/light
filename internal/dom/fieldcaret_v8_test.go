//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// TestAFieldTellsItsCaretByItsType tries what a script may ask of a selection on every type of
// input. The answers are Chrome 158's: a field tells all of it, or none.
func TestAFieldTellsItsCaretByItsType(t *testing.T) {
	const (
		tells = `5 5 "none" undefined undefined undefined undefined undefined`
		none  = `null null null InvalidStateError InvalidStateError InvalidStateError InvalidStateError InvalidStateError`
	)
	const ask = `(() => {
		const tried = (f) => {
			try {
				const said = f();
				return said === undefined ? "undefined" : JSON.stringify(said);
			} catch (e) { return e.name; }
		};
		const field = document.createElement("input");
		field.type = "TYPE";
		document.body.append(field);
		if (field.type !== "file") field.value = "12345";
		return [
			tried(() => field.selectionStart),
			tried(() => field.selectionEnd),
			tried(() => field.selectionDirection),
			tried(() => { field.selectionStart = 1; }),
			tried(() => { field.selectionEnd = 2; }),
			tried(() => { field.selectionDirection = "forward"; }),
			tried(() => field.setSelectionRange(1, 2)),
			tried(() => field.setRangeText("x")),
		].join(" ");
	})()`

	for _, kind := range strings.Fields("text search tel url password odd email number date month week time " +
		"datetime-local range color file checkbox radio hidden submit button reset image") {
		t.Run(kind, func(t *testing.T) {
			want := none
			switch kind {
			case "text", "search", "tel", "url", "password", "odd":
				want = tells
			}

			s := &scripted{t: t}
			s.start(`<body>`, dom.Host{Budget: waitAtMost})
			if got := s.eval(strings.Replace(ask, "TYPE", kind, 1)); got != want {
				t.Errorf("it is\n     %s\nwant %s", got, want)
			}
			s.quiet()
		})
	}
}

// TestAScriptWritesOverAPartOfAField has "abcdefghij" with "defg" selected backward. The answers
// are Chrome 158's: the text, the selection, and the error.
func TestAScriptWritesOverAPartOfAField(t *testing.T) {
	const ask = `(() => {
		const field = document.createElement("KIND");
		field.value = "abcdefghij";
		field.setSelectionRange(3, 7, "backward");
		let failed = "";
		try { field.setRangeText(...ARGS); } catch (e) { failed = e.name; }
		return [field.value, field.selectionStart, field.selectionEnd, field.selectionDirection, failed].join(" ").trim();
	})()`

	for _, kind := range []string{"input", "textarea"} {
		for args, want := range map[string]string{
			`["x"]`:                  "abcxhij 3 4 none",
			`[""]`:                   "abchij 3 3 none",
			`["xyz"]`:                "abcxyzhij 3 6 none",
			`["x",0,0]`:              "xabcdefghij 4 8 none",
			`["x",10,10]`:            "abcdefghijx 3 7 none",
			`["xyz",0,1]`:            "xyzbcdefghij 5 9 none",
			`["xyz",0,1,"select"]`:   "xyzbcdefghij 0 3 none",
			`["xyz",0,1,"start"]`:    "xyzbcdefghij 0 0 none",
			`["xyz",0,1,"end"]`:      "xyzbcdefghij 3 3 none",
			`["xyz",0,1,"preserve"]`: "xyzbcdefghij 5 9 none",
			`["x",4,6]`:              "abcdxghij 3 6 none",
			`["x",3,9]`:              "abcxj 3 4 none",
			`["x",0,10]`:             "x 0 1 none",
			`["x",20,30]`:            "abcdefghijx 3 7 none",
			`["x",5,50,"end"]`:       "abcdex 6 6 none",
			`["x",3,2]`:              "abcdefghij 3 7 backward IndexSizeError",
			`["x",1]`:                "abcdefghij 3 7 backward TypeError",
			`["x",0,1,"odd"]`:        "abcdefghij 3 7 backward TypeError",
			`["x",-1,2]`:             "abcdefghij 3 7 backward IndexSizeError",
			`[null,0,2]`:             "nullcdefghij 5 9 none",
			`["x",6,8,"preserve"]`:   "abcdefxij 3 7 none",
			`["",2,7]`:               "abhij 2 2 none",
			`["xyz",4,6,"preserve"]`: "abcdxyzghij 3 8 none",
		} {
			t.Run(kind+" "+args, func(t *testing.T) {
				s := &scripted{t: t}
				s.start(`<body>`, dom.Host{Budget: waitAtMost})
				if got := s.eval(strings.NewReplacer("KIND", kind, "ARGS", args).Replace(ask)); got != want {
					t.Errorf("it is\n     %s\nwant %s", got, want)
				}
				s.quiet()
			})
		}
	}
}

// TestAFieldCountsAsScriptsDo puts an emoji, which is two units to a script, beside the caret. The
// answers are Chrome 158's.
func TestAFieldCountsAsScriptsDo(t *testing.T) {
	const ask = `(() => {
		const field = document.createElement("KIND");
		const seen = [];
		const say = () => seen.push([field.value, field.selectionStart, field.selectionEnd].join(" "));
		field.value = "a😀b"; say();
		field.setSelectionRange(3, 4); say();
		field.setSelectionRange(1, 3); say();
		field.setRangeText("👍🏽"); say();
		field.setRangeText("!", field.selectionEnd, field.selectionEnd, "end"); say();
		return seen.join(", ");
	})()`
	const want = "a😀b 4 4, a😀b 3 4, a😀b 1 3, a👍🏽b 1 5, a👍🏽!b 6 6"

	for _, kind := range []string{"input", "textarea"} {
		s := &scripted{t: t}
		s.start(`<body>`, dom.Host{Budget: waitAtMost})
		if got := s.eval(strings.Replace(ask, "KIND", kind, 1)); got != want {
			t.Errorf("%s is\n     %s\nwant %s", kind, got, want)
		}
		s.quiet()
	}
}

// TestAnInputThatBecomesATextHasItsCaretFirst comes from types that tell no caret, and from one
// that does.
func TestAnInputThatBecomesATextHasItsCaretFirst(t *testing.T) {
	const ask = `(() => {
		const field = document.createElement("input");
		field.type = "KIND"; field.value = "50"; field.type = "text";
		return [field.value, field.selectionStart, field.selectionEnd].join(" ");
	})()`

	for kind, want := range map[string]string{
		"button": "50 0 0", "checkbox": "50 0 0", "number": "50 0 0", "email": "50 0 0", "range": "50 0 0",
		"text": "50 2 2",
	} {
		s := &scripted{t: t}
		s.start(`<body>`, dom.Host{Budget: waitAtMost})
		if got := s.eval(strings.Replace(ask, "KIND", kind, 1)); got != want {
			t.Errorf("from %s it is %s, want %s", kind, got, want)
		}
		s.quiet()
	}
}
