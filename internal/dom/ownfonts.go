package dom

import (
	"strings"

	"github.com/lantervale/ember/css"

	"github.com/lantervale/light/internal/web"
)

// The statuses of a FontFace.
const (
	fontUnloaded = "unloaded"
	fontLoading  = "loading"
	fontLoaded   = "loaded"
	fontFailed   = errorEvent
)

// ownFontOps are the operations by which document.fonts knows the faces of the page's own @font-face rules.
func (r *Runtime) ownFontOps() {
	r.ops["fontRulesAt"] = func(arguments) (any, error) {
		r.fresh()

		return r.sheets.changes, nil
	}
	r.ops["fontRules"] = r.fontRules
	r.ops["ownFontState"] = func(a arguments) (any, error) {
		state := r.ownFontState(a)
		r.fonts.waited = r.fonts.waited || state != fontUnloaded

		return state, nil
	}
	r.ops["ownFontLoad"] = func(a arguments) (any, error) {
		r.fresh()
		r.doc.LoadFonts([]string{a.text(0)}, int(a.number(1)), a.flag(2), a.text(3))
		r.fonts.waited = true

		return nothing()
	}
}

// fontRules are the rules of the page's sheets in use that hold an @font-face, in their order: of each sheet its
// number, the address its own are read from, its media and those rules.
func (r *Runtime) fontRules(arguments) (any, error) {
	r.fresh()

	out := []any{}
	for _, has := range r.doc.StyleSheets() {
		st := r.sheetOf(has)
		if st == nil || has.Disabled() {
			continue
		}

		var rules []any
		for _, rule := range has.Rules() {
			if strings.Contains(strings.ToLower(rule), "@font-face") {
				rules = append(rules, rule)
			}
		}
		if len(rules) > 0 {
			out = append(out, []any{st.id, has.From(), css.MediaText(has), rules})
		}
	}

	return out, nil
}

// ownFontState is the status of a face of the page's own: of its family, its weight and whether it is italic, a
// letter it has, and the addresses of its files, one a line. ember says that a font is ready once it was asked
// for and is over, whether it came or not.
func (r *Runtime) ownFontState(a arguments) string {
	lost, moving, files := 0, false, strings.Fields(a.text(4))
	for _, address := range files {
		switch r.tree.FontState(address) {
		case web.FontLost:
			lost++
		case web.FontComing, web.FontHere:
			moving = true
		case web.FontIdle:
		}
	}

	r.fresh()
	over := r.doc.FontsReady([]string{a.text(0)}, int(a.number(1)), a.flag(2), a.text(3))
	switch {
	case over && len(files) > 0 && lost == len(files):
		return fontFailed
	case over:
		return fontLoaded
	case moving || lost > 0:
		return fontLoading
	}

	return fontUnloaded
}
