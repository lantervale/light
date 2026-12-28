//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnElementMetAfterTheFirstQuestionsStillContainsTheNode(t *testing.T) {
	const page = `<main><section><p><b id="deep">text</b></p></section></main><aside id="aside"></aside>`
	for name, meets := range map[string]string{
		"by a selector":   `document.querySelector("section")`,
		"by its child":    `deep.parentNode.parentNode`,
		"by closest":      `deep.closest("section")`,
		"by its children": `document.querySelector("main").firstChild`,
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, page)

			got := s.eval(`(() => {
				const deep = document.getElementById("deep"), aside = document.getElementById("aside");
				const before = [document.body, aside, document.body].map((node) => node.contains(deep));
				const met = ` + meets + `;
				return [before, met.contains(deep), met.contains(deep.firstChild), aside.contains(deep)].join();
			})()`)

			assert.Equal(t, "true,false,true,true,true,false", got)
		})
	}
}
