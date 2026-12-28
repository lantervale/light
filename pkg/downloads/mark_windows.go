package downloads

import (
	"os"
	"time"
)

// zone is the stream of a file that Windows reads before it opens it, and
// internet what it holds for one of the web, as Chrome writes it when it
// keeps no address.
const (
	zone     = ":Zone.Identifier"
	internet = "[ZoneTransfer]\r\nZoneId=3\r\nHostUrl=about:internet\r\n"
)

// markAsOfTheWeb has the system know that the file at path was downloaded.
// The address it came from is not kept.
func markAsOfTheWeb(path string, _ time.Time) error {
	return os.WriteFile(path+zone, []byte(internet), 0o644) //nolint:gosec // as the file it says something of
}
