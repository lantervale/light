package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/lantervale/light/tools/internal/driver"
	"github.com/lantervale/light/tools/internal/layout"
)

// The size of the window, in points.
const (
	windowWidth  = 1280
	windowHeight = 800
)

const (
	// settling is how long a page has between two looks at it, and looks how many there are at most.
	settling = 2 * time.Second
	looks    = 8
	// apage is the longest one page may take: one that hangs takes no time from those after it.
	apage = 90 * time.Second
)

// shownBy has s open address, and is its layout once two looks in a row give the same.
func shownBy(ctx context.Context, s *driver.Session, address string, rest time.Duration) (layout.Layout, error) {
	ctx, cancel := context.WithTimeout(ctx, apage)
	defer cancel()

	if err := s.Navigate(ctx, address); err != nil {
		return layout.Layout{}, err
	}
	if err := s.WaitComplete(ctx); err != nil {
		return layout.Layout{}, err
	}

	var last layout.Layout
	var err error
	for range looks {
		if err = pause(ctx, rest); err != nil {
			return layout.Layout{}, err
		}

		var now layout.Layout
		now, err = layout.Of(ctx, s)
		if err == nil && now == last {
			break
		}
		last = now
	}
	if err == nil && last.Elements == 0 {
		err = fmt.Errorf("%s has no elements", address)
	}

	return last, err
}

func pause(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// opened is a session on the light at bin, in a new folder of its own that goes with it.
func opened(ctx context.Context, bin string) (*driver.Session, func(), error) {
	dir, err := os.MkdirTemp("", "light-pages-")
	if err != nil {
		return nil, nil, err
	}
	s, stop, err := driver.Launch(ctx, bin, dir)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, nil, fmt.Errorf("%s: %w", bin, err)
	}
	ended := func() {
		stop()
		_ = os.RemoveAll(dir)
	}
	if err = s.SetWindowRect(ctx, windowWidth, windowHeight); err != nil {
		ended()
		return nil, nil, err
	}

	return s, ended, nil
}
