//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"net/http"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/image/font/gofont/gobold"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/pkg/fetch"
)

// fontFile is where the one font of these tests is, and everything else is not.
const fontFile = "https://fonts.test/bold.ttf"

// fontTold is what a page tells once body, which may await, has pushed it to log, and how often it asked for the
// font.
func fontTold(t *testing.T, body string) (string, int) {
	t.Helper()

	asked := 0
	kept := &blobs{objects: objects{func(string) {}}}
	s := &scripted{t: t}
	s.start(`<p><span id="text">text</span></p><script>
		window.log = [];
		window.over = false;
		const file = "`+fontFile+`", url = "url(" + file + ")";
		const fails = async (promise) => { try { await promise; return "came"; } catch (e) { return e.name; } };
		const later = () => new Promise((done) => setTimeout(done, 50));
		(async () => { `+body+` })().catch((e) => log.push("broke " + e)).then(() => { over = true; });
	</script>`, dom.Host{Objects: kept, Fetch: func(q dom.Request, done func(dom.Response)) func() {
		answer := dom.Response{Status: http.StatusNotFound, Address: q.Address, Kind: string(fetch.Shared)}
		if q.Address == fontFile {
			asked++
			answer.Status, answer.Body = http.StatusOK, gobold.TTF
		}
		go done(answer)

		return func() {}
	}})
	s.frames("the page is done", func() bool { return s.eval(`String(over)`) == "true" })

	return s.eval(`log.join("|")`), asked
}

// blobs keeps the one thing a page gave an address.
type blobs struct {
	objects
	data []byte
}

func (b *blobs) Keep(_ string, data []byte) string {
	b.data = data

	return "blob:https://page.test/made"
}

func (b *blobs) Read(string) (string, []byte, bool) { return "", b.data, b.data != nil }

func (b *blobs) Revoke(string, []any, bool) { b.data = nil }

// What each says is Chrome 159's.
func TestAFontFaceReadsItsFamilyItsSourceAndItsDescriptors(t *testing.T) {
	for _, c := range []struct{ name, asked, want string }{
		{"a family", `new FontFace("A", url).family`, "A"},
		{"a family of two words", `new FontFace("A B", url).family`, `"A B"`},
		{"a family in quotes", `new FontFace("'A B'", url).family`, `"'A B'"`},
		{"two families", `new FontFace("A, B", url).family`, `"A, B"`},
		{"a family of CSS's own", `new FontFace("serif", url).family`, `"serif"`},
		{"no family", `new FontFace("", url).family`, `""`},
		{"a family set", `const f = new FontFace("A", url); f.family = "C D"; return f.family`, "C D"},
		{"nothing said", `const f = new FontFace("A", url);
			return [f.style, f.weight, f.stretch, f.width, f.unicodeRange, f.variant, f.featureSettings,
				f.variationSettings, f.display, f.ascentOverride, f.descentOverride, f.lineGapOverride, f.sizeAdjust,
				f.status].join()`,
			"normal,normal,normal,normal,U+0-10FFFF,normal,normal,normal,auto,normal,normal,normal,100%,unloaded"},
		{"two weights", `new FontFace("A", url, { weight: "100 900" }).weight`, "100 900"},
		{"a wrong weight", `const f = new FontFace("A", url, { weight: "1001" }); return f.status + f.weight`, "errornormal"},
		{"a wrong weight set", `new FontFace("A", url).weight = "bolder"`, "SyntaxError"},
		{"an angle", `new FontFace("A", url, { style: "oblique 10deg" }).style`, "oblique 10deg"},
		{"a wrong style", `new FontFace("A", url, { style: "nonsense" }).status`, "error"},
		{"two widths", `new FontFace("A", url, { stretch: "50% 200%" }).stretch`, "50% 200%"},
		{"a range", `new FontFace("A", url, { unicodeRange: "U+0-7F, U+100" }).unicodeRange`, "U+0-7F, U+100"},
		{"a wrong range", `new FontFace("A", url, { unicodeRange: "nonsense" }).status`, "error"},
		{"a display", `new FontFace("A", url, { display: "swap" }).display`, "swap"},
		{"a wrong display", `new FontFace("A", url, { display: "nonsense" }).status`, "error"},
		{"features", `new FontFace("A", url, { featureSettings: "'liga' 0" }).featureSettings`, `"liga" 0`},
		{"axes", `new FontFace("A", url, { variationSettings: "'wght' 400" }).variationSettings`, `"wght" 400`},
		{"an ascent", `new FontFace("A", url, { ascentOverride: "90%" }).ascentOverride`, "90%"},
		{"a wrong ascent", `new FontFace("A", url, { ascentOverride: "-1%" }).status`, "error"},
		{"a wrong size", `new FontFace("A", url).sizeAdjust = "nonsense"`, "SyntaxError"},
		{"a source with a format", `new FontFace("A", "url(a.ttf) format('truetype')").status`, "unloaded"},
		{"a source of the machine's", `new FontFace("A", "local(Arial), " + url).status`, "unloaded"},
		{"a wrong source", `new FontFace("A", "nonsense").status`, "error"},
		{"one argument", `new FontFace("A")`, "TypeError"},
		{"its name", `Object.prototype.toString.call(new FontFace("A", url))`, "[object FontFace]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, `<script>const url = "url(/a.ttf)";
				const ask = (f) => { try { return String(f()); } catch (e) { return e.name; } };</script>`)
			asked := `() => (` + c.asked + `)`
			if len(c.asked) > 6 && c.asked[:6] == "const " {
				asked = `() => { ` + c.asked + ` }`
			}

			assert.Equal(t, c.want, s.eval(`ask(`+asked+`)`))
		})
	}
}

func TestAFontFaceIsLoadedAndDrawsTheTextOnceAdded(t *testing.T) {
	told, asked := fontTold(t, `
		const text = document.getElementById("text"), face = new FontFace("Made", url);
		text.style.fontFamily = "Made, sans-serif";
		const plain = text.offsetWidth, loading = face.load();
		log.push(face.status, loading === face.loaded, document.fonts.status);
		log.push((await loading) === face, face.status, text.offsetWidth === plain, document.fonts.check("16px Made"));
		log.push(document.fonts.add(face) === document.fonts, document.fonts.size, text.offsetWidth > plain);
		log.push(document.fonts.check("16px Made"), (await document.fonts.load("16px Made"))[0] === face);
		log.push(document.fonts.delete(face), document.fonts.delete(face), text.offsetWidth === plain);`)

	assert.Equal(t, "loading|true|loaded|true|loaded|true|true|true|1|true|true|true|true|false|true", told)
	assert.Equal(t, 1, asked, "the file is asked for once")
}

func TestAFontFaceSaysItsDescriptorsAsChrome(t *testing.T) {
	told, _ := fontTold(t, `
		const said = (key, name, ...values) => {
			for (const value of values) {
				const face = new FontFace("Made", url, { [key]: value });
				log.push(face.status === "error" ? "error" : face[name]);
			}
		};
		said("width", "stretch", "expanded", "nonsense");
		log.push(new FontFace("Made", url, { stretch: "nonsense", width: "expanded" }).stretch);
		said("unicodeRange", "unicodeRange", "U+0020-007F", "u+4??", "U+??", "U+41-41", "U+50-40", "U+110000");
		said("featureSettings", "featureSettings", "'liga' 1", "'liga' off", "'liga' on, 'smcp'  2");`)

	stretches, ranges := "expanded|error|expanded", "U+20-7F|U+400-4FF|U+0-FF|U+41|error|error"
	features := `"liga"|"liga" 0|"liga", "smcp" 2`
	assert.Equal(t, stretches+"|"+ranges+"|"+features, told)
}

func TestDocumentFontsIsReadyOnceItHasToldWhatCame(t *testing.T) {
	told, _ := fontTold(t, `
		const face = new FontFace("Made", url), fonts = document.fonts;
		for (const type of ["loading", "loadingdone"]) fonts.addEventListener(type, () => log.push(type));
		fonts.add(face);
		await face.load();
		await fonts.ready;
		log.push("ready");`)

	assert.Equal(t, "loading|loadingdone|ready", told)
}

func TestDocumentFontsChecksALoadedFaceThatNoTextUses(t *testing.T) {
	told, _ := fontTold(t, `
		const face = new FontFace("Made", url), other = new FontFace("Other", url), fonts = document.fonts;
		const sheet = document.createElement("style");
		sheet.textContent = "@font-face { font-family: Written; src: " + url + "; }";
		document.head.append(sheet);
		await face.load();
		fonts.add(face);
		fonts.add(other);
		log.push(fonts.check("16px Made"), fonts.check("16px Made, sans-serif"), fonts.check("16px Made", "\u4e00"));
		log.push(fonts.check("16px Other"), fonts.check("16px Made, Written"), fonts.check("16px Made, Other"));`)

	assert.Equal(t, "true|true|true|false|false|false", told)
}

func TestAFontFaceAddedBeforeItIsLoadedComesWhenTextNeedsIt(t *testing.T) {
	told, asked := fontTold(t, `
		const text = document.getElementById("text"), face = new FontFace("Made", url);
		text.style.fontFamily = "sans-serif";
		const plain = text.offsetWidth;
		for (const type of ["loading", "loadingdone", "loadingerror"])
			document.fonts.addEventListener(type, (e) => log.push(type + " " + e.fontfaces.map((f) => f.family)));
		document.fonts.add(face);
		log.push(face.status, document.fonts.check("16px Made"));
		text.style.fontFamily = "Made, sans-serif";
		text.offsetWidth;
		log.push(face.status);
		await document.fonts.ready;
		await face.loaded;
		await later();
		log.push(face.status, text.offsetWidth > plain);`)

	assert.Equal(t, "unloaded|false|loading|loading |loadingdone Made|loaded|true", told)
	assert.Equal(t, 1, asked)
}

func TestAFontFaceThatDoesNotComeSaysSo(t *testing.T) {
	told, _ := fontTold(t, `
		const face = new FontFace("Lost", "url(https://fonts.test/gone.ttf)");
		document.fonts.onloadingerror = (e) => log.push("heard " + e.fontfaces[0].family);
		document.fonts.add(face);
		log.push(await fails(face.load()), face.status, document.fonts.check("16px Lost"), await fails(face.load()));
		await later();`)

	assert.Equal(t, "NetworkError|error|false|NetworkError|heard Lost", told)
}

func TestAFontFaceTriesItsSourcesInTurn(t *testing.T) {
	told, _ := fontTold(t, `
		const face = new FontFace("Made", "url(https://fonts.test/gone.ttf), url(x.svg) format('svg'), " + url);
		await face.load();
		log.push(face.status);`)

	assert.Equal(t, "loaded", told)
}

// nowhere is a font that no machine has.
const nowhere = `local("no-such-font-9a1a9f78")`

func TestAFontFaceOfAFontTheMachineLacksDrawsWithItsFile(t *testing.T) {
	told, asked := fontTold(t, `
		const text = document.getElementById("text"), face = new FontFace("Made", '`+nowhere+`, ' + url);
		text.style.fontFamily = "sans-serif";
		const plain = text.offsetWidth;
		document.fonts.add(face);
		text.style.fontFamily = "Made, sans-serif";
		await face.loaded;
		await document.fonts.ready;
		await later();
		log.push(face.status, text.offsetWidth > plain, document.fonts.status);`)

	assert.Equal(t, "loaded|true|loaded", told)
	assert.Equal(t, 1, asked)
}

func TestAFontFaceOfOnlyAFontTheMachineLacksFails(t *testing.T) {
	told, asked := fontTold(t, `
		const alone = new FontFace("Alone", '`+nowhere+`'), drawn = new FontFace("Drawn", '`+nowhere+`');
		log.push(await fails(alone.load()), alone.status);
		document.fonts.add(drawn);
		document.getElementById("text").style.fontFamily = "Drawn, sans-serif";
		log.push(await fails(drawn.loaded), drawn.status);
		await document.fonts.ready;
		log.push(document.fonts.status);`)

	assert.Equal(t, "NetworkError|error|NetworkError|error|loaded", told)
	assert.Zero(t, asked)
}

func TestAFontFaceOfAFontOfTheMachineAsksForNoFile(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS has Arial for sure")
	}
	told, asked := fontTold(t, `
		await later();
		const lone = new FontFace("Lone", "local(Arial)"), face = new FontFace("Made", "local(Arial), " + url);
		await Promise.all([lone.load(), face.load()]);
		document.fonts.add(face);
		log.push(lone.status, face.status, document.fonts.check("16px Made"));`)

	assert.Equal(t, "loaded|loaded|true", told)
	assert.Zero(t, asked)
}

func TestAFontFaceTakesBytes(t *testing.T) {
	told, _ := fontTold(t, `
		const bytes = await (await fetch(file)).arrayBuffer(), text = document.getElementById("text");
		text.style.fontFamily = "sans-serif";
		const plain = text.offsetWidth, whole = new FontFace("Made", bytes), bad = new FontFace("Bad", new ArrayBuffer(8));
		log.push(whole.status, new FontFace("Seen", new Uint8Array(bytes)).status, bad.status, await fails(bad.loaded));
		document.fonts.add(whole);
		text.style.fontFamily = "Made, sans-serif";
		log.push(text.offsetWidth > plain);`)

	assert.Equal(t, "loaded|loaded|error|SyntaxError|true", told)
}

func TestDocumentFontsListsTheFacesAdded(t *testing.T) {
	told, _ := fontTold(t, `
		const one = new FontFace("One", url), two = new FontFace("Two", url), set = document.fonts;
		set.add(one).add(two).add(one);
		log.push([...set].map((f) => f.family), [...set.keys()].length, [...set.entries()][1][0] === two, set.has(two));
		set.forEach((a, b, c) => log.push(a === b && c === set));
		try { set.add({}); } catch (e) { log.push(e.name); }
		set.clear();
		log.push(set.size, set.has(two));
		const e = new FontFaceSetLoadEvent("x", { fontfaces: [one] });
		log.push(e.type, e.fontfaces[0] === one, Object.isFrozen(e.fontfaces));`)

	assert.Equal(t, "One,Two|2|true|true|true|true|TypeError|0|false|x|true|true", told)
}

func TestDocumentFontsTakesTheFacesThatChromeTakes(t *testing.T) {
	const ranges = `fonts.add(new FontFace("Made", url, { unicodeRange: "U+0-7F" }));
		fonts.add(new FontFace("Made", url, { unicodeRange: "U+400-4FF" }));`
	weights := func(one, other string) string {
		return `fonts.add(new FontFace("Made", url, { weight: "` + one + `" }));
			fonts.add(new FontFace("Made", url, { weight: "` + other + `" }));`
	}

	for _, c := range []struct{ name, page, want string }{
		{"of two ranges", ranges + `await takes("16px Made", "a");`, "1: loaded unloaded"},
		{"lighter than 400", weights("300", "500") + `await takes("16px Made");`, "1: unloaded loaded"},
		{"300 has no heavier", weights("100", "400") + `await takes("300 16px Made");`, "1: loaded unloaded"},
		{"heavier than 500", weights("500", "900") + `await takes("600 16px Made");`, "1: unloaded loaded"},
		{"of the normal width", `fonts.add(new FontFace("Made", url, { stretch: "condensed" }));
			fonts.add(new FontFace("Made", url));
			await takes("16px Made");`, "1: unloaded loaded"},
		{"bold", weights("400", "700") + `await takes("bold 16px Made");`, "1: unloaded loaded"},
		{"of each family", `fonts.add(new FontFace("Made", url)); fonts.add(new FontFace("Other", url));
			await takes("16px Made, Other");`, "2: loaded loaded"},
		{"lost, in another case", `fonts.add(new FontFace("Made", "url(https://fonts.test/gone.ttf)"));
			log.push(await fails(fonts.load("16px made")));`, "NetworkError"},
		{"ready by its range", `const a = new FontFace("Made", url, { unicodeRange: "U+0-7F" });
			const b = new FontFace("Made", "url(https://fonts.test/gone.ttf)", { unicodeRange: "U+400-4FF" });
			await a.load();
			fonts.add(a).add(b);
			log.push(fonts.check("16px made", "a"), fonts.check("16px Made", "\u0410"));
			await fails(b.load());
			log.push(fonts.check("16px Made", "a"));`, "true|false|true"},
	} {
		t.Run(c.name, func(t *testing.T) {
			told, _ := fontTold(t, `const fonts = document.fonts;
				const takes = async (font, text) => {
					const faces = await fonts.load(font, text);
					log.push(faces.length + ": " + [...fonts].map((face) => face.status).join(" "));
				};
				`+c.page)

			assert.Equal(t, c.want, told)
		})
	}
}

func TestABrokenLocalLeavesTheOtherFacesAlone(t *testing.T) {
	for source, status := range map[string]string{
		`local("abc), `:         "unloaded",
		`local(a{b), `:          "error",
		`local("Foo (Bold)"), `: "unloaded",
		`local('say "hi"'), `:   "unloaded",
		`local("a\\\\"), `:      "unloaded",
	} {
		t.Run(source, func(t *testing.T) {
			told, _ := fontTold(t, `
				const text = document.getElementById("text"), good = new FontFace("Made", url);
				text.style.fontFamily = "sans-serif";
				const plain = text.offsetWidth, other = new FontFace("Other", `+"`"+source+"`"+` + url);
				document.fonts.add(other);
				await good.load();
				document.fonts.add(good);
				text.style.fontFamily = "Made, sans-serif";
				log.push(other.status, text.offsetWidth > plain);`)

			assert.Equal(t, status+"|true", told)
		})
	}
}

func TestBrokenFeaturesLeaveTheOtherFacesAlone(t *testing.T) {
	for features, want := range map[string]string{
		`"liga`:         `"liga"`,
		`'li"a' 1`:      `"li\"a"`,
		`"liga" 1 /*`:   `"liga"`,
		`"liga", "sm`:   "error",
		`"liga" 1; } x`: "error",
	} {
		t.Run(features, func(t *testing.T) {
			told, _ := fontTold(t, `
				const text = document.getElementById("text"), good = new FontFace("Made", url);
				text.style.fontFamily = "sans-serif";
				const plain = text.offsetWidth, other = new FontFace("Other", url, { featureSettings: `+"`"+features+"`"+` });
				document.fonts.add(other);
				await good.load();
				document.fonts.add(good);
				text.style.fontFamily = "Made, sans-serif";
				log.push(other.status === "error" ? "error" : other.featureSettings, text.offsetWidth > plain);`)

			assert.Equal(t, want+"|true", told)
		})
	}
}

func TestAFontFaceTakesTheAddressOfABlob(t *testing.T) {
	told, asked := fontTold(t, `
		const address = URL.createObjectURL(new Blob([await (await fetch(file)).arrayBuffer()]));
		const face = new FontFace("Made", "url(" + address + ")");
		log.push(await fails(face.load()), face.status);
		URL.revokeObjectURL(address);
		log.push(await fails(new FontFace("Gone", "url(" + address + ")").load()));`)

	assert.Equal(t, "came|loaded|NetworkError", told)
	assert.Equal(t, 1, asked, "only the fetch of the page asks for the file")
}

func TestDocumentFontsIsSilentOfAFaceThatIsNotAdded(t *testing.T) {
	told, _ := fontTold(t, `
		for (const type of ["loading", "loadingdone"]) document.fonts.addEventListener(type, () => log.push(type));
		await fails(new FontFace("Lone", '`+nowhere+`').load());
		await fails(new FontFace("Made", '`+nowhere+`, ' + url).load());
		await later();
		log.push("end");`)

	assert.Equal(t, "end", told)
}
