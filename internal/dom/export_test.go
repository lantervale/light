package dom

import "time"

// StopWaitingForImports has the page's scripts wait no longer for the
// sheets its @import rules name, as once the time for it is over.
func (r *Runtime) StopWaitingForImports() { r.importing.until = time.Time{} }

// Asked counts, from now on, how often the page's scripts ask light for the operation name.
func (r *Runtime) Asked(name string) *int {
	times := new(int)
	do := r.ops[name]
	r.ops[name] = func(a arguments) (any, error) {
		*times++
		return do(a)
	}

	return times
}
