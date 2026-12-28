package downloads_test

import (
	"os"
	"testing"
)

// markOf is what the system knows of where the file at path came from.
func markOf(t *testing.T, path string) string {
	t.Helper()
	value, err := os.ReadFile(path + ":Zone.Identifier")
	if err != nil {
		t.Fatalf("%s is not marked as of the web: %v", path, err)
	}
	return string(value)
}

const markOfTheWeb = `^\[ZoneTransfer\]\r\nZoneId=3\r\nHostUrl=about:internet\r\n$`
