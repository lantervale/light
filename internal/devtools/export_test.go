package devtools

import "time"

// LaneOf is the lane of the cache of id after a recording that read each of looks, 20 s apart. For
// a look of nil the tools were closed.
func LaneOf(id, colour string, looks ...[]Cache) string {
	var r cacheRecording
	r.start()
	for i, look := range looks {
		if look == nil {
			r.paused = true
			continue
		}
		r.take(look, time.Duration(i)*20*time.Second)
	}

	return r.lane(id, colour)
}
