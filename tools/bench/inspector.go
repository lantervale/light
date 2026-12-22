package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// The contexts light's driver finds elements in: the page, or light's own
// window around it.
const (
	contextContent = "content"
	contextChrome  = "chrome"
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

// elementKey names an element's reference in what WebDriver answers.
const elementKey = "element-6066-11e4-a52e-4f735466cecf"

// openInspector opens the developer tools on the Inspector with an
// element of the page selected, and gives the driver the page back.
func openInspector(ctx context.Context, s *session) error {
	if err := s.SetDevtools(ctx, true, splitFrom); err != nil {
		return err
	}
	if err := s.SetContext(ctx, contextChrome); err != nil {
		return err
	}

	selected := selectInspected(ctx, s)
	back := s.SetContext(ctx, contextContent)

	return errors.Join(selected, back)
}

// selectInspected shows the Inspector and clicks a row of its tree. It
// fails when nothing is selected after, as the scroll would then measure
// something else.
func selectInspected(ctx context.Context, s *session) error {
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

// SetContext has the driver find elements in the page or in light's own
// window.
func (s *session) SetContext(ctx context.Context, name string) error {
	_, err := s.call(ctx, http.MethodPost, s.in("light/context"), map[string]any{"context": name})

	return err
}

// Elements are the references of the elements selector finds.
func (s *session) Elements(ctx context.Context, selector string) ([]string, error) {
	body := map[string]any{"using": "css selector", keyValue: selector}
	raw, err := s.call(ctx, http.MethodPost, s.in("elements"), body)
	if err != nil {
		return nil, err
	}

	var found []map[string]string
	if err = json.Unmarshal(raw, &found); err != nil {
		return nil, fmt.Errorf("bench: the elements of %s did not come as references: %w", selector, err)
	}

	references := make([]string, 0, len(found))
	for _, element := range found {
		references = append(references, element[elementKey])
	}

	return references, nil
}

// Click clicks the element of a reference.
func (s *session) Click(ctx context.Context, reference string) error {
	_, err := s.call(ctx, http.MethodPost, s.in("element/"+reference+"/click"), map[string]any{})

	return err
}
