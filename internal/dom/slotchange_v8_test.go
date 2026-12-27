//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestASlotTellsThatWhatItIsGivenChanged(t *testing.T) {
	for _, c := range []struct{ name, change, want string }{
		{"a child added", `$("host").append("more")`, "rest"},
		{"a child for a named slot", `$("host").insertAdjacentHTML("beforeend", '<u slot="title">U</u>')`, "first"},
		{"a child removed", `$("title").remove()`, "first"},
		{"every child replaced", `$("host").innerHTML = "<u>U</u>"`, "first rest"},
		{"a text in place of all", `$("host").textContent = "U"`, "first rest"},
		{"a child that asks for another slot", `$("body").slot = "title"`, "first rest"},
		{"a child that no longer asks", `$("title").removeAttribute("slot")`, "first rest"},
		{"a slot renamed", `root.getElementById("first").name = "other"`, "first"},
		{"a slot put before the one of its name", `{ const slot = document.createElement("slot"); slot.id = "new";
			root.prepend(slot) }`, "new rest"},
		{"the content of a slot given nothing", `{ $("host").textContent = "" }; await null; await null; told.length = 0;
			root.getElementById("rest").append("more")`, "rest"},
		{"the content of a slot given something", `root.getElementById("rest").append("more")`, ""},
		{"many changes at once", `$("host").append("a"); $("host").append("b"); $("title").remove()`, "rest first"},
		{"a change that gives the same", `$("title").title = "T"; $("host").append(document.createComment("c"))`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, shadowPage+`<script>
				const root = attach("open");
				const told = [];
				let heard = "nothing";
				root.addEventListener("slotchange", (e) => told.push(nameOf(e.target)));
				$("host").addEventListener("slotchange", () => told.push("outside"));
				(async () => {
					await null; await null;
					told.length = 0;
					`+c.change+`;
					const early = told.length;
					await null; await null;
					heard = early + ":" + told.join(" ");
				})();
			</script>`)
			if got := s.eval(`heard`); got != "0:"+c.want {
				t.Errorf("heard %q, want %q", got, "0:"+c.want)
			}
		})
	}
}

func TestASlotGivenNodesByHandTellsIt(t *testing.T) {
	s := run(t, shadowPage+`<script>
		const root = attach("open", "manual");
		const told = [];
		root.addEventListener("slotchange", (e) => told.push(nameOf(e.target)));
		root.getElementById("rest").assign($("body"));
	</script>`)
	if got := s.eval(`told.join(" ")`); got != "rest" {
		t.Errorf("heard %q, want rest", got)
	}
}

func TestAnEventWithNowhereToGoHasNoTarget(t *testing.T) {
	got := run(t, shadowPage).eval(`(() => { const root = attach("open");
		const event = new MouseEvent("ping", { relatedTarget: root.getElementById("in") });
		$("host").dispatchEvent(event);
		return nameOf(event.target) })()`)
	if got != "none" {
		t.Errorf("its target is %q, want none", got)
	}
}
