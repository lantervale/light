package web

import "sync"

// FontState is how far a font file that the page's sheets name is.
type FontState int

const (
	// FontIdle is that of one no text has asked for.
	FontIdle FontState = iota
	FontComing
	FontHere
	FontLost
)

// askedFonts are the fonts asked for, by their address. They end off the frame.
type askedFonts struct {
	sync.Mutex

	by map[string]FontState
}

func (a *askedFonts) set(address string, state FontState) {
	a.Lock()
	defer a.Unlock()
	if a.by == nil {
		a.by = map[string]FontState{}
	}
	a.by[address] = state
}

func (a *askedFonts) state(address string) FontState {
	a.Lock()
	defer a.Unlock()

	return a.by[address]
}

// watched is the font at address as its fetcher gives it, its state kept as it comes.
func (a *askedFonts) watched(
	address string, held []byte, wait func() ([]byte, error),
) ([]byte, func() ([]byte, error)) {
	if held != nil {
		a.set(address, FontHere)
		return held, wait
	}

	a.set(address, FontComing)
	return nil, func() ([]byte, error) {
		data, err := wait()
		if err != nil {
			a.set(address, FontLost)
		} else {
			a.set(address, FontHere)
		}

		return data, err
	}
}

// FontState is how far the font at address is, which one of the page's own sheets names.
func (t *Tree) FontState(address string) FontState { return t.b.askedFonts.state(address) }
