package dom

import (
	"strings"

	"github.com/lantervale/light/internal/webdom"
)

// chromeStates are the pseudo-classes that Chrome knows and no element of light is in, as light shows
// nothing full screen and plays nothing. A video and an audio are paused for that reason, and muted where
// their markup says so.
func chromeStates() map[string]func(*webdom.Node, matcher) bool {
	names := strings.Fields(`fullscreen picture-in-picture playing seeking buffering stalled volume-locked
		active-view-transition target-current target-before target-after interest-source interest-target xr-overlay
		-webkit-drag -webkit-full-screen -webkit-full-screen-ancestor -webkit-full-page-media`)

	states := map[string]func(*webdom.Node, matcher) bool{
		"paused": isMedia,
		"muted":  isMuted,
	}
	for _, name := range names {
		states[name] = nowhere
	}

	return states
}

func nowhere(*webdom.Node, matcher) bool { return false }

func isMedia(n *webdom.Node, _ matcher) bool {
	tag := webdom.TagName(n)

	return ofHTML(n) && (tag == "video" || tag == "audio")
}

func isMuted(n *webdom.Node, m matcher) bool { return isMedia(n, m) && has(n, "muted") }

// transitionTypes reads the names in :active-view-transition-type(), one at least. light has no view
// transition, so no element matches.
func (r *reader) transitionTypes() (func(*webdom.Node, matcher) bool, error) {
	for {
		r.space()
		if r.ident() == "" {
			return nil, errSelector
		}
		r.space()
		if r.peek() != ',' {
			return nowhere, nil
		}
		r.at++
	}
}
