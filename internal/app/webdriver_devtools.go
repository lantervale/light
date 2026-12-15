package app

import (
	"context"

	"github.com/lantervale/light/pkg/webdriver"
)

// SetDevtools opens or closes the developer tools of the session's
// window, as the F12 key does, and gives the panel the height asked, as
// a drag of its split does: what a harness measures the tools with,
// since WebDriver's pointer reaches the page alone.
func (d *Driver) SetDevtools(ctx context.Context, to webdriver.Devtools) (webdriver.Devtools, error) {
	var state webdriver.Devtools
	err := d.once(ctx, func() error {
		s, err := d.window()
		if err != nil {
			return err
		}
		tools := &s.session().tools
		if tools.Open != to.Open {
			s.toggleTools()
		}
		s.tools.SetHeight(to.Height)
		state = s.devtoolsState()
		return nil
	})
	return state, err
}

// Devtools is the state of the session's window's developer tools.
func (d *Driver) Devtools(ctx context.Context) (webdriver.Devtools, error) {
	var state webdriver.Devtools
	err := d.once(ctx, func() error {
		s, err := d.window()
		if err != nil {
			return err
		}
		state = s.devtoolsState()
		return nil
	})
	return state, err
}

// devtoolsState is whether the screen's developer tools show, and the
// height they were given.
func (s *Screen) devtoolsState() webdriver.Devtools {
	return webdriver.Devtools{Open: s.session().tools.Open, Height: s.tools.Height()}
}
