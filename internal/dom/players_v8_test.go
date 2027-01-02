//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// mediaPage has what a media tells kept in said, and still for its state.
const mediaPage = `<script>
	const said = [];
	const kinds = ["loadstart", "error", "suspend", "emptied", "play", "waiting", "timeupdate", "pause", "volumechange",
		"ratechange", "canplay", "loadedmetadata"];
	const watched = (media) => {
		for (const kind of kinds) media.addEventListener(kind, () => said.push(kind));
		return media;
	};
	const video = watched(document.createElement("video"));
	const plays = () => video.play().then(() => said.push("plays"), (error) => said.push(error.name));
	const source = (src, type) => {
		const one = document.createElement("source");
		if (type) one.type = type;
		if (src) one.src = src;
		one.addEventListener("error", () => said.push("source"));
		video.append(one);
	};
	const still = (media = video) => {
		const { networkState, readyState, error, paused, currentSrc } = media;
		return [networkState, readyState, error && error.code, paused, currentSrc.split("/").pop()].join(" ");
	};
	const wait = () => new Promise((ended) => setTimeout(ended, 60));
	let ended = "";
	const ask = async (script) => {
		const first = script();
		const soon = still();
		await first;
		await wait();
		ended = soon + " | " + said.join(" ") + " | " + still();
	};
</script>`

// TestAPlayerTellsThatItCannotPlayAsInChrome has the answers of Chrome 159 for an address that has no
// media.
func TestAPlayerTellsThatItCannotPlayAsInChrome(t *testing.T) {
	for name, c := range map[string]struct{ script, want string }{
		"without a source": {``, `0 0  true  |  | 0 0  true `},
		"src":              {`video.src = "a.mp4"`, `3 0  true  | loadstart error | 3 0 4 true a.mp4`},
		"the attribute":    {`video.setAttribute("src", "a.mp4")`, `3 0  true  | loadstart error | 3 0 4 true a.mp4`},
		"played": {
			`video.src = "a.mp4"; plays()`,
			`3 0  false  | play waiting loadstart error NotSupportedError | 3 0 4 false a.mp4`,
		},
		"played, then paused": {
			`video.src = "a.mp4"; plays(); video.pause()`,
			`3 0  true  | play waiting timeupdate pause AbortError loadstart error | 3 0 4 true a.mp4`,
		},
		"played, then src": {
			`plays(); video.src = "a.mp4"`,
			`3 0  true  | AbortError emptied loadstart error | 3 0 4 true a.mp4`,
		},
		"played once it failed": {
			`video.src = "a.mp4"; await wait(); plays()`,
			`3 0  true  | loadstart error NotSupportedError | 3 0 4 true a.mp4`,
		},
		"src twice": {
			`video.src = "a.mp4"; video.src = "b.mp4"`, `3 0  true  | emptied loadstart error | 3 0 4 true b.mp4`,
		},
		"load() once it failed": {
			`video.src = "a.mp4"; await wait(); video.load()`,
			`3 0  true  | loadstart error emptied loadstart error | 3 0 4 true a.mp4`,
		},
		"src taken away": {
			`video.src = "a.mp4"; await wait(); video.removeAttribute("src"); video.load()`,
			`3 0  true  | loadstart error emptied | 0 0  true a.mp4`,
		},
		"src set and taken away by one script": {
			`video.src = ""; video.removeAttribute("src")`, `3 0  true  |  | 0 0  true `,
		},
		"a source put in and taken out by one script": {
			`source("a.mp4"); video.firstChild.remove()`, `3 0  true  |  | 0 0  true `,
		},
		"lazy, out of the page": {`video.loading = "lazy"; video.src = "a.mp4"`, `3 0  true  |  | 1 0  true `},
		"lazy, played": {
			`video.loading = "lazy"; video.src = "a.mp4"; plays()`, `3 0  false  | play waiting | 1 0  false `,
		},
		"lazy no more": {
			`video.loading = "lazy"; video.src = "a.mp4"; await wait(); video.loading = "eager"`,
			`3 0  true  | loadstart error | 3 0 4 true a.mp4`,
		},
		"an empty src":            {`video.src = ""`, `3 0  true  | loadstart error | 3 0 4 true `},
		"load() without a source": {`video.load()`, `3 0  true  |  | 0 0  true `},
		"no preload": {
			`video.preload = "none"; video.src = "a.mp4"`, `3 0  true  | loadstart suspend | 1 0  true a.mp4`,
		},
		"no preload, played": {
			`video.preload = "none"; video.src = "a.mp4"; plays()`,
			`3 0  false  | play waiting loadstart error NotSupportedError | 3 0 4 false a.mp4`,
		},
		"no preload, load()": {
			`video.preload = "none"; video.src = "a.mp4"; video.load()`,
			`3 0  true  | emptied loadstart error | 3 0 4 true a.mp4`,
		},
		"a source": {`source("a.mp4")`, `3 0  true  | loadstart source | 3 0  true a.mp4`},
		"two sources": {
			`source("a.mp4"); source("b.webm", "video/webm")`,
			`3 0  true  | loadstart source source | 3 0  true b.webm`,
		},
		"a source of no known type": {`source("a", "video/nope")`, `3 0  true  | loadstart source | 3 0  true `},
		"a source of no address":    {`source()`, `3 0  true  | loadstart source | 3 0  true `},
		"a source, played": {
			`source("a.mp4"); plays()`, `3 0  false  | play waiting loadstart source | 3 0  false a.mp4`,
		},
		"src over a source": {
			`source("a.mp4"); video.src = "b.mp4"`, `3 0  true  | emptied loadstart error | 3 0 4 true b.mp4`,
		},
		"its sound and its speed": {
			`video.volume = 0.5; video.muted = true; video.playbackRate = 2`,
			`0 0  true  | volumechange volumechange ratechange | 0 0  true `,
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, mediaPage)
			s.eval(`ask(async () => { ` + c.script + ` }), ""`)
			s.frames("the answer", func() bool { return s.eval(`ended`) != "" })
			s.quiet()

			assert.Equal(t, c.want, s.eval(`ended`))
		})
	}
}

// TestAPlayerOfTheMarkupTellsThatItCannotPlay: a page hears of the videos it came with, and of those that
// a script writes as markup.
func TestAPlayerOfTheMarkupTellsThatItCannotPlay(t *testing.T) {
	const watches = `<script>
		const said = [];
		for (const kind of ["loadstart", "error", "suspend"]) {
			document.addEventListener(kind, (event) => said.push(kind + " " + event.target.id), true);
		}
	</script>`
	s := run(t, watches+`
		<video id="a" src="a.mp4" onerror="said.push('its own')"></video>
		<video id="b"><source id="c" src="b.mp4">No video here.</video>
		<audio id="d" preload="none" src="c.mp3"></audio>
		<video id="e"></video><div id="into"></div>`)

	s.frames("all is told", func() bool { return s.eval(`said.length`) == "7" })
	assert.Equal(t, "error a,error c,its own,loadstart a,loadstart b,loadstart d,suspend d", s.eval(`said.sort().join()`))

	s.eval(`said.length = 0; document.getElementById("into").innerHTML = '<video id="f" src="f.mp4"></video>'`)
	s.frames("the new one is told", func() bool { return s.eval(`said.length`) == "2" })
	assert.Equal(t, "loadstart f,error f", s.eval(`said.join()`))

	s.eval(`said.length = 0; document.body.prepend(document.getElementById("f"))`)
	for range 5 {
		s.rt.Frame()
	}
	assert.Equal(t, "", s.eval(`said.join()`), "one that is moved tells nothing again")
	s.quiet()
}

// TestAVideoThatAScriptPutsInTellsThatItCannotPlay: however it does, and once each.
func TestAVideoThatAScriptPutsInTellsThatItCannotPlay(t *testing.T) {
	for name, script := range map[string]string{
		"outerHTML":          `const p = document.createElement("p"); box.append(p); p.outerHTML = markup`,
		"insertAdjacentHTML": `box.insertAdjacentHTML("beforeend", markup)`,
		"a template's clone": `const from = document.createElement("template");
			from.innerHTML = markup;
			box.append(from.content.cloneNode(true))`,
		"parsed apart": `box.append(new DOMParser().parseFromString(markup, "text/html").body.firstChild)`,
		"made, then put in": `const made = document.createElement("video");
			made.src = "a.mp4";
			box.append(made)`,
		"lazy, then put in": `const made = document.createElement("video");
			made.loading = "lazy";
			made.src = "a.mp4";
			box.append(made)`,
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<div id="box" style="height: 100px"></div><script>
				const markup = '<video src="a.mp4"></video>';
				const box = document.getElementById("box");
				const said = [];
				for (const kind of ["loadstart", "error"]) box.addEventListener(kind, () => said.push(kind), true);
			</script>`)

			s.eval(`(() => { ` + script + ` })(); 0`)
			for range 12 {
				s.rt.Frame()
				s.layout()
			}

			assert.Equal(t, "loadstart error", s.eval(`said.join(" ")`))
			s.quiet()
		})
	}
}

// TestALazyVideoTellsThatItCannotPlayOnceItIsNear: the box around it says so, as light shows no video.
func TestALazyVideoTellsThatItCannotPlayOnceItIsNear(t *testing.T) {
	s := run(t, `<style>.player { width: 300px; height: 150px }</style><script>
		const said = [];
		document.addEventListener("error", (event) => said.push(event.target.id), true);
	</script>
	<div class="player"><video id="near" loading="lazy" src="a.mp4"></video></div>
	<div class="player" style="display: none"><video id="hidden" loading="lazy" src="b.mp4"></video></div>
	<div id="space" style="height: 9000px"></div>
	<div class="player"><video id="far" loading="lazy" src="c.mp4"></video></div>`)
	told := func() string {
		for range 10 {
			s.rt.Frame()
			s.layout()
		}

		return s.eval(`said.splice(0).join()`)
	}
	assert.Equal(t, "near", told())

	s.eval(`document.getElementById("space").style.height = "10px"`)
	assert.Equal(t, "far", told())
	s.quiet()
}

// TestWhatAPlayerHasIsAsInChrome asks each question of a page of its own, as some change the video.
func TestWhatAPlayerHasIsAsInChrome(t *testing.T) {
	const thrown = `const thrown = (act) => { try { act() } catch (error) { return error.name } }; `
	for name, c := range map[string]struct{ script, want string }{
		"new Audio()": {
			`String(new Audio()) + new Audio("a.mp3").getAttribute("src") + new Audio().preload`,
			"[object HTMLAudioElement]a.mp3auto",
		},
		"Audio": {`Audio.prototype === HTMLAudioElement.prototype && Audio.length === 0`, "true"},
		"its numbers": {
			`[video.duration, video.currentTime, video.volume, video.muted, video.ended].join()`,
			"NaN,0,1,false,false",
		},
		"what it holds": {`[video.buffered.length, video.seekable.length, video.videoWidth].join()`, "0,0,0"},
		"constants": {
			`[video.NETWORK_NO_SOURCE, HTMLMediaElement.HAVE_ENOUGH_DATA, MediaError.MEDIA_ERR_SRC_NOT_SUPPORTED].join()`,
			"3,4,4",
		},
		"too loud":         {thrown + `thrown(() => { video.volume = 2 })`, "IndexSizeError"},
		"no range":         {thrown + `thrown(() => video.buffered.start(0))`, "IndexSizeError"},
		"a time set":       {`video.currentTime = 5; video.currentTime`, "5"},
		"what it can play": {`video.canPlayType("video/mp4")`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, mediaPage)

			assert.Equal(t, c.want, s.eval(c.script))
		})
	}
}
