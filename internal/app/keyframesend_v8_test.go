//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import "testing"

// As Chrome 159: an animation that no fill keeps leaves the list once it is over, and each tells its end.
func TestAnAnimationOfKeyframesTellsItsEnd(t *testing.T) {
	s := show(t)
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<style>
		@keyframes b { to { margin-left: 50px } }
		#e { animation: b 50ms linear; }
		#f { animation: b 50ms linear forwards; }
		</style><p id="e">e</p><p id="f">f</p><p id="out"></p><script>
		const told = [], all = ["e", "f"].map((id) => document.getElementById(id));
		const ends = all.map((each) => {
			const [over] = each.getAnimations();
			over.onfinish = () => told.push(each.id + " finish");
			return over.finished;
		});
		Promise.all(ends).then((over) => setTimeout(() => {
			const left = all.map((each) => each.getAnimations().length);
			document.getElementById("out").textContent =
				[...told.sort(), ...over.map((each) => each.playState), ...left].join();
		}));
		</script>`)})

	s.visit(srv.URL + "/")
	s.until("the page told", func() bool { return s.pageText("out") != "" })

	equal(t, "the page told", []string{s.pageText("out")}, []string{"e finish,f finish,finished,finished,0,1"})
}

func TestAnAnimationOfKeyframesThatIsOverIsSteppedNoMore(t *testing.T) {
	s := show(t)
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<style>
		@keyframes b { to { margin-left: 50px } }
		p { animation: b 50s linear forwards; }
		</style><p id="e"></p><p id="f"></p><p id="out"></p><script>
		const steps = [0, 0];
		const [over, runs] = ["e", "f"].map((id) => document.getElementById(id).getAnimations()[0]);
		over.finish();
		let frames = 0;
		const count = () => {
			if (++frames === 3) [over, runs].forEach((each, i) => { each._update = () => { steps[i]++; }; });
			if (frames < 12) requestAnimationFrame(count);
			else document.getElementById("out").textContent = (steps[0] === 0) + " " + (steps[1] > 0) + " " + over.playState;
		};
		requestAnimationFrame(count);
		</script>`)})

	s.visit(srv.URL + "/")
	s.until("the page told", func() bool { return s.pageText("out") != "" })

	equal(t, "the page told", []string{s.pageText("out")}, []string{"true true finished"})
}

// As Chrome 159: an animation that ended is finished, and not cancelled, though the page takes its
// element out as it hears of the end.
func TestAnAnimationOfKeyframesThatEndedIsNotCancelledWithItsElement(t *testing.T) {
	s := show(t)
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<style>
		@keyframes b { to { margin-left: 50px } }
		#e { animation: b 1ms linear; }
		</style><p id="e">e</p><p id="out"></p><script>
		const e = document.getElementById("e");
		const [over] = e.getAnimations();
		e.addEventListener("animationend", () => e.remove());
		const tell = (how) => () => { document.getElementById("out").textContent = how; };
		over.finished.then(tell("finished"), tell("cancelled"));
		</script>`)})

	s.visit(srv.URL + "/")
	s.until("the page told", func() bool { return s.pageText("out") != "" })

	equal(t, "the page told", []string{s.pageText("out")}, []string{"finished"})
}
