//go:build darwin || windows

package downloads_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestASavedFileSaysItComesFromTheWeb(t *testing.T) {
	for name, save := range map[string]func(*testing.T) string{
		"downloaded": func(t *testing.T) string {
			t.Helper()
			m, dir := manager(t)
			ended(t, m, m.Start(t.Context(), site(t).URL+"/paper.pdf", ""))
			return filepath.Join(dir, "paper.pdf")
		},
		"from bytes held": func(t *testing.T) string {
			t.Helper()
			m, dir := manager(t)
			ended(t, m, m.Write("https://site.test/", "page.html", "text/html", []byte("<p>page")))
			return filepath.Join(dir, "page.html")
		},
		"where the person chose": func(t *testing.T) string {
			t.Helper()
			m, dir := manager(t)
			path := filepath.Join(dir, "chosen.html")
			ended(t, m, m.WriteTo("https://site.test/", path, "text/html", []byte("<p>page")))
			return path
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Regexp(t, markOfTheWeb, markOf(t, save(t)))
		})
	}
}
