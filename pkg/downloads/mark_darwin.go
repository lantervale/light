package downloads

import (
	"fmt"
	"time"

	"golang.org/x/sys/unix"
)

// quarantine is the attribute macOS reads before it opens a file.
const quarantine = "com.apple.quarantine"

// markAsOfTheWeb has the system know that the file at path was downloaded,
// when and by what, as Chrome's does. The address it came from is not kept.
func markAsOfTheWeb(path string, at time.Time) error {
	const downloaded = 0x81
	value := fmt.Sprintf("%04x;%08x;light;", downloaded, at.Unix())

	return unix.Setxattr(path, quarantine, []byte(value), 0)
}
