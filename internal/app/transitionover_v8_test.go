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

// The handler is there before the wait, as a page chains its steps.
func TestTheTransitionBegunAsOneEndsIsAnother(t *testing.T) {
	for name, c := range map[string]struct{ began, next string }{
		"of the same length":    {`0`, "600ms"},
		"its time looked at":    {`a.currentTime`, "600ms"},
		"of another length":     {`0`, "50s"},
		"sought, a finer time":  {`a.currentTime = 500.7`, "50s"},
		"looked at, and longer": {`a.currentTime`, "50s"},
	} {
		t.Run(name, func(t *testing.T) {
			s := show(t)
			srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<style>
				#e { width: 10px; transition: width 600ms linear; }
				#e.on { width: 20px; }
				#e.far { width: 90px; }
				</style><p id="e"></p><p id="out"></p><script>
				const e = document.getElementById("e"), heard = [];
				const watch = (each, name) => each.finished.then(
					() => heard.push(name + " came"),
					(why) => heard.push(name + " " + why.name),
				);
				let b;
				e.ontransitionend = () => {
					if (b) return;
					e.style.transitionDuration = "`+c.next+`";
					e.className = "far";
					[b] = e.getAnimations();
					watch(b, "b");
					const told = [b === a, b.playState];
					setTimeout(() => {
						document.getElementById("out").textContent = [...told, heard.join(" "), a.playState].join();
					}, 20);
				};
				e.offsetWidth;
				e.className = "on";
				const [a] = e.getAnimations();
				watch(a, "a");
				requestAnimationFrame(() => { `+c.began+`; });
				</script>`)})

			s.visit(srv.URL + "/")
			s.until("the page told", func() bool { return s.pageText("out") != "" })

			equal(t, "the page told", []string{s.pageText("out")}, []string{"false,running,a came,finished"})
		})
	}
}

func TestATransitionOfAPseudoElementEndsAlone(t *testing.T) {
	s := show(t)
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<style>
		#e { width: 10px; transition: width 100ms 50s linear; }
		#e::before { content: "x"; display: block; width: 1px; transition: width 100ms linear; }
		#e.on, #e.on::before { width: 20px; }
		</style><p id="e"></p><p id="out"></p><script>
		const e = document.getElementById("e");
		e.addEventListener("transitionend", () => setTimeout(() => {
			document.getElementById("out").textContent = a.playState + " " + (a === e.getAnimations()[0]);
		}));
		e.offsetWidth;
		e.className = "on";
		const [a] = e.getAnimations();
		</script>`)})

	s.visit(srv.URL + "/")
	s.until("the page told", func() bool { return s.pageText("out") != "" })

	equal(t, "the page told", []string{s.pageText("out")}, []string{"running true"})
}

// Two end in one frame, and the handler of the first begins and lists the next of both.
func TestTwoTransitionsThatEndTogetherBothCome(t *testing.T) {
	s := show(t)
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<style>
		#e { width: 10px; height: 10px; transition: width 300ms linear, height 300ms linear; }
		#e.on { width: 20px; height: 20px; }
		#e.far { width: 90px; height: 90px; transition-duration: 50s; }
		</style><p id="e"></p><p id="out"></p><script>
		const e = document.getElementById("e"), heard = [];
		const how = (each) => each.finished.then(() => "came", (why) => why.name);
		e.addEventListener("transitionend", () => {
			e.className = "far";
			next = e.getAnimations();
		}, { once: true });
		let next;
		e.offsetWidth;
		e.className = "on";
		Promise.all(e.getAnimations().map(how)).then((ends) => {
			document.getElementById("out").textContent = [...ends, ...next.map((each) => each.playState)].join();
		});
		</script>`)})

	s.visit(srv.URL + "/")
	s.until("the page told", func() bool { return s.pageText("out") != "" })

	equal(t, "the page told", []string{s.pageText("out")}, []string{"came,came,running,running"})
}

// Each one listed is stepped once a frame while it runs, and never again once it is over.
func TestATransitionThatIsOverIsSteppedNoMore(t *testing.T) {
	s := show(t)
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<style>
		p { width: 10px; transition: width 50s linear; }
		p.on { width: 20px; }
		</style><p id="e"></p><p id="f"></p><p id="out"></p><script>
		const steps = [0, 0], all = ["e", "f"].map((id) => document.getElementById(id));
		for (const each of all) {
			each.offsetWidth;
			each.className = "on";
		}
		const [over, runs] = all.map((each) => each.getAnimations()[0]);
		over.finish();
		[over, runs].forEach((each, i) => { each._update = () => { steps[i]++; }; });
		let frames = 0;
		const count = () => {
			if (++frames < 10) requestAnimationFrame(count);
			else document.getElementById("out").textContent = (steps[0] === 0) + " " + (steps[1] > 0);
		};
		requestAnimationFrame(count);
		</script>`)})

	s.visit(srv.URL + "/")
	s.until("the page told", func() bool { return s.pageText("out") != "" })

	equal(t, "the page told", []string{s.pageText("out")}, []string{"true true"})
}
