//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/dom"
)

// line is a request of a page whose answer the test gives a step at a time.
type line struct {
	*scripted
	q    dom.Request
	done func(dom.Response)
	size string
	read string
}

const progressPage = `<script>
	const said = [];
	const kinds = ["loadstart", "progress", "abort", "error", "load", "timeout", "loadend"];
	const x = new XMLHttpRequest();
	const shown = (event) => event.type + " " + event.loaded + "/" + event.total + (event.lengthComputable ? "" : "?");
	const sizeOf = (value) => value === null ? "null" : value.length;
	const told = () => said.splice(0).join(", ");
	x.addEventListener("readystatechange", () => said.push(x.readyState));
	for (const kind of kinds) x.addEventListener(kind, (event) => said.push(shown(event)));
	const hearUp = (event) => said.push("^" + shown(event));
	const hear = () => { for (const kind of kinds) x.upload.addEventListener(kind, hearUp); };
	const once = (on, kind, act) => on.addEventListener(kind, act, { once: true });
	const at = (state, act) => x.addEventListener("readystatechange", () => { if (x.readyState === state) act(); });
	const get = (to = "/x") => { hear(); x.open("GET", to); x.send(); };
	const post = (body = "abc", to = "/x") => { hear(); x.open("POST", to); x.send(body); };
</script>`

// dial has a page run statements that send a request.
func dial(t *testing.T, statements string) *line {
	t.Helper()
	l := &line{scripted: &scripted{t: t}, size: "9"}
	l.start(progressPage, dom.Host{Fetch: func(q dom.Request, done func(dom.Response)) func() {
		l.q, l.done = q, done
		return func() {}
	}})
	l.eval(`(() => { ` + statements + ` })()`)
	return l
}

func (l *line) answer() dom.Response {
	header := map[string]string{}
	if l.size != "" {
		header["Content-Length"] = l.size
	}
	return dom.Response{Status: 200, StatusText: "OK", Address: l.q.Address, Header: header, Kind: "basic"}
}

// comes has more of the answer come, and waits until the page read it.
func (l *line) comes(more string) {
	l.t.Helper()
	l.read += more
	l.q.Reading(l.answer(), []byte(l.read))
	want := strconv.Itoa(len(l.read))
	l.frames("a part", func() bool { return l.eval(`x.readyState > 1 && String(x._loaded)`) == want })
}

// goes has the request's body go up to n bytes, and waits until the page was told want of it.
func (l *line) goes(n int64, want string) {
	l.t.Helper()
	l.q.Sending(n)
	l.frames("the body", func() bool { return strings.Contains(l.eval(`said.join(", ")`), want) })
}

// ends gives the whole answer.
func (l *line) ends() {
	l.t.Helper()
	answer := l.answer()
	answer.Body = []byte(l.read)
	l.done(answer)
	l.settles()
}

// breaks has the request fail.
func (l *line) breaks() {
	l.t.Helper()
	l.done(dom.Response{Err: errors.New("it was cut")})
	l.settles()
}

func (l *line) settles() {
	l.t.Helper()
	l.rt.Frame()
	l.eval(`setTimeout(() => { globalThis.settled = true; }, 0), 0`)
	l.frames("the end", func() bool { return l.eval(`globalThis.settled === true`) == "true" })
}

func (l *line) told() string { return l.eval(`told()`) }

// TestARequestTellsOfItsAnswerAsItComes has what Chrome 159 tells of an answer of nine bytes that comes
// three at a time.
func TestARequestTellsOfItsAnswerAsItComes(t *testing.T) {
	l := dial(t, `get()`)
	assert.Equal(t, "1, loadstart 0/0?", l.told())

	l.comes("")
	assert.Equal(t, "2", l.told())
	assert.Equal(t, "200 9 ", l.eval(`x.status + " " + x.getResponseHeader("content-length") + " " + x.responseText`))

	l.comes("aaa")
	assert.Equal(t, "3, progress 3/9", l.told())
	assert.Equal(t, "aaa", l.eval(`x.responseText`))

	l.comes("bbb")
	assert.Equal(t, "3, progress 6/9", l.told())
	assert.Equal(t, "aaabbb", l.eval(`x.response`))

	l.comes("ccc")
	assert.Equal(t, "3, progress 9/9", l.told())
	l.ends()
	assert.Equal(t, "4, load 9/9, loadend 9/9", l.told())
	assert.Equal(t, "aaabbbccc", l.eval(`x.responseText`))
	l.quiet()
}

func TestARequestTellsOfAnAnswerThatComesAtOnce(t *testing.T) {
	for name, c := range map[string]struct{ size, body, want string }{
		"of a known length": {"3", "abc", "2, 3, progress 3/3, 4, load 3/3, loadend 3/3"},
		"of no length":      {"", "abc", "2, 3, progress 3/0?, 4, load 3/0?, loadend 3/0?"},
		"empty":             {"0", "", "2, 4, load 0/0?, loadend 0/0?"},
		"a HEAD's":          {"9", "", "2, 4, load 0/9, loadend 0/9"},
	} {
		t.Run(name, func(t *testing.T) {
			l := dial(t, `get(); told()`)
			l.size, l.read = c.size, c.body

			l.ends()

			assert.Equal(t, c.want, l.told())
			l.quiet()
		})
	}
}

func TestADataAddressSaysItsSize(t *testing.T) {
	s := run(t, progressPage+`<script>get("data:text/plain,abc")</script>`)

	s.frames("the end", func() bool { return strings.Contains(s.eval(`said.join(", ")`), "loadend") })

	assert.Equal(t, "1, loadstart 0/0?, 2, 3, progress 3/3, 4, load 3/3, loadend 3/3", s.eval(`told()`))
}

func TestTheLastPartOfAnAnswerIsToldAsItEnds(t *testing.T) {
	l := dial(t, `get(); told()`)
	l.comes("aaa")
	l.told()
	l.read += "bbbccc"

	l.ends()

	assert.Equal(t, "progress 9/9, 4, load 9/9, loadend 9/9", l.told())
}

func TestAnAnswerThatEndsMidwayIsForgotten(t *testing.T) {
	const ended = "4, ^error 0/0?, ^loadend 0/0?, error 0/0?, loadend 0/0?"
	l := dial(t, `get(); told()`)
	l.comes("aaa")
	l.told()

	l.breaks()

	assert.Equal(t, ended, l.told())
	assert.Equal(t, "0 null ", l.eval(`x.status + " " + x.getResponseHeader("content-length") + " " + x.responseText`))

	l = dial(t, `get(); told()`)
	l.comes("aaa")
	l.told()
	l.eval(`x.abort()`)
	assert.Equal(t, strings.ReplaceAll(ended, "error", "abort"), l.told())
}

// TestAListenerCallsOffTheRequestItHearsOf has a request aborted, or opened again, by what listens to it.
func TestAListenerCallsOffTheRequestItHearsOf(t *testing.T) {
	const aborted = "4, ^abort 0/0?, ^loadend 0/0?, abort 0/0?, loadend 0/0?"
	for name, c := range map[string]struct{ statements, want string }{
		"in state 2":       {`at(2, () => x.abort()); get()`, "2, " + aborted},
		"in state 3":       {`at(3, () => x.abort()); get()`, "2, 3, " + aborted + ", progress 0/0?"},
		"in progress":      {`once(x, "progress", () => x.abort()); get()`, "2, 3, progress 3/3, " + aborted},
		"in state 4":       {`at(4, () => x.abort()); get()`, "2, 3, progress 3/3, 4"},
		"in load":          {`once(x, "load", () => x.abort()); get()`, "2, 3, progress 3/3, 4, load 3/3, loadend 0/0?"},
		"open in progress": {`once(x, "progress", () => x.open("GET", "/y")); get()`, "2, 3, progress 3/3, 1"},
		"open in load": {
			`once(x, "load", () => x.open("GET", "/y")); get()`,
			"2, 3, progress 3/3, 4, load 3/3, 1, loadend 0/0?",
		},
	} {
		t.Run(name, func(t *testing.T) {
			l := dial(t, c.statements+`; told()`)
			l.size, l.read = "3", "abc"

			l.ends()

			assert.Equal(t, c.want, l.told())
			l.quiet()
		})
	}
}

// TestARequestOpenedAgainStillTellsOfTheEndOfTheOneBefore has a page that asks anew as soon as it hears
// of an end, as in Chrome 159.
func TestARequestOpenedAgainStillTellsOfTheEndOfTheOneBefore(t *testing.T) {
	const again, sent = `x.open("GET", "/y"); x.send();`, "1, loadstart 0/0?"
	for name, c := range map[string]struct{ on, act, want string }{
		"in load": {`once(x, "load", again)`, `return`, "2, 3, progress 3/3, 4, load 3/3, " + sent + ", loadend 0/0?"},
		"in abort": {
			`once(x, "abort", again)`, `x.abort()`,
			"4, ^abort 0/0?, ^loadend 0/0?, abort 0/0?, " + sent + ", loadend 0/0?",
		},
		"in the upload's abort": {
			`hear(); once(x.upload, "abort", again)`, `x.abort()`,
			"4, ^abort 0/0?, " + sent + ", ^loadend 0/0?, abort 0/0?, loadend 0/0?",
		},
		"in state 4 of an abort": {
			`at(4, again)`, `x.abort()`,
			"4, " + sent + ", ^abort 0/0?, ^loadend 0/0?, abort 0/0?, loadend 0/0?",
		},
	} {
		t.Run(name, func(t *testing.T) {
			l := dial(t, `const again = () => { `+again+` }; `+c.on+`; get(); told()`)
			if c.act == `return` {
				l.size, l.read = "3", "abc"
				l.ends()
			} else {
				l.eval(`(() => { ` + c.act + ` })()`)
			}

			assert.Equal(t, c.want, l.told())
		})
	}
}

func TestOnlyTextIsReadBeforeTheAnswerIsWhole(t *testing.T) {
	for _, kind := range []string{"arraybuffer", "blob", "json", "document"} {
		t.Run(kind, func(t *testing.T) {
			l := dial(t, `x.responseType = "`+kind+`"; get()`)

			l.comes("[1]")

			assert.Equal(t, "null", l.eval(`String(x.response)`))
		})
	}
}

func TestALetterCutInTwoIsNotReadYet(t *testing.T) {
	l := dial(t, `get(); told()`)
	l.comes("a\xc3")
	assert.Equal(t, "a", l.eval(`x.responseText`))

	l.comes("\xa9b")

	assert.Equal(t, "aéb", l.eval(`x.responseText`))
}

// TestAnUploadTellsOfTheBodyAsItGoes has the events of xhr.upload in the order of Chrome 159.
func TestAnUploadTellsOfTheBodyAsItGoes(t *testing.T) {
	l := dial(t, `post()`)
	assert.Equal(t, "1, loadstart 0/0?, ^loadstart 0/3", l.told())

	l.goes(2, "2/3")
	assert.Equal(t, "^progress 2/3", l.told())
	l.goes(3, "loadend")
	assert.Equal(t, "^progress 3/3, ^load 3/3, ^loadend 3/3", l.told())

	l.breaks()
	assert.Equal(t, "4, error 0/0?, loadend 0/0?", l.told(), "the upload had ended")
	l.quietButFor("it was cut")
}

func TestAnUploadEndsBeforeItsAnswer(t *testing.T) {
	l := dial(t, `post(); told()`)
	l.size, l.read = "3", "abc"

	l.ends()

	assert.Equal(t, "^progress 3/3, ^load 3/3, ^loadend 3/3, 2, 3, progress 3/3, 4, load 3/3, loadend 3/3", l.told())
}

func TestAnUploadThatEndsMidwayTellsHowFarItWent(t *testing.T) {
	l := dial(t, `post(); told()`)
	l.goes(2, "2/3")
	l.told()

	l.breaks()

	assert.Equal(t, "4, ^error 2/3, ^loadend 2/3, error 0/0?, loadend 0/0?", l.told())
}

func TestAnUploadIsCalledOffByItsListener(t *testing.T) {
	const whole = "^progress 3/3, "
	for name, c := range map[string]struct{ kind, want string }{
		"in progress": {"progress", whole + "4, ^abort 3/3, ^loadend 3/3, abort 0/0?, loadend 0/0?"},
		"in load":     {"load", whole + "^load 3/3, 4, abort 0/0?, loadend 0/0?, ^loadend 3/3"},
	} {
		t.Run(name, func(t *testing.T) {
			l := dial(t, `hear(); x.open("POST", "/x"); once(x.upload, "`+c.kind+`", () => x.abort()); x.send("abc"); told()`)

			l.goes(3, "loadend")

			assert.Equal(t, c.want, l.told())
		})
	}
	l := dial(t, `hear(); x.open("POST", "/x"); once(x.upload, "loadstart", () => x.abort()); x.send("abc")`)
	assert.Equal(t, "1, loadstart 0/0?, ^loadstart 0/3, 4, ^abort 0/0?, ^loadend 0/0?, abort 0/0?, loadend 0/0?", l.told())
	assert.Empty(t, l.q.Address, "nothing is sent")
}

// TestAnUploadIsWatchedOnlyWhenItIsHeard has which requests tell their upload anything: a page's
// listeners to it have another origin asked first.
func TestAnUploadIsWatchedOnlyWhenItIsHeard(t *testing.T) {
	const answered = ", 2, 3, progress 3/3, 4, load 3/3, loadend 3/3"
	const failed = ", 4, error 0/0?, loadend 0/0?"
	const failedBoth = ", 4, ^error 0/0?, ^loadend 0/0?, error 0/0?, loadend 0/0?"
	for name, c := range map[string]struct {
		statements       string
		watched          bool
		answered, failed string
	}{
		"an empty body":  {`post("")`, true, ", ^loadstart 0/0" + answered, ", ^loadstart 0/0" + failedBoth},
		"no body":        {`post(null)`, false, answered, failedBoth},
		"a GET":          {`get()`, false, answered, failedBoth},
		"heard too late": {`x.open("POST", "/x"); x.send("abc"); hear()`, false, answered, failedBoth},
		"another origin": {`get("https://other.test/")`, false, answered, failed},
		"by a handler": {
			`x.upload.onload = () => said.push("H"); x.open("POST", "/x"); x.send("abc")`, true, ", H" + answered, failed,
		},
	} {
		t.Run(name, func(t *testing.T) {
			l := dial(t, c.statements)
			l.size, l.read = "3", "abc"
			assert.Equal(t, c.watched, l.q.Sending != nil)
			l.ends()
			assert.Equal(t, "1, loadstart 0/0?"+c.answered, l.told())

			l = dial(t, c.statements)
			l.breaks()
			assert.Equal(t, "1, loadstart 0/0?"+c.failed, l.told())
		})
	}
}

// TestWhatAFetchReadsIsNotTold has a fetch, which nothing listens to, ask for no progress.
func TestWhatAFetchReadsIsNotTold(t *testing.T) {
	l := dial(t, `fetch("/x", { method: "POST", body: "abc" })`)

	assert.Nil(t, l.q.Sending)
	assert.Nil(t, l.q.Reading)
}

// quietButFor fails the test when the console has an error that does not say why.
func (l *line) quietButFor(why string) {
	l.t.Helper()
	for _, m := range l.console {
		if m.Level == "error" && !strings.Contains(m.Text, why) {
			l.t.Errorf("the console says %s", m.Text)
		}
	}
}
