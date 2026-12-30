// Package driver is a small WebDriver client for the tools that drive light: the few commands they
// need, light's own among them.
package driver

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// The contexts light's driver finds elements in: the page, or light's own
// window around it.
const (
	ContextContent = "content"
	ContextChrome  = "chrome"
)

const (
	// actionsField names what Perform Actions is sent, and its path.
	actionsField = "actions"
	// ElementKey names an element's reference in what WebDriver answers.
	ElementKey = "element-6066-11e4-a52e-4f735466cecf"
)

// Session is a WebDriver session on a driven light.
type Session struct {
	base   string
	id     string
	client *http.Client
}

// answer is what a WebDriver command answers: its value, or an error.
type answer struct {
	Value json.RawMessage `json:"value"`
}

// driverError is a WebDriver error as a command answers it.
type driverError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// Wait asks the driver at base for its status until it answers,
// or ctx ends.
func Wait(ctx context.Context, base string) error {
	client := &http.Client{Timeout: 2 * time.Second}
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/status", nil)
		if err != nil {
			return err
		}
		res, err := client.Do(req)
		if err == nil {
			_ = res.Body.Close()
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("webdriver: the driver at %s never answered: %w", base, ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// New opens a session on the driver at base.
func New(ctx context.Context, base string) (*Session, error) {
	s := &Session{base: base, client: &http.Client{Timeout: 2 * time.Minute}}
	raw, err := s.call(ctx, http.MethodPost, "/session", map[string]any{"capabilities": map[string]any{}})
	if err != nil {
		return nil, err
	}

	var made struct {
		SessionID string `json:"sessionId"`
	}
	if err = json.Unmarshal(raw, &made); err != nil {
		return nil, fmt.Errorf("webdriver: a session was made, but its answer has no id: %w", err)
	}
	s.id = made.SessionID

	return s, nil
}

// At is the session id of the driver at base, opened before.
func At(base, id string, client *http.Client) *Session {
	return &Session{base: base, id: id, client: client}
}

// in is the path of a command of this session.
func (s *Session) in(command string) string {
	return "/session/" + s.id + "/" + command
}

// Navigate opens address and returns once the driver says the page is
// shown.
func (s *Session) Navigate(ctx context.Context, address string) error {
	_, err := s.call(ctx, http.MethodPost, s.in("url"), map[string]any{"url": address})

	return err
}

// Execute runs script in the page and returns what it returns.
func (s *Session) Execute(ctx context.Context, script string, args ...any) (json.RawMessage, error) {
	if args == nil {
		args = []any{}
	}
	body := map[string]any{"script": script, "args": args}

	return s.call(ctx, http.MethodPost, s.in("execute/sync"), body)
}

// WaitComplete waits until the page's document is complete.
func (s *Session) WaitComplete(ctx context.Context) error {
	for {
		raw, err := s.Execute(ctx, "return document.readyState")
		if err != nil {
			return err
		}
		if string(raw) == `"complete"` {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("webdriver: the page never completed: %w", ctx.Err())
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// Perform sends the actions of Perform Actions: sources as the standard
// spells them.
func (s *Session) Perform(ctx context.Context, actions []map[string]any) error {
	_, err := s.call(ctx, http.MethodPost, s.in(actionsField), map[string]any{actionsField: actions})

	return err
}

// StartRecording has light record the Performance tab's frames at level
// until StopRecording.
func (s *Session) StartRecording(ctx context.Context, level string) error {
	_, err := s.call(ctx, http.MethodPost, s.in("light/recording"), map[string]any{"level": level})

	return err
}

// StopRecording ends the recording and returns it, light's .pprof.
func (s *Session) StopRecording(ctx context.Context) ([]byte, error) {
	raw, err := s.call(ctx, http.MethodDelete, s.in("light/recording"), nil)
	if err != nil {
		return nil, err
	}

	var encoded string
	if err = json.Unmarshal(raw, &encoded); err != nil {
		return nil, fmt.Errorf("webdriver: the recording is no base64 string: %w", err)
	}

	return decoded(encoded)
}

// decoded is the bytes a command answered as a base64 string.
func decoded(encoded string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(encoded)
}

// SetWindowRect gives the window a size.
func (s *Session) SetWindowRect(ctx context.Context, width, height int) error {
	_, err := s.call(ctx, http.MethodPost, s.in("window/rect"), map[string]any{"width": width, "height": height})

	return err
}

// SetDevtools opens or closes light's developer tools and gives the
// panel a height, 0 for its own.
func (s *Session) SetDevtools(ctx context.Context, open bool, height int) error {
	_, err := s.call(ctx, http.MethodPost, s.in("light/devtools"), map[string]any{"open": open, "height": height})

	return err
}

// SetContext has the driver find elements in the page or in light's own
// window.
func (s *Session) SetContext(ctx context.Context, name string) error {
	_, err := s.call(ctx, http.MethodPost, s.in("light/context"), map[string]any{"context": name})

	return err
}

// Elements are the references of the elements selector finds.
func (s *Session) Elements(ctx context.Context, selector string) ([]string, error) {
	body := map[string]any{"using": "css selector", "value": selector}
	raw, err := s.call(ctx, http.MethodPost, s.in("elements"), body)
	if err != nil {
		return nil, err
	}

	var found []map[string]string
	if err = json.Unmarshal(raw, &found); err != nil {
		return nil, fmt.Errorf("webdriver: the elements of %s did not come as references: %w", selector, err)
	}

	references := make([]string, 0, len(found))
	for _, element := range found {
		references = append(references, element[ElementKey])
	}

	return references, nil
}

// Click clicks the element of a reference.
func (s *Session) Click(ctx context.Context, reference string) error {
	_, err := s.call(ctx, http.MethodPost, s.in("element/"+reference+"/click"), map[string]any{})

	return err
}

// Screenshot is the picture of what the context shows, a PNG.
func (s *Session) Screenshot(ctx context.Context) ([]byte, error) {
	raw, err := s.call(ctx, http.MethodGet, s.in("screenshot"), nil)
	if err != nil {
		return nil, err
	}

	var encoded string
	if err = json.Unmarshal(raw, &encoded); err != nil {
		return nil, fmt.Errorf("webdriver: the screenshot is no base64 string: %w", err)
	}

	return decoded(encoded)
}

// Close ends the session.
func (s *Session) Close(ctx context.Context) error {
	_, err := s.call(ctx, http.MethodDelete, "/session/"+s.id, nil)

	return err
}

// call sends one command and returns its value.
func (s *Session) call(ctx context.Context, method, path string, body any) (json.RawMessage, error) {
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.base+path, payload)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var got answer
	if err = json.Unmarshal(data, &got); err != nil {
		return nil, fmt.Errorf("webdriver: %s %s answered no JSON: %w", method, path, err)
	}
	if res.StatusCode >= http.StatusBadRequest {
		return nil, driverFailure(method, path, got.Value)
	}

	return got.Value, nil
}

// driverFailure is the error a failed command answered, as an error.
func driverFailure(method, path string, value json.RawMessage) error {
	var failed driverError
	if json.Unmarshal(value, &failed) != nil || failed.Error == "" {
		return errors.New("webdriver: " + method + " " + path + " failed: " + string(value))
	}

	return fmt.Errorf("webdriver: %s %s: %s: %s", method, path, failed.Error, failed.Message)
}

// Handle is the handle of the tab that is shown.
func (s *Session) Handle(ctx context.Context) (string, error) {
	raw, err := s.call(ctx, http.MethodGet, s.in("window"), nil)
	if err != nil {
		return "", err
	}

	var handle string
	err = json.Unmarshal(raw, &handle)

	return handle, err
}

// NewTab opens a tab beside the others and gives its handle. The one that is shown stays so.
func (s *Session) NewTab(ctx context.Context) (string, error) {
	raw, err := s.call(ctx, http.MethodPost, s.in("window/new"), map[string]any{"type": "tab"})
	if err != nil {
		return "", err
	}

	var made struct {
		Handle string `json:"handle"`
	}
	err = json.Unmarshal(raw, &made)

	return made.Handle, err
}

// Show has light show the tab of handle.
func (s *Session) Show(ctx context.Context, handle string) error {
	_, err := s.call(ctx, http.MethodPost, s.in("window"), map[string]any{"handle": handle})

	return err
}
