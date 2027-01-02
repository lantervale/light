package model_test

import "syscall"

// alive reports whether a process runs. One that ended can still be opened while anyone holds it, as a virus scanner
// may, so it is asked whether it has ended and not only whether it is there.
func alive(pid int) bool {
	const justEnoughToWait = syscall.SYNCHRONIZE
	process, err := syscall.OpenProcess(justEnoughToWait, false, uint32(pid))
	if err != nil {
		return false
	}
	defer func() { _ = syscall.CloseHandle(process) }()

	event, err := syscall.WaitForSingleObject(process, 0)

	return err == nil && event == syscall.WAIT_TIMEOUT
}
