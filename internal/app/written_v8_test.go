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

// writtenPage keeps in heard what it is told of the elements a person acts on, as Chrome 158 told
// a page of the same acts.
const writtenPage = `<script>
	const heard = [];
	const take = () => { const all = heard.splice(0); return JSON.stringify(all); };
	document.addEventListener("click", (e) => heard.push("click " + e.target.id));
	document.addEventListener("toggle", (e) => {
		heard.push(["toggle", e.target.id, e.oldState, e.newState, e.isTrusted, e.bubbles].join(" "));
	}, true);
	new MutationObserver((all) => {
		for (const m of all) {
			const now = m.target.getAttribute(m.attributeName);
			heard.push(["record", m.target.id, m.attributeName, m.oldValue, ">", now].join(" "));
		}
	}).observe(document, { attributes: true, attributeOldValue: true, subtree: true });
	customElements.define("x-box", class extends HTMLElement {
		static observedAttributes = ["style"];
		attributeChangedCallback(name, was) { if (was !== null) heard.push("called back"); }
	});
</script>
<style>body { margin: 0 } summary { height: 20px }
	x-box, textarea { position: absolute; top: 200px; box-sizing: border-box; }
	x-box { display: block; left: 0; resize: both; overflow: hidden; } textarea { left: 200px; margin: 0; }</style>
<details id="d" open="yes"><summary id="s">more</summary><p>inside</p></details>
<x-box id="box" style="width: 100px; height: 100px"></x-box>
<textarea id="area" style="width: 100px; height: 100px"></textarea>`

func writtenAt(t *testing.T) *driven {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<!DOCTYPE html><title>Written</title><body>" + writtenPage))
	}))
	t.Cleanup(srv.Close)

	d := drive(t)
	d.begin("{}")
	d.open(srv.URL)

	return d
}

// heard is what the page heard since it was last asked, once what is told in a later task is.
func (d *driven) heard() []string {
	d.t.Helper()
	for range 5 {
		d.frame()
	}

	var text string
	taken := d.ok("POST", "/{s}/execute/sync", `{"script":"return take()","args":[]}`)
	require.NoError(d.t, json.Unmarshal([]byte(taken), &text))
	var lines []string
	require.NoError(d.t, json.Unmarshal([]byte(text), &lines))

	return lines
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

	mouse := `{"type":"pointer","id":"mouse","parameters":{"pointerType":"mouse"},"actions":[` +
		strings.Join(moves, ",") + `]}`
	d.ok("POST", "/{s}/actions", `{"actions":[`+mouse+`]}`)
}

func TestAPageHearsOfADetailsAPersonOpens(t *testing.T) {
	d := writtenAt(t)
	assert.Equal(t, []string{"toggle d closed open true false"}, d.heard(), "it came open")

	d.point([2]int{20, 10})
	assert.Equal(t, []string{"click s", "record d open yes > ", "toggle d open closed true false"}, d.heard())

	d.point([2]int{20, 10})
	assert.Equal(t, []string{"click s", "record d open  > ", "toggle d closed open true false"}, d.heard())

	d.ok("POST", "/{s}/actions", keys(" "))
	closed := []string{"click s", "record d open  > ", "toggle d open closed true false"}
	assert.Equal(t, closed, d.heard(), "by the space bar")
}

func TestAPageHearsOfTheOtherQuestionAPersonCloses(t *testing.T) {
	d := writtenAt(t)
	d.ok("POST", "/{s}/execute/sync", `{"script":"document.body.innerHTML = arguments[0]","args":["`+
		`<details id='one' name='q'><summary id='s'>one</summary></details>`+
		`<details id='two' name='q' open><summary>two</summary><p>inside</p></details>"]}`)
	d.heard()

	d.point([2]int{20, 10})

	want := []string{
		"click s",
		"record one open  > ",
		"record two open  > ",
		"toggle one closed open true false",
		"toggle two open closed true false",
	}
	assert.Equal(t, want, d.heard())
}

func TestAPageHearsOfAnElementAPersonResizes(t *testing.T) {
	for _, c := range []struct {
		id   string
		left int
	}{{"box", 0}, {"area", 200}} {
		t.Run(c.id, func(t *testing.T) {
			d := writtenAt(t)
			d.heard()

			d.point([2]int{c.left + 97, 297}, [2]int{c.left + 107, 317})

			record := "record " + c.id + " style width: "
			is := " > width: 110px; height: 120px;"
			want := []string{
				record + "100px; height: 100px" + is,
				record + "110px; height: 100px;" + is,
				"click " + c.id,
			}
			assert.Equal(t, want, d.heard(), "and its class is not called back, as in Chrome")
		})
	}
}
