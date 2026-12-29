package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lantervale/light/tools/internal/driver"
)

// The Inspector's elements the bench reaches, and which row of its tree
// it selects: one a few levels in, whose panes have styles to show.
const (
	inspectorTab  = "#dt-tab-inspector"
	inspectorRows = ".dt-insp-row"
	inspectorBox  = "#dt-insp-box-at"
	inspectedRow  = 4
	inspectorRest = 500 * time.Millisecond
)

// openInspector opens the developer tools on the Inspector with an
// element of the page selected, and gives the driver the page back.
func openInspector(ctx context.Context, s *driver.Session) error {
	if err := s.SetDevtools(ctx, true, splitFrom); err != nil {
		return err
	}
	if err := s.SetContext(ctx, driver.ContextChrome); err != nil {
		return err
	}

	selected := selectInspected(ctx, s)
	back := s.SetContext(ctx, driver.ContextContent)

	return errors.Join(selected, back)
}

// selectInspected shows the Inspector and clicks a row of its tree. It
// fails when nothing is selected after, as the scroll would then measure
// something else.
func selectInspected(ctx context.Context, s *driver.Session) error {
	tabs, err := s.Elements(ctx, inspectorTab)
	if err != nil {
		return err
	}
	if len(tabs) == 0 {
		return errors.New("bench: the developer tools have no Inspector")
	}
	if err = s.Click(ctx, tabs[0]); err != nil {
		return err
	}
	if err = pause(ctx, inspectorRest); err != nil {
		return err
	}

	rows, err := s.Elements(ctx, inspectorRows)
	if err != nil {
		return err
	}
	if len(rows) <= inspectedRow {
		return fmt.Errorf("bench: the Inspector shows %d elements, too few to select one", len(rows))
	}
	if err = s.Click(ctx, rows[inspectedRow]); err != nil {
		return err
	}
	if err = pause(ctx, inspectorRest); err != nil {
		return err
	}

	boxes, err := s.Elements(ctx, inspectorBox)
	if err != nil {
		return err
	}
	if len(boxes) == 0 {
		return errors.New("bench: the Inspector shows no box, so it has no element selected")
	}

	return nil
}
