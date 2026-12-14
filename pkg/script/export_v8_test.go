//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script //nolint:testpackage // what the tests read of the engine that nothing else needs

// Retained is how many values of ctx the engine keeps for Go.
func Retained(ctx Context) int {
	c, ok := ctx.(*context)
	if !ok || c.ctx == nil {
		return 0
	}
	return c.ctx.RetainedValueCount()
}

// Profiling reports whether ctx's engine keeps a profiler, which logs the
// code it compiles.
func Profiling(ctx Context) bool {
	c, ok := ctx.(*context)
	return ok && c.profiler != nil
}
