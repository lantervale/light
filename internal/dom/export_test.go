package dom

import "time"

// StopWaitingForImports has the page's scripts wait no longer for the
// sheets its @import rules name, as once the time for it is over.
func (r *Runtime) StopWaitingForImports() { r.importing.until = time.Time{} }
