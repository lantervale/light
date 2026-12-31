package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lantervale/light/tools/internal/driver"
	"github.com/lantervale/light/tools/internal/layout"
)

// row is a page in both lights.
type row struct {
	address       string
	before, after layout.Layout
	// unreached is why the light compared with did not show it, so that nothing can be said of the
	// other one, and broken why that other one alone did not. Both are nil for a page in both.
	unreached, broken error
}

// compared opens address in one light and then the other. A live page may change between the two, so
// one that differs is opened in both once more.
func compared(ctx context.Context, before, after *driver.Session, address string) row {
	r := opening(ctx, before, after, address, settling)
	if len(r.differences()) == 0 {
		return r
	}

	return opening(ctx, before, after, address, settling)
}

func opening(ctx context.Context, before, after *driver.Session, address string, rest time.Duration) row {
	r := row{address: address}
	if r.before, r.unreached = shownBy(ctx, before, address, rest); r.unreached != nil {
		return r
	}
	r.after, r.broken = shownBy(ctx, after, address, rest)

	return r
}

// seen is a number of a layout that is compared: two are the same within slack, or a fiftieth.
type seen struct {
	name  string
	of    func(layout.Layout) int
	slack int
}

func compares() []seen {
	return []seen{
		{name: "height", of: func(l layout.Layout) int { return l.Height }, slack: 100},
		{name: "shown", of: func(l layout.Layout) int { return l.Shown }, slack: 10},
		{name: "positioned", of: func(l layout.Layout) int { return l.Positioned }, slack: 3},
		{name: "widest icon", of: func(l layout.Layout) int { return l.Icon }, slack: 2},
	}
}

// differences are the numbers of r that differ by more than a live page's do from one minute to the next.
func (r row) differences() []string {
	switch {
	case r.unreached != nil:
		return nil
	case r.broken != nil:
		return []string{"not shown: " + inOneLine(r.broken)}
	}

	var names []string
	for _, number := range compares() {
		before, after := number.of(r.before), number.of(r.after)
		apart := max(before, after) - min(before, after)
		if apart > max(number.slack, max(before, after)/50) {
			names = append(names, number.name)
		}
	}

	return names
}

func (r row) verdict() string {
	if r.unreached != nil {
		return "not reached: " + inOneLine(r.unreached)
	}
	if names := r.differences(); len(names) > 0 {
		return "**differs: " + strings.Join(names, ", ") + "**"
	}

	return "the same"
}

func inOneLine(err error) string { return strings.Join(strings.Fields(err.Error()), " ") }

// table is the rows for a pull request, each number as it was and as it is.
func table(rows []row) string {
	var b strings.Builder
	b.WriteString("| Page | Elements | Height | Shown | Positioned | Widest icon | |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---|\n")
	for _, r := range rows {
		cell := func(before, after int) string {
			switch {
			case r.unreached != nil:
				return "–"
			case r.broken != nil:
				return fmt.Sprintf("%d → –", before)
			case before == after:
				return fmt.Sprint(after)
			}

			return fmt.Sprintf("%d → %d", before, after)
		}
		cells := []string{
			r.address,
			cell(r.before.Elements, r.after.Elements),
			cell(r.before.Height, r.after.Height),
			cell(r.before.Shown, r.after.Shown),
			cell(r.before.Positioned, r.after.Positioned),
			cell(r.before.Icon, r.after.Icon),
			r.verdict(),
		}
		b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
	}

	return b.String()
}

// failure is what is wrong with the rows: a page that differs, or none that was reached.
func failure(rows []row) error {
	differing, reached := 0, 0
	for _, r := range rows {
		if r.unreached != nil {
			continue
		}
		reached++
		if len(r.differences()) > 0 {
			differing++
		}
	}

	switch {
	case reached == 0:
		return errors.New("no page was reached")
	case differing > 0:
		return fmt.Errorf("%d of %d pages differ", differing, reached)
	}

	return nil
}
