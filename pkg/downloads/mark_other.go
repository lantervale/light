//go:build !darwin && !windows

package downloads

import "time"

// markAsOfTheWeb does nothing, as in Chrome: such a system does not ask
// where a file came from.
func markAsOfTheWeb(string, time.Time) error { return nil }
