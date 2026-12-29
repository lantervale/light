//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // drives the Screen through its unexported parts

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAPagePreventsAPressOnASummary has a person press a summary, with the mouse and with a key,
// on pages that answer the click in turn. Chrome 158 left the details the same.
func TestAPagePreventsAPressOnASummary(t *testing.T) {
	for _, c := range []struct {
		name, answer string
		want         []bool
	}{
		{"no answer", ``, []bool{true, false, true}},
		{"prevented on the summary", `s.onclick = (e) => e.preventDefault()`, []bool{false, false, false}},
		{"prevented above it", `document.addEventListener("click", (e) => e.preventDefault())`, []bool{false, false, false}},
		{
			"prevented, and turned by the page", `s.onclick = (e) => { e.preventDefault(); d.open = !d.open; }`,
			[]bool{true, false, true},
		},
		{"turned by the page too", `s.onclick = () => { d.open = !d.open; }`, []bool{false, false, false}},
		{"prevented once", `s.addEventListener("click", (e) => e.preventDefault(), { once: true })`, []bool{false, true, false}},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				_, _ = fmt.Fprintf(w, `<!DOCTYPE html><title>Prevented</title><style>body { margin: 0 } summary { height: 20px }</style>
					<body><details id="d"><summary id="s"><b>more</b></summary><p>inside</p></details><script>%s</script>`, c.answer)
			}))
			defer srv.Close()
			d := drive(t)
			d.begin("{}")
			d.open(srv.URL)

			var got []bool
			for _, press := range []func(){
				func() { d.point([2]int{25, 10}, [2]int{25, 10}) },
				func() { d.point([2]int{25, 10}, [2]int{25, 10}) },
				func() { d.ok("POST", "/{s}/actions", keys(" ")) },
			} {
				press()
				d.frame()
				d.frame()
				var open bool
				answer := d.ok("POST", "/{s}/execute/sync", `{"script":"return document.getElementById('d').open","args":[]}`)
				require.NoError(t, json.Unmarshal([]byte(answer), &open))
				got = append(got, open)
			}

			assert.Equal(t, c.want, got)
		})
	}
}

// pressProbe has a page write what it is told of a press, and what its controls say as it is: x and
// y for whether they are checked, t for its value, d for whether it is open and p shown.
const pressProbe = `
	const heard = [], on = (id) => document.getElementById(id);
	const says = {
		x: () => ("checked" in on("x") ? "x" + Number(on("x").checked) : ""),
		y: () => "y" + Number(on("y").checked),
		t: () => "t=" + on("t").value,
		d: () => "d" + Number(on("d").open),
		p: () => "p" + Number(on("p").matches(":popover-open")),
	};
	const state = () => Object.keys(says).map((id) => (on(id) ? says[id]() : "")).filter(Boolean).join(" ");
	for (const type of ["click", "input", "change", "submit", "reset"]) {
		addEventListener(type, (e) => {
			heard.push(type + "@" + e.target.id + (state() ? "[" + state() + "]" : "") + (e.isTrusted ? "" : " untrusted"));
		}, true);
	}`

// TestAPersonsPressOnEachControlIsToldAndPreventedAsInChrome presses one control of a page, and
// holds what the page is told, in its order, and what is left at the end to Chrome 158's.
func TestAPersonsPressOnEachControlIsToldAndPreventedAsInChrome(t *testing.T) {
	for _, c := range []struct{ name, press, page, want string }{
		{
			"checkbox", "x",
			`<input id=x type=checkbox>`,
			"click@x[x1] input@x[x1] change@x[x1] | x1",
		},
		{
			"checkbox prevented", "x",
			`<input id=x type=checkbox onclick='event.preventDefault()'>`,
			"click@x[x1] | x0",
		},
		{
			"checkbox prevented above", "x",
			`<div onclick='event.preventDefault()'><input id=x type=checkbox></div>`,
			"click@x[x1] | x0",
		},
		{
			"checkbox disabled", "x",
			`<input id=x type=checkbox disabled>`,
			" | x0",
		},
		{
			"checkbox in a disabled fieldset", "x",
			`<fieldset disabled><input id=x type=checkbox></fieldset>`,
			" | x0",
		},
		{
			"indeterminate", "x",
			`<input id=x type=checkbox><script>x.indeterminate=true</script>`,
			"click@x[x1] input@x[x1] change@x[x1] | x1",
		},
		{
			"required, unticked", "x",
			`<input id=x type=checkbox required checked>`,
			"click@x[x0] input@x[x0] change@x[x0] | x0 invalid",
		},
		{
			"radio", "x",
			`<input id=y type=radio name=r checked><input id=x type=radio name=r>`,
			"click@x[x1 y0] input@x[x1 y0] change@x[x1 y0] | x1 y0",
		},
		{
			"radio prevented", "x",
			`<input id=y type=radio name=r checked><input id=x type=radio name=r onclick='event.preventDefault()'>`,
			"click@x[x1 y0] | x0 y1",
		},
		{
			"radio checked already", "x",
			`<input id=x type=radio name=r checked>`,
			"click@x[x1] | x1",
		},
		{
			"label", "l",
			`<label id=l for=x>words</label><input id=x type=checkbox>`,
			"click@l[x0] click@x[x1] input@x[x1] change@x[x1] | x1",
		},
		{
			"label prevented", "l",
			`<label id=l for=x onclick='event.preventDefault()'>words</label><input id=x type=checkbox>`,
			"click@l[x0] | x0",
		},
		{
			"label, its box prevented", "l",
			`<label id=l for=x>words</label><input id=x type=checkbox onclick='event.preventDefault()'>`,
			"click@l[x0] click@x[x1] | x0",
		},
		{
			"box in its label", "x",
			`<label id=l>words <input id=x type=checkbox></label>`,
			"click@x[x1] input@x[x1] change@x[x1] | x1",
		},
		{
			"label round a box", "l",
			`<label id=l>words words words <input id=x type=checkbox></label>`,
			"click@l[x0] click@x[x1] input@x[x1] change@x[x1] | x1",
		},
		{
			"submit", "x",
			`<form id=f onsubmit='event.preventDefault()'><button id=x>go</button></form>`,
			"click@x submit@f | ",
		},
		{
			"submit prevented", "x",
			`<form id=f onsubmit='event.preventDefault()'><button id=x onclick='event.preventDefault()'>go</button></form>`,
			"click@x | ",
		},
		{
			"reset", "x",
			`<form id=f><input id=t value=a><button id=x type=reset>go</button></form><script>t.value='b'</script>`,
			"click@x[t=b] reset@f[t=b] | t=a",
		},
		{
			"reset prevented", "x",
			`<form id=f><input id=t value=a><button id=x type=reset onclick='event.preventDefault()'>go</button></form><script>t.value='b'</script>`,
			"click@x[t=b] | t=b",
		},
		{
			"popover", "x",
			`<button id=x popovertarget=p>go</button><div id=p popover>p</div>`,
			"click@x[p0] | p1",
		},
		{
			"popover prevented", "x",
			`<button id=x popovertarget=p onclick='event.preventDefault()'>go</button><div id=p popover>p</div>`,
			"click@x[p0] | p0",
		},
		{
			"summary", "x",
			`<details id=d><summary id=x>more</summary>p</details>`,
			"click@x[d0] | d1",
		},
		{
			"summary prevented", "x",
			`<details id=d><summary id=x onclick='event.preventDefault()'>more</summary>p</details>`,
			"click@x[d0] | d0",
		},
		{
			"checkbox in a summary", "x",
			`<details id=d><summary id=s>more <input id=x type=checkbox></summary>p</details>`,
			"click@x[x1 d0] input@x[x1 d0] change@x[x1 d0] | x1 d0",
		},
		{
			"checkbox set by the page", "x",
			`<input id=x type=checkbox onclick='this.checked=false'>`,
			"click@x[x1] input@x[x0] change@x[x0] | x0",
		},
		{
			"checkbox taken away", "x",
			`<input id=x type=checkbox onclick='this.remove()'>`,
			"click@x[x1] | ",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				_, _ = fmt.Fprintf(w, "<!DOCTYPE html><title>Pressed</title><body>%s<script>%s</script>", c.page, pressProbe)
			}))
			defer srv.Close()
			d := drive(t)
			d.begin("{}")
			d.open(srv.URL)

			var at [2]int
			answer := d.ok("POST", "/{s}/execute/sync", `{"script":"const box = document.getElementById(arguments[0]).getBoundingClientRect();`+
				`return [Math.round(box.x + Math.min(12, box.width / 2)), Math.round(box.y + box.height / 2)]","args":["`+c.press+`"]}`)
			require.NoError(t, json.Unmarshal([]byte(answer), &at))
			d.point(at, at)
			for range 4 {
				d.frame()
			}

			var got string
			answer = d.ok("POST", "/{s}/execute/sync", `{"script":"return heard.join(' ') + ' | ' + state() + (document.querySelector(':user-invalid') ? ' invalid' : '')","args":[]}`)
			require.NoError(t, json.Unmarshal([]byte(answer), &got))
			assert.Equal(t, c.want, got)
		})
	}
}

// point has the pointer go through places, the button pressed at the first and let go at the last.
func (d *driven) point(places ...[2]int) {
	d.t.Helper()
	moves := []string{fmt.Sprintf(`{"type":"pointerMove","x":%d,"y":%d,"duration":0}`, places[0][0], places[0][1]),
		`{"type":"pointerDown","button":0}`}
	for _, at := range places[1:] {
		moves = append(moves, fmt.Sprintf(`{"type":"pointerMove","x":%d,"y":%d,"duration":0}`, at[0], at[1]))
	}
	moves = append(moves, `{"type":"pointerUp","button":0}`)

	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"pointer","id":"mouse","parameters":{"pointerType":"mouse"},"actions":[`+
		strings.Join(moves, ",")+`]}]}`)
}

// TestAClickThatAsksItsReaderTurnsItsBoxOnce ticks a box whose page asks the reader first, with
// the mouse and with the space bar, and answers. By HTML the box turns before the page is asked.
func TestAClickThatAsksItsReaderTurnsItsBoxOnce(t *testing.T) {
	const page = `<!DOCTYPE html><title>Asks</title><input id="x" type="checkbox"
		onclick="if (!confirm('sure?')) event.preventDefault()"><script>%s</script>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprintf(w, page, pressProbe)
	}))
	defer srv.Close()

	for _, c := range []struct{ by, answer, want string }{
		{"press", "accept", "click@x[x1] input@x[x1] change@x[x1] | x1"},
		{"press", "dismiss", "click@x[x1] | x0"},
		{"space", "accept", "click@x[x1] input@x[x1] change@x[x1] | x1"},
		{"space", "dismiss", "click@x[x1] | x0"},
	} {
		t.Run(c.by+" "+c.answer, func(t *testing.T) {
			d := drive(t)
			d.begin("{}")
			d.open(srv.URL)
			if c.by == "press" {
				d.point([2]int{16, 14}, [2]int{16, 14})
			} else {
				d.ok("POST", "/{s}/execute/sync", `{"script":"document.getElementById('x').focus()","args":[]}`)
				d.ok("POST", "/{s}/actions", keys(" "))
			}
			d.frame()
			d.frame()

			d.ok("POST", "/{s}/alert/"+c.answer, "{}")
			d.frame()
			d.frame()

			var got string
			answer := d.ok("POST", "/{s}/execute/sync", `{"script":"return heard.join(' ') + ' | ' + state()","args":[]}`)
			require.NoError(t, json.Unmarshal([]byte(answer), &got))
			assert.Equal(t, c.want, got)
		})
	}
}
