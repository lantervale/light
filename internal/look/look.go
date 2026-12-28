// Package look is what light's Documents, its window and the pages it shows, look like
// before any sheet says otherwise.
package look

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// Default gives a Document its look. A page takes the kit's base too, though it is written
// for games: the ring of the element the keyboard is on comes from it, and a field that
// does not take the indent of the text round it. What a browser has otherwise,
// html.Controls sets back under ui.BrowserSheets.
func Default() ui.DocumentOption {
	return ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	)
}

// Scripted hides what a page has for a browser that runs no scripts, as one that runs
// them does.
func Scripted() ui.DocumentOption {
	return ui.Defaults(
		style.Sheet("scripted",
			style.Rule(selector.Tag("noscript"),
				style.Display(style.DisplayNone),
			),
		),
	)
}
