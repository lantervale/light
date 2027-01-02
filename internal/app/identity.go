package app

import (
	"context"
	"net/url"
	"runtime"
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/identity"
	"github.com/lantervale/light/pkg/localnet"
)

// agent is the User-Agent light says it is: the settings', else its
// own.
func (p *Profile) agent() string {
	if p.config.UserAgent != "" {
		return p.config.UserAgent
	}
	return identity.Default(p.opts.Version)
}

// languages are the languages a site is asked for and a page's scripts
// are told, as browsers list them: the settings', else the system's.
func (p *Profile) languages() []string {
	if set := identity.Tags(p.config.Languages); len(set) > 0 {
		return identity.Languages(set)
	}
	return identity.Languages(p.preferred())
}

// preferred are the languages the system's user prefers, most wanted
// first: those the system says now, else those light was started with.
func (p *Profile) preferred() []string {
	if p.opts.Preferences != nil {
		if tags := p.opts.Preferences.Languages(); len(tags) > 0 {
			return tags
		}
	}
	return p.opts.Languages
}

// dark reports whether light's own pages are drawn dark: as the
// settings say, else as the system is, light while it says nothing.
func (p *Profile) dark() bool {
	return p.config.Dark(p.opts.Preferences != nil && p.opts.Preferences.Appearance() == platform.AppearanceDark)
}

// followSystem has light hold to the system's appearance and languages
// once they changed.
func (p *Profile) followSystem() {
	if dark, tags := p.dark(), p.preferred(); dark == p.shaded && slices.Equal(tags, p.spoken) {
		return
	}
	p.settle()
	p.reshow()
}

// navigator is what a page's scripts read of light and of its machine,
// the same as its requests say.
func (s *Screen) navigator() dom.Navigator {
	return dom.Navigator{
		Agent: s.agent(), Platform: identity.Platform(runtime.GOOS, runtime.GOARCH), Languages: s.languages(),
		Cores: runtime.NumCPU(), Driven: s.opts.Driven,
	}
}

// around is the window around a page, for its scripts: its size and its
// place, in points.
func (s *Screen) around() dom.Window {
	size, at := s.win.Size(), s.win.CurrentPosition()
	return dom.Window{Width: size.X, Height: size.Y, X: at.X, Y: at.Y}
}

// monitor is the size of the screen the window is on, in points: the
// window's own where no screen is known, as ember answers device-width.
func (s *Screen) monitor() geom.Vec2 {
	if size := s.win.ScreenSize(); size != (geom.Vec2{}) {
		return size
	}
	return s.win.Size()
}

// ratio is how many pixels a pixel of a page is drawn with, at its zoom.
func (s *Screen) ratio(zoom float32) float32 {
	return s.win.ContentScale() * zoom
}

// by is how a navigation the page's scripts ask for now is begun: as
// the page's, an act of the player's while they hear a click of his,
// their own doing otherwise.
func (r *running) by(s *Screen) func(do func()) {
	if r.acting {
		return s.byPage
	}
	return s.byScript
}

// asking is ctx for what a script of the running page asked for,
// described as what it is: a script element's source, a link's sheet,
// or a fetch.
func asking(ctx context.Context, live *running, q dom.Request) context.Context {
	dest := identity.Empty
	switch {
	case q.Script:
		dest = identity.Script
	case q.Sheet:
		dest = identity.Style
	case q.Font:
		dest = identity.Font
	}
	return fetch.Asking(fetch.By(localnet.From(ctx, live.page.Space), live.address()),
		identity.Request{Destination: dest})
}

// saving is ctx for a download: one the shown page of the web led to
// says so, one the player asked for on a page of light's does not.
func (s *Screen) saving(ctx context.Context, from string) context.Context {
	q := identity.Request{Destination: identity.Empty, Mode: identity.NoCORS}
	if at, err := url.Parse(from); err == nil && onTheWeb(from) {
		q.Initiator = at
	}
	return fetch.Asking(ctx, q)
}
