package dom

import "github.com/lantervale/light/internal/webdom"

// notePlayer notes an audio or a video that entered the page, with its markup or by a script.
func (r *Runtime) notePlayer(n *webdom.Node) {
	if webdom.IsHTML(n, webdom.Video) || webdom.IsHTML(n, webdom.Audio) {
		r.players = append(r.players, n)
	}
}

// meetPlayers has the scripts take up those noted: each chooses its source then, which light cannot play,
// and tells so. One that a script had to do with before did already.
func (r *Runtime) meetPlayers() {
	met := r.players
	r.players = nil
	for _, n := range met {
		r.enter("mediaMet", r.ref(n))
	}
}
