package app

import "github.com/lantervale/ember/caches"

// logCache is the network logs of a window's tabs, among the caches that light lists. Each log has
// limits of its own, of rows and of bodies. It is asked on the frame.
type logCache struct {
	s *Screen
}

// logKept is what logCache goes by among the caches.
const logKept = "network log"

func (c *logCache) Stats() caches.Stats {
	stats := caches.Stats{Name: logKept}
	for _, session := range c.s.sessions {
		rows, bytes := session.log.Weight()
		stats.Entries += rows
		stats.Bytes += bytes
	}

	return stats
}

// Empty lets go of nothing yet: what a log holds is shown in the Network tab, whose own button
// clears it.
func (c *logCache) Empty() {}
