//go:build v8 && cgo && windows && amd64

package script_test

import (
	"syscall"
	"time"
)

// cpu is the CPU time the process has used, user and kernel: on a loaded
// machine it tells a call's cost where the wall clock does not.
func cpu() time.Duration {
	var creation, exit, kernel, user syscall.Filetime
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		return 0
	}
	if err := syscall.GetProcessTimes(process, &creation, &exit, &kernel, &user); err != nil {
		return 0
	}

	return time.Duration(kernel.Nanoseconds() + user.Nanoseconds())
}
