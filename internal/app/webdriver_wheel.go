package app

import (
	"context"

	"github.com/lantervale/ember/geom"

	"github.com/lantervale/light/pkg/webdriver"
)

// TurnWheel turns the wheel of a mouse at a point of the page's view, a frame's
// worth: the page then glides on by itself, as under a hand.
func (d *Driver) TurnWheel(ctx context.Context, by webdriver.Turn) error {
	return d.flowing(ctx, func(f *flow) {
		f.do(func() error {
			s, err := d.window()
			if err != nil {
				return err
			}
			point, err := d.pointIn(s, geom.V2(float32(by.X), float32(by.Y)))
			if err != nil {
				return err
			}

			in := s.win.Input()
			in.SetMouse(point)
			in.AddWheel(geom.V2(0, float32(by.Notches)))

			return nil
		}).frames(1)
	})
}
