//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/image/font/gofont/gobold"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/pkg/fetch"
)

// ownTold is what a page with that style tells once body, which may await, has pushed it to log. Its fonts are at
// HERE, and gone.ttf is not there.
func ownTold(t *testing.T, style, body string) string {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/gone.ttf" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(gobold.TTF)
	}))
	t.Cleanup(srv.Close)

	page := `<style id="sheet">` + style + `</style><p><span id="text">text</span></p><script>
		window.log = [];
		window.over = false;
		const set = document.fonts, rules = document.getElementById("sheet").sheet, url = "url(HERE/made.ttf)";
		const names = () => [...set].map((face) => face.family).join();
		const find = (name) => [...set].find((face) => face.family === name);
		const fails = async (promise) => { try { await promise; return "came"; } catch (e) { return e.name; } };
		const later = () => new Promise((done) => setTimeout(done, 50));
		(async () => { ` + body + ` })().catch((e) => log.push("broke " + e)).then(() => { over = true; });
	</script>`
	page = strings.ReplaceAll(page, "HERE", srv.URL)
	s := &scripted{t: t}
	s.start(page, dom.Host{Fetch: func(q dom.Request, done func(dom.Response)) func() {
		answer := dom.Response{Status: http.StatusOK, Address: q.Address, Kind: string(fetch.Shared), Body: gobold.TTF}
		go done(answer)

		return func() {}
	}})
	s.frames("the page is done", func() bool { return s.eval(`String(over)`) == "true" })

	return s.eval(`log.join("|")`)
}

// ownFace is an @font-face of that family, with more descriptors.
func ownFace(family, more string) string {
	return "@font-face { font-family: " + family + "; src: url(HERE/" + family + ".ttf); " + more + " } "
}

// What each says is Chrome 159's.

func TestDocumentFontsListsThePagesOwnFaces(t *testing.T) {
	style := ownFace("First", "") +
		"@media print { " + ownFace("Printed", "") + " } @media screen { " + ownFace("Screened", "") + " } " +
		"@font-face { font-family: NoSource } @supports (color: red) { @layer a { " + ownFace("Layered", "") + " } } " +
		ownFace("Twice", "") + ownFace("Twice", "")
	told := ownTold(t, style, `
		const first = find("First"), made = new FontFace("Made", url);
		log.push(names(), set.size, first === find("First"), first instanceof FontFace, first.status);
		set.add(made);
		log.push(names(), set.has(first), set.add(first) === set, set.delete(first), set.size);
		set.clear();
		log.push(names());`)

	assert.Equal(t, "First,Screened,Layered,Twice,Twice|5|true|true|unloaded|"+
		"First,Screened,Layered,Twice,Twice,Made|true|true|false|6|First,Screened,Layered,Twice,Twice", told)
}

func TestAFaceOfThePageSaysItsRulesDescriptors(t *testing.T) {
	style := ownFace("Full", `unicode-range: U+4??; font-style: oblique 10deg; font-weight: bold; font-display: swap;
		font-feature-settings: "smcp" off; ascent-override: 50%; font-stretch: ultra-expanded;`) +
		ownFace("Wide", "font-width: 75%; font-weight: nonsense;") +
		`@font-face { font-family: "Two Words"; src: url(HERE/two.ttf); }`
	told := ownTold(t, style, `
		const full = find("Full"), wide = find("Wide");
		log.push(full.unicodeRange, full.style, full.weight, full.display, full.featureSettings, full.ascentOverride);
		log.push(full.stretch, wide.stretch, wide.width, wide.weight, find("Two Words") !== undefined);`)

	assert.Equal(t, `U+400-4FF|oblique 10deg|bold|swap|"smcp" 0|50%|ultra-expanded|75%|75%|normal|true`, told)
}

func TestAFaceOfThePageTellsHowItLoads(t *testing.T) {
	told := ownTold(t, ownFace("First", "")+ownFace("gone", "font-weight: bold;"), `
		const first = find("First"), gone = find("gone"), text = document.getElementById("text");
		const plain = text.offsetWidth, heard = [];
		const tell = (e) => heard.push(e.type + "(" + e.fontfaces.map((f) => f.family) + ")");
		for (const type of ["loading", "loadingdone", "loadingerror"]) set.addEventListener(type, tell);
		text.style.fontFamily = "First";
		text.offsetWidth;
		log.push(first.status, set.status);
		await first.loaded;
		log.push(first.status);
		await set.ready;
		await later();
		log.push(text.offsetWidth !== plain, (await set.load("16px First"))[0] === first);
		log.push(await fails(gone.load()), gone.status, set.check("bold 16px gone"));
		await later();
		log.push(heard.join(" "));`)

	assert.Equal(t, "loading|loading|loaded|true|true|NetworkError|error|false|"+
		"loading() loadingdone(First) loading() loadingdone() loadingerror(gone)", told)
}

func TestAFaceOfThePageFollowsItsRule(t *testing.T) {
	told := ownTold(t, ownFace("First", "")+ownFace("Later", ""), `
		const first = find("First"), last = find("Later");
		rules.cssRules[0].style.fontWeight = "300";
		log.push(first.weight, find("First") === first, find("First").weight, find("Later") === last);
		rules.insertRule("@font-face { font-family: Put; src: " + url + " }", 0);
		log.push(names());
		rules.deleteRule(0);
		rules.disabled = true;
		log.push(names() + "-" + set.has(last));
		rules.disabled = false;
		const kept = find("Later");
		document.getElementById("sheet").remove();
		log.push(names() + "-" + kept.family, await fails(kept.load()));
		set.add(kept);
		log.push(names(), set.has(kept));`)

	assert.Equal(t, "normal|false|300|true|Put,First,Later|-false|-Later|came|Later|true", told)
}

func TestAFaceThatLeftItsRuleStillDrawsOnceAdded(t *testing.T) {
	told := ownTold(t, ownFace("First", ""), `
		const first = find("First"), text = document.getElementById("text"), sheet = document.getElementById("sheet");
		text.style.fontFamily = "sans-serif";
		const plain = text.offsetWidth;
		await first.load();
		sheet.remove();
		set.add(first);
		text.style.fontFamily = "First, sans-serif";
		text.offsetWidth;
		await set.ready;
		await later();
		log.push(first.status, text.offsetWidth > plain);`)

	assert.Equal(t, "loaded|true", told)
}
