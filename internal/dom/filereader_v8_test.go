//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// fileReader is a page that keeps in said what its reader r tells, each with its state and its result.
const fileReader = `<script>
	const said = [];
	const shown = (value) => {
		if (value === null) return "null";
		if (value instanceof ArrayBuffer) return "[" + [...new Uint8Array(value)].join() + "]";
		return JSON.stringify(value);
	};
	const r = new FileReader();
	const state = () => r.readyState + " " + shown(r.result);
	for (const type of ["loadstart", "progress", "load", "loadend", "error", "abort"]) {
		r.addEventListener(type, ({ loaded, total, lengthComputable }) => {
			said.push(type + " " + state() + " " + loaded + "/" + total + (lengthComputable ? "" : "?"));
		});
	}
	const rest = () => new Promise((done) => setTimeout(done, 30));
	const once = (type, act) => r.addEventListener(type, act, { once: true });
	const bytes = (...all) => new Blob([new Uint8Array(all)]);
	const hello = new Blob(["h\u00e9"]);
	let over = "";
	const ask = async (run) => {
		await run();
		await rest();
		over = said.join(", ") || "nothing";
	};
</script>`

// asksReader runs a script on that page and is what the reader told.
func asksReader(t *testing.T, script string) string {
	t.Helper()
	s := run(t, fileReader)
	s.eval(`ask(async () => { ` + script + ` }), ""`)
	s.frames("the answer", func() bool { return s.eval(`over`) != "" })
	s.quiet()

	return s.eval(`over`)
}

// TestAFileReaderReadsAsInChrome has what Chrome 159 makes of each blob.
func TestAFileReaderReadsAsInChrome(t *testing.T) {
	for name, c := range map[string]struct{ script, want string }{
		"text":            {`r.readAsText(hello)`, `"hé"`},
		"a buffer":        {`r.readAsArrayBuffer(bytes(104, 233))`, `[104,233]`},
		"a binary string": {`r.readAsBinaryString(bytes(104, 233))`, `"hé"`},
		"an address": {
			`r.readAsDataURL(new Blob(["hi"], { type: "text/plain" }))`,
			`"data:text/plain;base64,aGk="`,
		},
		"one of no type":   {`r.readAsDataURL(new Blob(["hi"]))`, `"data:application/octet-stream;base64,aGk="`},
		"one of nothing":   {`r.readAsDataURL(new Blob([], { type: "image/png" }))`, `"data:image/png;base64,"`},
		"no text":          {`r.readAsText(new Blob([]))`, `""`},
		"latin1":           {`r.readAsText(bytes(104, 233), "latin1")`, `"hé"`},
		"no such encoding": {`r.readAsText(hello, "nope")`, `"hé"`},
		"the type's encoding": {
			`r.readAsText(new Blob([bytes(233)], { type: "text/plain;charset=latin1" }))`,
			`"` + "\ufffd" + `"`,
		},
		"a mark":            {`r.readAsText(bytes(239, 187, 191, 97))`, `"a"`},
		"a mark of UTF-16":  {`r.readAsText(bytes(255, 254, 97, 0))`, `"a"`},
		"it over the label": {`r.readAsText(bytes(255, 254, 97, 0), "latin1")`, `"a"`},
		"a file":            {`r.readAsText(new File(["f"], "f.txt"))`, `"f"`},
		"a slice":           {`r.readAsText(hello.slice(0, 1))`, `"h"`},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, asksReader(t, c.script+`; await rest(); said.length = 0; said.push(shown(r.result))`))
		})
	}
}

// TestAFileReaderTellsWhatItDoesAsInChrome has the order in which Chrome 159 tells of a read.
func TestAFileReaderTellsWhatItDoesAsInChrome(t *testing.T) {
	const read = `loadstart 1 null 0/3, progress 1 null 3/3, load 2 "hé" 3/3, loadend 2 "hé" 3/3`
	const refused = `Failed to execute 'readAsText' on 'FileReader': `
	const busy = `InvalidStateError: ` + refused + `The object is already busy reading Blobs.`
	const again = `loadstart 1 null 0/1, progress 1 null 1/1, load 2 "2" 1/1, loadend 2 "2" 1/1`
	for name, c := range map[string]struct{ script, want string }{
		"a read":       {`r.readAsText(hello); said.push("now " + state())`, `now 1 null, ` + read},
		"an empty one": {`r.readAsText(new Blob([]))`, `loadstart 1 null 0/0, load 2 "" 0/0, loadend 2 "" 0/0`},
		"abort()":      {`r.abort(); said.push(state())`, `0 null`},
		"called off": {
			`r.readAsText(hello); r.abort(); said.push(r.error.name)`,
			`abort 2 null 0/0?, loadend 2 null 0/0?, AbortError`,
		},
		"as it starts": {
			`once("loadstart", () => r.abort()); r.readAsText(hello)`,
			`loadstart 1 null 0/3, abort 2 null 0/0?, loadend 2 null 0/0?`,
		},
		"too late":      {`once("progress", () => r.abort()); r.readAsText(hello)`, read},
		"once it ended": {`r.readAsText(hello); await rest(); r.abort()`, read},
		"another in load": {
			`once("load", () => r.readAsText(new Blob([2]))); r.readAsText(hello)`,
			`loadstart 1 null 0/3, progress 1 null 3/3, load 2 "hé" 3/3, ` + again,
		},
		"another in loadend": {
			`once("loadend", () => r.readAsText(new Blob([2]))); r.readAsText(hello)`,
			read + `, ` + again,
		},
		"another in abort": {
			`once("abort", () => r.readAsText(new Blob([2]))); r.readAsText(hello); r.abort()`,
			`abort 2 null 0/0?, ` + again,
		},
		"another once called off": {
			`r.readAsText(hello); r.abort(); said.length = 0; r.readAsText(new Blob([2])); said.push(shown(r.error))`,
			`null, ` + again,
		},
		"two at once": {
			`r.readAsText(hello); try { r.readAsText(hello) } catch (error) { said.push(error.name + ": " + error.message) }`,
			busy + `, ` + read,
		},
		"what is no blob": {
			`try { r.readAsDataURL("x") } catch (error) { said.push(error.name + ": " + error.message) }; said.push(state())`,
			`TypeError: Failed to execute 'readAsDataURL' on 'FileReader': parameter 1 is not of type 'Blob'., 0 null`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, asksReader(t, c.script))
		})
	}
}

// TestAFileReaderReadsALargeFile: more bytes than a call takes arguments.
func TestAFileReaderReadsALargeFile(t *testing.T) {
	const size = `3_000_000`
	const ends = `; await rest(); said.length = 0; said.push([r.result.length, r.result.slice(-4)].join())`

	assert.Equal(t, `4000016,eHh4`, asksReader(t,
		`r.readAsDataURL(new Blob(["x".repeat(`+size+`)], { type: "a/b" })); while (r.readyState < 2) await rest()`+ends))
	assert.Equal(t, `3000000,xxxx`, asksReader(t,
		`r.readAsBinaryString(new Blob(["x".repeat(`+size+`)])); while (r.readyState < 2) await rest()`+ends))
}

func TestAFileReaderIsShapedAsInChrome(t *testing.T) {
	s := run(t, fileReader)

	assert.Equal(t, "0,1,2,2,[object FileReader],true,0,1,null", s.eval(`[FileReader.EMPTY, FileReader.LOADING,
		FileReader.DONE, r.DONE, r, r instanceof EventTarget, FileReader.length, r.readAsText.length,
		String(r.onload)].join()`))
}

func TestAPortHearsOfTheOthersCloseFromLight(t *testing.T) {
	s := run(t, `<script>let heard = "";
		const { port1, port2 } = new MessageChannel();
		port1.onclose = (event) => { heard += event.isTrusted; };
		port2.close();</script>`)

	s.frames("the close", func() bool { return s.eval(`heard`) != "" })
	assert.Equal(t, "true", s.eval(`heard`))
}
