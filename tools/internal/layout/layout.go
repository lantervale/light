// Package layout counts how a page is laid out in a driven light, for the tools that ask whether a page
// looks as it should.
package layout

import (
	"context"
	"encoding/json"

	"github.com/lantervale/light/tools/internal/driver"
)

// Layout is what a reader would see of how a page is laid out, in numbers.
type Layout struct {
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
	Layout

	Next int `json:"next"`
}

// Of walks the page that s shows.
func Of(ctx context.Context, s *driver.Session) (Layout, error) {
	var all Layout
	for from := 0; ; {
		var p part
		if err := asked(ctx, s, &p, walk, from); err != nil {
			return Layout{}, err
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
