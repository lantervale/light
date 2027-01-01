//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const heardPage = `<script>
	const said = [];
	const say = (word) => { said.push(word); };
	const told = () => said.join(", ");
	const heard = 'onload="say(\'load\')" onerror="say(\'error\')"';
	const adds = (name, set) => {
		const element = document.createElement(name);
		Object.assign(element, set);
		element.onload = () => say("load");
		element.onerror = () => say("error");
		document.head.append(element);
	};
</script>`

// TestAScriptOfADataAddressRuns has what Chrome 159 runs of a script whose src holds it, written in the
// page and added by a script.
func TestAScriptOfADataAddressRuns(t *testing.T) {
	for name, c := range map[string]struct{ src, want string }{
		"js":              {`data:text/javascript,say('ran')`, "ran, load"},
		"of no type":      {`data:,say('ran')`, "ran, load"},
		"of another type": {`data:image/png,say('ran')`, "ran, load"},
		"base64":          {`data:text/javascript;base64,c2F5KCdyYW4nKQ==`, "ran, load"},
		"escaped":         {`data:text/javascript,say(%27a%20b%27)`, "a b, load"},
		"a percent alone": {`data:text/javascript,say('100%')`, "100%, load"},
		"up to its hash":  {`data:text/javascript,say('a')#say('b')`, "a, load"},
		"its own charset": {
			`data:text/javascript;charset=iso-8859-1,say('%E9'.charCodeAt(0))`,
			"233, load",
		},
		"UTF-8 else":        {`data:text/javascript,say('%C3%A9'.charCodeAt(0))`, "233, load"},
		"in capitals":       {` DATA:text/javascript,say('ran') `, "ran, load"},
		"of two lines":      {"data:text/javascript,say('a') //\nsay('b')", "a, b, load"},
		"empty":             {`data:text/javascript,`, "load"},
		"without its comma": {`data:text/javascript`, "error"},
		"bad base64":        {`data:text/javascript;base64,%%%`, "error"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, heardPage+`<script src="`+c.src+`" onload="say('load')" onerror="say('error')"></script>`)
			s.frames("the end", func() bool { return s.eval(`/load|error/.test(told())`) == "true" })
			assert.Equal(t, c.want, s.eval(`told()`), "written in the page")

			s = run(t, heardPage+`<p id="p" title="`+c.src+`">`)
			s.eval(`adds("script", { src: document.getElementById("p").title }), 0`)
			s.frames("the end", func() bool { return s.eval(`/load|error/.test(told())`) == "true" })
			assert.Equal(t, c.want, s.eval(`told()`), "added by a script")
			assert.Empty(t, s.fetched, "nothing is asked for")
		})
	}
}

func TestAModuleOfADataAddressRuns(t *testing.T) {
	const module = `<script type="module" `
	for name, c := range map[string]struct{ page, want string }{
		"its src": {
			module + `src="data:text/javascript,say('ran')" onload="say('load')"></script>`,
			"ran, load",
		},
		"of another type": {
			module + `src="data:text/plain,say('ran')" onerror="say('error')"></script>`,
			"error",
		},
		"what it imports": {
			`<script type="module">import x from "data:text/javascript,export default 7"; say(x)</script>`,
			"7",
		},
		"imported by a script": {
			`<script>import("data:text/javascript,export default 8").then((m) => say(m.default))</script>`,
			"8",
		},
		"JSON": {
			`<script>import("data:application/json,[1]", { with: { type: "json" } })
				.then((m) => say(m.default.length))</script>`,
			"1",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, heardPage+c.page)

			s.frames("the end", func() bool { return s.eval(`told()`) == c.want })
		})
	}
}

// TestASheetOfADataAddressIsApplied has the sheets Chrome 159 takes from a link that holds one.
func TestASheetOfADataAddressIsApplied(t *testing.T) {
	const red, black = "rgb(255, 0, 0)", "rgb(0, 0, 0)"
	for name, c := range map[string]struct{ mode, href, colour, heard string }{
		"css":                       {"<!doctype html>", `data:text/css,p{color:red}`, red, "load"},
		"base64":                    {"<!doctype html>", `data:text/css;base64,cHtjb2xvcjpyZWR9`, red, "load"},
		"of another type":           {"<!doctype html>", `data:text/plain,p{color:red}`, black, "load"},
		"of no type":                {"<!doctype html>", `data:,p{color:red}`, black, "load"},
		"of another type in quirks": {"", `data:text/plain,p{color:red}`, red, "load"},
		"without its comma":         {"<!doctype html>", `data:text/css`, black, "error"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, c.mode+heardPage+`<link rel="stylesheet" href="`+c.href+`"><p id="p">x`)
			assert.Equal(t, c.colour, s.eval(`getComputedStyle(document.getElementById("p")).color`), "written in the page")

			s = run(t, c.mode+heardPage+`<p id="p" title="`+c.href+`">x`)
			s.eval(`adds("link", { rel: "stylesheet", href: document.getElementById("p").title }), 0`)
			s.frames("the end", func() bool { return s.eval(`told()`) == c.heard })
			assert.Equal(t, c.colour, s.eval(`getComputedStyle(document.getElementById("p")).color`), "added by a script")
			assert.Empty(t, s.fetched, "nothing is asked for")
		})
	}
}

// TestASheetOfADataAddressReadsItsOwnFromThePage has what such a sheet names read from the page's
// address, and the sheet said to come from its own.
func TestASheetOfADataAddressReadsItsOwnFromThePage(t *testing.T) {
	const href = `data:text/css,p{background:url(x.png)}`
	added := run(t, heardPage+`<p id="p">x`)
	added.eval(`adds("link", { rel: "stylesheet", href: "` + href + `" }), 0`)
	added.frames("the sheet", func() bool { return added.eval(`told()`) == "load" })
	for how, s := range map[string]*scripted{
		"written": run(t, `<link rel="stylesheet" href="`+href+`"><p id="p">x`),
		"added":   added,
	} {
		var from []string
		for _, sheet := range s.page.Doc.StyleSheets() {
			from = append(from, sheet.From())
		}
		assert.Contains(t, from, address, how)
		assert.Equal(t, href, s.eval(`document.styleSheets[0].href`), how)
	}
}

// TestALineBreakInADataAddressIsKept has it escaped, as Chrome 159 writes it, where the URL standard takes
// it out of an address.
func TestALineBreakInADataAddressIsKept(t *testing.T) {
	const written = `"data:text/plain,a%0Ab%09c%0Dd e"`
	s := run(t, heardPage+`<script>
		const at = "data:text/plain,a\nb\tc\rd e";
		const script = document.createElement("script");
		script.src = at;
		fetch(at).then(async (r) => say(JSON.stringify([new URL(at).href, script.src, r.url, await r.text()])));
	</script>`)

	s.frames("the answer", func() bool { return s.eval(`said.length`) == "1" })

	assert.Equal(t, `[`+written+`,`+written+`,`+written+`,"a\nb\tc\rd e"]`, s.eval(`said[0]`))
}

func TestAModuleOfALineBreakIsImported(t *testing.T) {
	s := run(t, heardPage+`<script>
		import("data:text/javascript,export default 1\n+ 1").then((m) => say(m.default), (e) => say(e.message));
	</script>`)

	s.frames("the module", func() bool { return s.eval(`said.length`) == "1" })

	assert.Equal(t, "2", s.eval(`told()`))
}

// TestADataAddressIsFetched has what Chrome 159 answers a request for one.
func TestADataAddressIsFetched(t *testing.T) {
	const shown = `(async (r) => {
		say([r.status, r.statusText, r.type, r.headers.get("content-type"), await r.text()].join("|"));
	})`
	for name, c := range map[string]struct{ script, want string }{
		"a fetch":    {`fetch("data:text/plain;x=1,a%20b").then(` + shown + `)`, "200|OK|basic|text/plain;x=1|a b"},
		"of no type": {`fetch("data:,x").then(` + shown + `)`, "200|OK|basic|text/plain;charset=US-ASCII|x"},
		"by POST": {
			`fetch("data:,x", { method: "POST", body: "y" }).then((r) => r.text()).then(say)`,
			"x",
		},
		"by HEAD": {
			`fetch("data:,x", { method: "HEAD" }).then(async (r) => say(r.status + "[" + await r.text() + "]"))`,
			"200[]",
		},
		"without CORS": {
			`fetch("data:,x", { mode: "no-cors" }).then(async (r) => say(r.type + await r.text()))`,
			"basicx",
		},
		"not well formed": {
			`fetch("data:x").catch((e) => say(e.name + ": " + e.message))`,
			"TypeError: Failed to fetch",
		},
		"by an XMLHttpRequest": {
			`const x = new XMLHttpRequest(); x.open("GET", "data:text/plain,abc");
				x.onload = () => say(x.status + "|" + x.getAllResponseHeaders().trim() + "|" + x.responseText); x.send()`,
			"200|content-type: text/plain|abc",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, heardPage+`<script>`+c.script+`</script>`)

			s.frames("the answer", func() bool { return s.eval(`said.length`) == "1" })

			assert.Equal(t, c.want, s.eval(`told()`))
		})
	}
}
