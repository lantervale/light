//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// siblingsPage has styles that count the elements around one, and asks what
// they gave with each kind of element there.
const siblingsPage = `<!DOCTYPE html><html><head><title>Siblings</title><style>
i { font-style: normal; }
.c > i:first-child { color: rgb(1, 0, 0); }
.c > i:nth-child(2) { background-color: rgb(2, 0, 0); }
.c > i + b { color: rgb(3, 0, 0); }
.c > b:last-child { background-color: rgb(4, 0, 0); }
.c > b:nth-last-child(2) { outline-color: rgb(5, 0, 0); }
.c > i:only-of-type { outline-color: rgb(6, 0, 0); }
.c:empty { color: rgb(7, 0, 0); }
head + body { outline-color: rgb(8, 0, 0); }
</style></head><body><div id="all"></div><script>
const parts = {
  nothing: "", comment: "<!-- a -->", script: "<script type=x>x<\/script>", style: "<style></style>",
  link: "<link rel=x>", meta: "<meta name=x>", title: "<title>x</title>", base: "<base target=_self>",
  template: "<template><p>x</p></template>", noscript: "<noscript>x</noscript>", object: "<object></object>",
  embed: "<embed>", video: "<video></video>", audio: "<audio></audio>", canvas: "<canvas></canvas>",
  iframe: "<iframe></iframe>", svg: "<svg></svg>", math: "<math></math>", br: "<br>", wbr: "<wbr>",
  slot: "<slot></slot>", param: "<param>", datalist: "<datalist></datalist>", dialog: "<dialog></dialog>",
  custom: "<x-y></x-y>", hidden: "<u hidden></u>",
};
const all = document.getElementById("all");
const matched = (n, list) => list.filter((s) => n.matches(s)).join("|");
const told = () => {
  const out = [];
  for (const [name, html] of Object.entries(parts)) {
    all.innerHTML = '<div class=c>' + html + '<i>i</i>' + html + '<b>b</b>' + html + "</div>" +
      "<div class=c>" + html + "</div>";
    const [full, only] = all.children;
    const i = full.querySelector("i"), b = full.querySelector("b");
    const si = getComputedStyle(i), sb = getComputedStyle(b);
    out.push(name + ": i " + [si.color, si.backgroundColor, si.outlineColor].join(" ") +
      " b " + [sb.color, sb.backgroundColor, sb.outlineColor].join(" ") + " empty " + getComputedStyle(only).color +
      " / " + matched(i, [":first-child", ":nth-child(2)", ":only-of-type"]) + " " +
      matched(b, ["i + b", ":last-child", ":nth-last-child(2)"]) + " " + matched(only, [":empty"]));
  }
  out.push("body " + getComputedStyle(document.body).outlineColor + " " + document.body.matches("head + body"));
  return out.join("\n");
};
</script></body></html>`

// What Chrome 158 says of an i and a b with nothing around them that counts,
// and with an element before, between and after them.
const (
	aloneInChrome = "i rgb(1, 0, 0) rgba(0, 0, 0, 0) rgb(6, 0, 0) b rgb(3, 0, 0) rgb(4, 0, 0) rgb(3, 0, 0) " +
		"empty rgb(7, 0, 0) / :first-child|:only-of-type i + b|:last-child :empty"
	countedInChrome = "i rgb(0, 0, 0) rgb(2, 0, 0) rgb(6, 0, 0) b rgb(0, 0, 0) rgba(0, 0, 0, 0) rgb(5, 0, 0) " +
		"empty rgb(0, 0, 0) / :nth-child(2)|:only-of-type :nth-last-child(2) "
)

// TestAStyleCountsEveryElement holds light to Chrome, but for the elements
// ui has none for, which light's styles do not count yet (light#467).
func TestAStyleCountsEveryElement(t *testing.T) {
	notCounted := []string{
		"script", "style", "link", "meta", "title", "base", "template", "noscript", "object", "embed", "video", "audio",
	}
	s := run(t, siblingsPage)

	for line := range strings.SplitSeq(s.eval("told()"), "\n") {
		if said, ok := strings.CutPrefix(line, "body "); ok {
			assert.NotEqual(t, "rgb(8, 0, 0) true", said, "head + body matches in Chrome (light#467)")
			continue
		}

		kind, said, _ := strings.Cut(line, ": ")
		want := countedInChrome
		if kind == "nothing" || kind == "comment" {
			want = aloneInChrome
		}
		if slices.Contains(notCounted, kind) {
			assert.NotEqual(t, want, said, "%s is counted now: take it off the list", kind)
			continue
		}
		assert.Equal(t, want, said, kind)
	}
}
