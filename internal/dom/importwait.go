package dom

import (
	"strings"
	"time"
)

// importWait is how long the page's scripts wait at most for the sheets
// its @import rules name, as long as one of those sheets may take.
const importWait = 30 * time.Second

// importing is the page's scripts waiting for the sheets its @import
// rules name: a browser runs none before the sheets above it are whole.
type importing struct {
	waits bool
	until time.Time
}

// waitForImports has the page's scripts wait when a sheet names others
// that are not there yet, and reports whether it does.
func (r *Runtime) waitForImports() bool {
	if len(r.page.Scripts) == 0 || !r.importsNamed() || !r.importsLoading() {
		return false
	}

	r.importing = importing{
		waits: true,
		until: time.Now().Add(importWait),
	}

	return true
}

// importsCame starts the page's scripts once the sheets they wait for are
// there, or are waited for no longer, and reports whether it did.
func (r *Runtime) importsCame() bool {
	if r.importsLoading() && time.Now().Before(r.importing.until) {
		return false
	}

	r.importing = importing{}
	r.start()

	return true
}

// importsNamed reports whether a sheet of the page may name others. Laying
// the page out to know costs too much for the pages that name none.
func (r *Runtime) importsNamed() bool {
	for _, st := range r.sheets.by {
		if strings.Contains(strings.ToLower(st.text), "@import") {
			return true
		}
	}

	return false
}

// importsLoading lays the page out, which asks for the sheets it names
// and takes those that came, and reports whether some are on their way.
func (r *Runtime) importsLoading() bool {
	r.fresh()
	r.layout()

	return r.doc.SheetsLoading() > 0
}
