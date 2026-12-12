//go:build v8 && cgo && (darwin || linux) && (amd64 || arm64)

package script_test

import (
	"syscall"
	"time"
)

// cpu is the CPU time the process has used, user and system: on a
// loaded machine it tells a call's cost where the wall clock does not.
func cpu() time.Duration {
	var usage syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &usage)

	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}
