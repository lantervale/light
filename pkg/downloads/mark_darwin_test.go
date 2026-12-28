package downloads_test

import (
	"testing"

	"golang.org/x/sys/unix"
)

// markOf is what the system knows of where the file at path came from.
func markOf(t *testing.T, path string) string {
	t.Helper()
	value := make([]byte, 256)
	n, err := unix.Getxattr(path, "com.apple.quarantine", value)
	if err != nil {
		t.Fatalf("%s is not marked as of the web: %v", path, err)
	}
	return string(value[:n])
}

const markOfTheWeb = `^0081;[0-9a-f]{8};light;$`
