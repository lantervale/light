//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import "testing"

func TestAnEmptyFrameTellsItsLoadBeforeWhatFollowsIt(t *testing.T) {
	const where = `const where = (frame) => frame.contentDocument.location.pathname;`
	for _, c := range []struct{ name, markup, want string }{
		{"as it is inserted", `<script>
			const heard = [];
			const frame = document.createElement("iframe");
			frame.onload = () => heard.push("load");
			document.body.append(frame);
			heard.push("inserted");
			setTimeout(() => { document.title = heard.join(); }, 200);
		</script>`, "load,inserted"},
		{"with what it is in", `<script>
			const heard = [];
			const around = document.createElement("div");
			const frame = around.appendChild(document.createElement("iframe"));
			frame.onload = () => heard.push("load");
			heard.push("held");
			document.body.append(around);
			heard.push("inserted");
			setTimeout(() => { document.title = heard.join(); }, 200);
		</script>`, "held,load,inserted"},
		{"before a form is sent to it", `<form id="sent" action="/answer" method="post" target="aim"></form>
			<script>` + where + `
			const frame = document.createElement("iframe");
			frame.name = "aim";
			document.body.append(frame);
			sent.submit();
			frame.onload = () => { document.title = where(frame); };
		</script>`, "/answer"},
		{"not at all once a form is sent to it", `<form id="sent" action="/answer"></form>
			<iframe id="one" name="first"></iframe><iframe id="two" name="second"></iframe><script>` + where + `
			const heard = [];
			const hears = (frame) => { frame.onload = () => {
				heard.push(where(frame));
				if (heard.length === 2) document.title = heard.join();
			}; };
			hears(one);
			hears(two);
			sent.target = "first";
			sent.submit();
			sent.target = "second";
			sent.submit();
		</script>`, "/answer,/answer"},
		{"with a text for an answer", `<form id="sent" action="/text" target="aim"></form><script>
			const frame = document.createElement("iframe");
			frame.name = "aim";
			document.body.append(frame);
			sent.submit();
			frame.onload = () => { document.title = frame.contentDocument.body.textContent; };
		</script>`, "a <b> of text"},
		{"with nothing for an answer", `<form id="sent" action="/nothing" target="aim"></form><script>` + where + `
			const frame = document.createElement("iframe");
			frame.name = "aim";
			document.body.append(frame);
			sent.submit();
			frame.onload = () => { document.title = where(frame) + frame.contentDocument.body.childNodes.length; };
		</script>`, "/nothing0"},
		{"for each of two of one name, one after the other", `<form id="sent" action="/answer" target="aim"></form><script>` +
			where + `
			const named = () => {
				const frame = document.createElement("iframe");
				frame.name = "aim";
				document.body.append(frame);
				sent.submit();
				return frame;
			};
			const first = named();
			first.onload = () => {
				first.remove();
				const second = named();
				second.onload = () => { document.title = where(second); };
			};
		</script>`, "/answer"},
		{"before the page that has it written", `<iframe id="written"></iframe><script>
			const heard = [];
			written.onload = () => heard.push("frame");
			onload = () => {
				heard.push("page");
				setTimeout(() => { document.title = heard.join(); }, 100);
			};
		</script>`, "frame,page"},
		{"not again as it is moved", `<div id="there"></div><script>
			const heard = [];
			const frame = document.createElement("iframe");
			frame.onload = () => heard.push("load");
			document.body.append(frame);
			there.moveBefore(frame, null);
			setTimeout(() => { document.title = heard.join(); }, 200);
		</script>`, "load"},
		{"once all that came with it is in", `<script>
			const heard = [];
			const both = document.createDocumentFragment();
			const frames = [0, 1].map(() => both.appendChild(document.createElement("iframe")));
			frames[0].onload = () => heard.push(frames[1].isConnected);
			document.body.append(both);
			document.title = heard.join();
		</script>`, "true"},
	} {
		_, transport := framingOf(t, map[string]answer{
			"site.test/":        page(c.markup),
			"site.test/answer":  page(`<p>answered</p>`),
			"site.test/text":    typed("text/plain", "a <b> of text"),
			"site.test/nothing": typed("text/html", ""),
		})
		s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
		s.visit("https://site.test/")

		title := func() string { return s.session().pages[s.browser.Tab().Current()].Title }
		s.until(c.name+", the page wrote its title", func() bool { return title() != "" })
		if got := title(); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
