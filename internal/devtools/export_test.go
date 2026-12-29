package devtools

import "time"

// LaneOf is the lane of the cache of id after a recording that read each of looks, 20 s apart.
func LaneOf(id, colour string, looks ...[]Cache) string {
	var r cacheRecording
	r.start()
	for i, look := range looks {
		r.take(look, time.Duration(i)*20*time.Second)
	}

	return r.lane(id, colour)
}
