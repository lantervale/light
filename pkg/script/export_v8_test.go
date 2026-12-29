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

// HeapUsed is how many bytes the scripts of ctx's engine hold, once it has collected what it can.
func HeapUsed(ctx Context) uint64 {
	c, ok := ctx.(*context)
	if !ok || c.ctx == nil {
		return 0
	}
	c.iso.LowMemoryNotification()

	return c.iso.GetHeapStatistics().UsedHeapSize
}
