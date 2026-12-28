package dom

import "time"

// StopWaitingForImports has the page's scripts wait no longer for the
// sheets its @import rules name, as once the time for it is over.
func (r *Runtime) StopWaitingForImports() { r.importing.until = time.Time{} }

// CountAsked gives the page's scripts a function of that name, which says
// how often they asked light for anything since it was last called.
func (r *Runtime) CountAsked(name string) error {
	count := 0
	for asked, do := range r.ops {
		r.ops[asked] = func(a arguments) (any, error) {
			count++
			return do(a)
		}
	}

	return r.ctx.Bind(name, func([]any) (any, error) {
		since := count
		count = 0
		return since, nil
	})
}
