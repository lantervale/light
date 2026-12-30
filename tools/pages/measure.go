package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/lantervale/light/tools/internal/driver"
)

// The size of the window, in points.
const (
	windowWidth  = 1280
	windowHeight = 800
)

// layout is what a reader would see of how a page is laid out, in numbers.
type layout struct {
	// Elements are those of its body, and Shown those with a box.
	Elements int `json:"elements"`
	Shown    int `json:"shown"`
	// Positioned are those taken out of the flow: absolute or fixed.
	Positioned int `json:"positioned"`
	// Icon is the width of its widest svg.
	Icon int `json:"icon"`
	// Height is that of the page.
	Height int `json:"height"`
}

// walk counts from the element at an index on, for a quarter of a second: light stops a script that
// runs for two, and a long page takes more. Next is where the walk goes on, 0 at its end.
const walk = `
	const [from] = arguments;
	const all = document.body ? document.body.querySelectorAll("*") : [];
	const part = { elements: all.length, shown: 0, positioned: 0, icon: 0, next: 0 };
	const began = performance.now();
	for (let i = from; i < all.length; i++) {
		if (i % 50 === 0 && performance.now() - began > 250) {
			part.next = i;
			break;
		}
		const { width, height } = all[i].getBoundingClientRect();
		const { position } = getComputedStyle(all[i]);
		if (width > 0 && height > 0) part.shown++;
		if (position === "absolute" || position === "fixed") part.positioned++;
		if (all[i].localName === "svg") part.icon = Math.max(part.icon, Math.round(width));
	}

	return part;`

const tall = `return Math.round(document.documentElement.scrollHeight);`

type part struct {
	layout

	Next int `json:"next"`
}

// measured walks the page that s shows.
func measured(ctx context.Context, s *driver.Session) (layout, error) {
	var all layout
	for from := 0; ; {
		var p part
		if err := asked(ctx, s, &p, walk, from); err != nil {
			return layout{}, err
		}
		all.Elements = p.Elements
		all.Shown += p.Shown
		all.Positioned += p.Positioned
		all.Icon = max(all.Icon, p.Icon)
		if p.Next <= from {
			break
		}
		from = p.Next
	}

	return all, asked(ctx, s, &all.Height, tall)
}

func asked(ctx context.Context, s *driver.Session, into any, script string, args ...any) error {
	raw, err := s.Execute(ctx, script, args...)
	if err != nil {
		return err
	}

	return json.Unmarshal(raw, into)
}

const (
	// settling is how long a page has between two looks at it, and looks how many there are at most.
	settling = 2 * time.Second
	looks    = 8
	// apage is the longest one page may take: one that hangs takes no time from those after it.
	apage = 90 * time.Second
)

// shownBy has s open address, and is its layout once two looks in a row give the same.
func shownBy(ctx context.Context, s *driver.Session, address string, rest time.Duration) (layout, error) {
	ctx, cancel := context.WithTimeout(ctx, apage)
	defer cancel()

	if err := s.Navigate(ctx, address); err != nil {
		return layout{}, err
	}
	if err := s.WaitComplete(ctx); err != nil {
		return layout{}, err
	}

	var last layout
	var err error
	for range looks {
		if err = pause(ctx, rest); err != nil {
			return layout{}, err
		}

		var now layout
		now, err = measured(ctx, s)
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
