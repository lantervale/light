//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

// shadowPage has a host with a shadow tree of init, and what the tests of
// slots and events ask of it.
const shadowPage = `<!DOCTYPE html><body><my-card id="host">text<b id="title" slot="title">T</b><i
	id="body">B</i></my-card>
	<script>
		const $ = (id) => document.getElementById(id);
		const nameOf = (node) => (node === window ? "window" : node === document ? "document" :
			node instanceof ShadowRoot ? "root" : node === null ? "none" : node.id || node.localName || node.data);
		const names = (nodes) => Array.from(nodes, nameOf).join(" ");
		const attach = (mode, slotAssignment = "named") => {
			const root = $("host").attachShadow({ mode, slotAssignment });
			root.innerHTML = '<p id="in"><slot id="first" name="title"></slot><slot id="rest">none</slot></p>';
			return root;
		};
	</script>`

func TestASlotIsGivenTheChildrenOfItsHost(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{"by name", `(() => { const root = attach("open");
			return [names(root.getElementById("first").assignedNodes()),
			names(root.getElementById("rest").assignedNodes()),
			names(root.getElementById("rest").assignedElements())].join("|") })()`, "title|text body|body"},
		{"a node knows its slot", `(() => { attach("open");
			const nodes = [$("title"), $("host").firstChild, $("host")];
			return nodes.map((node) => nameOf(node.assignedSlot)).join("|") })()`, "first|rest|none"},
		{"but not in a closed root", `(() => { attach("closed"); return nameOf($("title").assignedSlot) })()`, "none"},
		{"what no slot asks for has none", `(() => { attach("open"); $("title").slot = "other";
			return nameOf($("title").assignedSlot) })()`, "none"},
		{"an empty slot gives its own content, flattened", `(() => { const root = attach("open"); $("host").textContent = "";
			const rest = root.getElementById("rest");
			return names(rest.assignedNodes()) + "|" + names(rest.assignedNodes({ flatten: true })) })()`, "|none"},
		{"by hand", `(() => { const root = attach("open", "manual"); const rest = root.getElementById("rest");
			const before = names(rest.assignedNodes()); rest.assign($("body"), $("title"));
			return [before, names(rest.assignedNodes()), nameOf($("title").assignedSlot)].join("|") })()`, "|body title|rest"},
		{"a slot out of a shadow tree is given nothing", `(() => { const slot = document.createElement("slot");
			$("host").append(slot); return slot.assignedNodes().length })()`, "0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := run(t, shadowPage).eval(c.script); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestAnEventGoesThroughShadowTrees(t *testing.T) {
	hear := `const seen = [];
		const hear = (node) => node.addEventListener("ping", (e) =>
			seen.push(nameOf(e.currentTarget) + ":" + nameOf(e.target) + ":" + e.eventPhase));`
	for _, c := range []struct{ name, script, want string }{
		{"a composed one leaves, its target the host outside", `(() => { const root = attach("open"); ` + hear + `
			for (const node of [root.getElementById("in"), root, $("host"), document.body]) hear(node);
			root.getElementById("in").dispatchEvent(new Event("ping", { bubbles: true, composed: true }));
			return seen.join(" ") })()`, "in:in:2 root:in:3 host:host:2 body:host:3"},
		{"another stays", `(() => { const root = attach("open"); ` + hear + `
			for (const node of [root, $("host")]) hear(node);
			root.getElementById("in").dispatchEvent(new Event("ping", { bubbles: true }));
			return seen.join(" ") })()`, "root:in:3"},
		{"one that does not bubble is heard by the host", `(() => { const root = attach("open"); ` + hear + `
			for (const node of [root, $("host"), document.body]) hear(node);
			root.getElementById("in").dispatchEvent(new Event("ping", { composed: true }));
			return seen.join(" ") })()`, "host:host:2"},
		{"a slotted node's goes by its slot", `(() => { const root = attach("open"); let path = "";
			$("title").addEventListener("ping", (e) => { path = names(e.composedPath()) });
			$("title").dispatchEvent(new Event("ping", { bubbles: true }));
			return path })()`, "title first in root host body html document window"},
		{"a closed root keeps its nodes from the path", `(() => { const root = attach("closed"); const paths = [];
			const tell = (e) => paths.push(names(e.composedPath()));
			root.getElementById("in").addEventListener("ping", tell); $("host").addEventListener("ping", tell);
			root.getElementById("in").dispatchEvent(new Event("ping", { bubbles: true, composed: true }));
			return paths.join("|") })()`, "in root host body html document window|host body html document window"},
		{"a related target is seen from where the event is", `(() => { const root = attach("open"); const seen = [];
			document.body.addEventListener("ping", (e) => seen.push(nameOf(e.relatedTarget)));
			document.body.dispatchEvent(new MouseEvent("ping", { relatedTarget: root.getElementById("in") }));
			return seen.join(" ") })()`, "host"},
		{"and stops where both are the same", `(() => { const root = attach("open"); ` + hear + `
			for (const node of [root, $("host")]) hear(node);
			root.getElementById("in").dispatchEvent(new MouseEvent("ping",
				{ bubbles: true, composed: true, relatedTarget: root.getElementById("rest") }));
			return seen.join(" ") })()`, "root:in:3"},
		{"one between two nodes a host hides goes nowhere above", `(() => { const root = attach("open"); let heard = 0;
			$("host").addEventListener("ping", () => { heard++ });
			$("host").dispatchEvent(new MouseEvent("ping", { relatedTarget: root.getElementById("in") }));
			return heard })()`, "0"},
		{"a click a script makes leaves", `(() => { const root = attach("open"); let heard = "nothing";
			$("host").addEventListener("click", (e) => { heard = nameOf(e.target) + e.composed });
			root.getElementById("in").click(); return heard })()`, "hosttrue"},
		{"a target within a root is forgotten once it is over", `(() => { const root = attach("open");
			const event = new Event("ping", { composed: true }); root.getElementById("in").dispatchEvent(event);
			const inside = new Event("ping"); root.getElementById("in").dispatchEvent(inside);
			return nameOf(event.target) + " " + nameOf(inside.target) })()`, "host none"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := run(t, shadowPage).eval(c.script); got != c.want {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}

func TestTheRootOfANodeInAShadowTree(t *testing.T) {
	got := run(t, shadowPage).eval(`(() => { const root = attach("open"); const node = root.getElementById("in");
		return [nameOf(node.getRootNode()), nameOf(node.getRootNode({ composed: true })),
		nameOf($("title").getRootNode({ composed: true }))].join("|") })()`)
	if got != "root|document|document" {
		t.Errorf("the roots are %q", got)
	}
}
