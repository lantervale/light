//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // drives the Screen through its unexported parts

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pointsProbe names what is at a point: all the elements there and the first of them, and the
// caret as a position and as a range. ch is how wide a letter of the pages in monospace is, which
// is another font on each system: a point in a text is given in letters, none near the middle of
// one, where the caret goes to its other side.
const pointsProbe = `
	const ruler = document.createElement("i");
	ruler.style = "position:absolute;width:10ch;font:20px/30px monospace";
	document.body.append(ruler);
	const ch = ruler.getBoundingClientRect().width / 10;
	ruler.remove();
	const nodeName = (node) => {
		if (node === null) return "null";
		if (node instanceof Text) return "text(" + node.data + ") of " + (node.parentNode.id || node.parentNode.localName);
		return node.id || node.localName;
	};
	const all = (x, y) => {
		const first = nodeName(document.elementFromPoint(x, y));
		return document.elementsFromPoint(x, y).map(nodeName).join() + " / " + first;
	};
	const caret = (x, y) => {
		const position = document.caretPositionFromPoint(x, y), range = document.caretRangeFromPoint(x, y);
		return (position ? nodeName(position.offsetNode) + " " + position.offset : "null") + " / " +
			(range ? nodeName(range.startContainer) + " " + range.startOffset + (range.collapsed ? "" : " open") : "null");
	};`

// TestWhatIsAtAPointIsAsInChrome asks a page of one point. The answers are Chrome 158's.
func TestWhatIsAtAPointIsAsInChrome(t *testing.T) {
	for _, c := range []struct{ name, page, asks, want string }{
		{
			"under an overlay",
			`<p id=p style='height:50px'>w</p><div id=o style='position:absolute;inset:0'></div>`,
			`all(5,5)`,
			"o,p,body,html / o",
		},
		{
			"beside the body",
			`<p id=p style='width:50px;height:20px'>w</p>`,
			`all(300,300)`,
			"html / html",
		},
		{
			"not in its parent",
			`<div id=a style='width:10px;height:10px'>` +
				`<p id=p style='position:absolute;left:100px;top:100px;width:50px;height:50px'></p></div>`,
			`all(120,120)`,
			"p,html / p",
		},
		{
			"no pointer",
			`<p id=p style='height:50px'>w</p><div id=o style='position:absolute;inset:0;pointer-events:none'></div>`,
			`all(5,5)`,
			"p,body,html / p",
		},
		{
			"hidden",
			`<p id=p style='height:50px'>w</p><div id=o style='position:absolute;inset:0;visibility:hidden'>` +
				`<b id=b style='visibility:visible;display:block;height:20px'></b></div>`,
			`all(5,5)`,
			"b,p,body,html / b",
		},
		{
			"z order",
			`<div id=a style='position:absolute;inset:0;z-index:2'></div>` +
				`<div id=b style='position:absolute;inset:0;z-index:1'>` +
				`<i id=c style='position:absolute;inset:0;z-index:9'></i></div>`,
			`all(5,5)`,
			"a,c,b,html / a",
		},
		{
			"inline",
			`<p id=p style='font:20px/30px monospace'>ab<b id=b>cd<i id=i>ef</i></b></p>`,
			`all(5.4*ch,15)`,
			"i,b,p,body,html / i",
		},
		{
			"inline on two lines",
			`<p id=p style='font:20px/30px monospace;width:5.5ch'><b id=b>abcd efgh</b></p>`,
			`all(5,45)`,
			"b,p,body,html / b",
		},
		{
			"before",
			`<style>#p::before{content:'x';position:absolute;inset:0}</style><p id=p style='height:20px'>w</p>`,
			`all(5,200)`,
			"p,html / p",
		},
		{
			"transformed",
			`<p id=p style='width:50px;height:50px;transform:translate(100px,100px)'>w</p>`,
			`all(120,120)`,
			"p,html / p",
		},
		{
			"clipped",
			`<div id=a style='width:20px;height:20px;overflow:hidden'><p id=p style='width:90px;height:90px'>w</p></div>`,
			`all(50,10)`,
			"body,html / body",
		},
		{
			"scrolled",
			`<div id=a style='width:50px;height:50px;overflow:hidden'><p id=p style='height:50px'>w</p>` +
				`<p id=q style='height:50px'>w</p></div><script>a.scrollTop=50</script>`,
			`all(5,5)`,
			"q,a,body,html / q",
		},
		{
			"outside",
			`<p id=p>w</p>`,
			`all(-5,5)`,
			" / null",
		},
		{
			"same node once",
			`<p id=p style='height:30px'><span id=s style='padding:5px'>a</span></p>`,
			`all(3,8)`,
			"s,p,body,html / s",
		},
		{
			"table",
			`<table id=t style='border-spacing:0'><tbody id=y><tr id=r>` +
				`<td id=d style='width:50px;height:50px;padding:0'>x</td></tr></tbody></table>`,
			`all(25,25)`,
			"d,t,body,html / d",
		},
		{
			"button",
			`<button id=u style='width:80px;height:40px'><b id=b>go</b></button>`,
			`all(3,3)`,
			"u,body,html / u",
		},
		{
			"not laid out yet",
			`<p id=p style='height:50px'>w</p>`,
			`(p.style.marginTop='100px', all(5,5))`,
			"html / html",
		},
		{
			"caret in a text",
			`<p id=p style='font:20px/30px monospace'>abcdef</p>`,
			`caret(2.2*ch,15)`,
			"text(abcdef) of p 2 / text(abcdef) of p 2",
		},
		{
			"caret past its end",
			`<p id=p style='font:20px/30px monospace'>abc</p>`,
			`caret(300,15)`,
			"text(abc) of p 3 / text(abc) of p 3",
		},
		{
			"caret on the second line",
			`<p id=p style='font:20px/30px monospace;width:5.5ch'>abcd efgh</p>`,
			`caret(2.2*ch,45)`,
			"text(abcd efgh) of p 7 / text(abcd efgh) of p 7",
		},
		{
			"caret in a deeper text",
			`<p id=p style='font:20px/30px monospace'>ab<b id=b>cdef</b></p>`,
			`caret(4.2*ch,15)`,
			"text(cdef) of b 2 / text(cdef) of b 2",
		},
		{
			"caret past an emoji",
			`<p id=p style='font:20px/30px monospace'>😀bcd</p>`,
			`caret(300,15)`,
			"text(😀bcd) of p 5 / text(😀bcd) of p 5",
		},
		{
			"caret below all",
			`<p id=p style='font:20px/30px monospace'>abc</p>`,
			`caret(5,300)`,
			"text(abc) of p 3 / text(abc) of p 3",
		},
		{
			"caret in a field",
			`<input id=t value=abcdef style='font:20px/30px monospace;padding:0;border:0'>`,
			`caret(2.2*ch,15)`,
			"t 2 / body 0",
		},
		{
			"caret in a textarea",
			`<textarea id=t style='font:20px/30px monospace;padding:0;border:0'>abcdef</textarea>`,
			`caret(2.2*ch,15)`,
			"t 2 / body 0",
		},
		{
			"caret on an empty box",
			`<p id=p style='font:20px/30px monospace'>abc</p><div id=e style='height:50px'></div>`,
			`caret(5,50)`,
			"e 0 / e 0",
		},
		{
			"caret under what takes no pointer",
			`<p id=p style='font:20px/30px monospace'>abc</p>` +
				`<div id=o style='position:absolute;inset:0;pointer-events:none'></div>`,
			`caret(1.2*ch,15)`,
			"text(abc) of p 1 / text(abc) of p 1",
		},
		{
			"caret on an overlay",
			`<p id=p style='font:20px/30px monospace'>abc</p><div id=o style='position:absolute;inset:0'></div>`,
			`caret(1.2*ch,15)`,
			"o 0 / o 0",
		},
		{
			"caret where none is selected",
			`<p id=p style='font:20px/30px monospace;user-select:none'>abc</p>`,
			`caret(1.2*ch,15)`,
			"text(abc) of p 1 / text(abc) of p 1",
		},
		{
			"caret on a picture",
			`<p id=p style='font:20px/30px monospace'>ab<img id=m width=40 height=20 ` +
				`src='data:image/gif;base64,R0lGODlhAQABAAAAACwAAAAAAQABAAA='>cd</p>`,
			`caret(2*ch+10,10)`,
			"p 1 / p 1",
		},
		{
			"caret on a button",
			`<button id=u style='font:20px/30px monospace;padding:0;border:0'>abcdef</button>`,
			`caret(2.2*ch,15)`,
			"text(abcdef) of u 2 / text(abcdef) of u 2",
		},
		{
			"caret outside",
			`<p>w</p>`,
			`caret(-5,5)`,
			"null / null",
		},
		{
			"caret not laid out yet",
			`<p id=p style='font:20px/30px monospace'>abc</p>`,
			`(p.textContent='abcdefgh', caret(300,15))`,
			"text(abcdefgh) of p 8 / text(abcdefgh) of p 8",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				const top = "<!DOCTYPE html><title>Points</title><style>* { margin: 0 }</style>"
				_, _ = fmt.Fprintf(w, top+"<body>%s<script>%s</script>", c.page, pointsProbe)
			}))
			defer srv.Close()
			d := drive(t)
			d.begin("{}")
			d.open(srv.URL)

			script, err := json.Marshal("return " + c.asks)
			require.NoError(t, err)
			var got string
			answer := d.ok("POST", "/{s}/execute/sync", `{"script":`+string(script)+`,"args":[]}`)
			require.NoError(t, json.Unmarshal([]byte(answer), &got))
			assert.Equal(t, c.want, got)
		})
	}
}
