//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import "testing"

// As Chrome 159: what a script waits for of a transition it listed always comes.
func TestATransitionAScriptListedSettles(t *testing.T) {
	for name, c := range map[string]struct{ act, want string }{
		"over by itself":   {`e.style.transitionDuration = "50ms"; begin();`, "came,finished,100,true,0,finish"},
		"its class gone":   {`begin(); e.className = "";`, "AbortError,idle,,false,0,cancel"},
		"its style gone":   {`begin(); e.style.transition = "none";`, "AbortError,idle,,false,0,cancel"},
		"taken out":        {`begin(); e.remove();`, "AbortError,idle,,false,0,cancel"},
		"finished by hand": {`begin(); a.finish();`, "came,finished,100,true,0,finish"},
		"sought past":      {`begin(); a.currentTime = 90000;`, "came,finished,100,true,0,finish"},
	} {
		t.Run(name, func(t *testing.T) {
			s := show(t)
			srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<style>
				#e { width: 10px; transition: width 50s linear; }
				#e.on { width: 20px; }
				</style><p id="e"></p><p id="out"></p><script>
				const e = document.getElementById("e"), heard = [];
				let a, ends;
				const begin = () => {
					e.offsetWidth;
					e.className = "on";
					[a] = e.getAnimations();
					ends = a.finished.then((over) => (over === a ? "came" : "another"), (why) => why.name);
					a.onfinish = () => heard.push("finish");
					a.oncancel = () => heard.push("cancel");
				};
				requestAnimationFrame(async () => {
					`+c.act+`
					const how = await ends;
					await new Promise((done) => setTimeout(done, 100));
					const { duration } = a.effect.getTiming(), past = a.currentTime >= duration;
					const share = a.currentTime === null ? "" : past ? 100 : 0;
					document.getElementById("out").textContent =
						[how, a.playState, share, past, e.getAnimations().length, heard.join(" ")].join();
				});
				</script>`)})

			s.visit(srv.URL + "/")
			s.until("the page told", func() bool { return s.pageText("out") != "" })

			equal(t, "the page told", []string{s.pageText("out")}, []string{c.want})
		})
	}
}
