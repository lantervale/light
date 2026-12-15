package main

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

// session is a WebDriver session on a driven light: the few commands the
// bench drives a page with.
type session struct {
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

// waitForDriver asks the driver at base for its status until it answers,
// or ctx ends.
func waitForDriver(ctx context.Context, base string) error {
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
			return fmt.Errorf("bench: the driver at %s never answered: %w", base, ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// newSession opens a session on the driver at base.
func newSession(ctx context.Context, base string) (*session, error) {
	s := &session{base: base, client: &http.Client{Timeout: 2 * time.Minute}}
	raw, err := s.call(ctx, http.MethodPost, "/session", map[string]any{"capabilities": map[string]any{}})
	if err != nil {
		return nil, err
	}

	var made struct {
		SessionID string `json:"sessionId"`
	}
	if err = json.Unmarshal(raw, &made); err != nil {
		return nil, fmt.Errorf("bench: a session was made, but its answer has no id: %w", err)
	}
	s.id = made.SessionID

	return s, nil
}

// in is the path of a command of this session.
func (s *session) in(command string) string {
	return "/session/" + s.id + "/" + command
}

// Navigate opens address and returns once the driver says the page is
// shown.
func (s *session) Navigate(ctx context.Context, address string) error {
	_, err := s.call(ctx, http.MethodPost, s.in("url"), map[string]any{"url": address})

	return err
}

// Execute runs script in the page and returns what it returns.
func (s *session) Execute(ctx context.Context, script string, args ...any) (json.RawMessage, error) {
	if args == nil {
		args = []any{}
	}
	body := map[string]any{"script": script, "args": args}

	return s.call(ctx, http.MethodPost, s.in("execute/sync"), body)
}

// WaitComplete waits until the page's document is complete.
func (s *session) WaitComplete(ctx context.Context) error {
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
			return fmt.Errorf("bench: the page never completed: %w", ctx.Err())
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// Perform sends the actions of Perform Actions: sources as the standard
// spells them.
func (s *session) Perform(ctx context.Context, actions []map[string]any) error {
	_, err := s.call(ctx, http.MethodPost, s.in(keyActions), map[string]any{keyActions: actions})

	return err
}

// StartRecording has light record the Performance tab's frames at level
// until StopRecording.
func (s *session) StartRecording(ctx context.Context, level string) error {
	_, err := s.call(ctx, http.MethodPost, s.in("light/recording"), map[string]any{"level": level})

	return err
}

// StopRecording ends the recording and returns it, light's .pprof.
func (s *session) StopRecording(ctx context.Context) ([]byte, error) {
	raw, err := s.call(ctx, http.MethodDelete, s.in("light/recording"), nil)
	if err != nil {
		return nil, err
	}

	var encoded string
	if err = json.Unmarshal(raw, &encoded); err != nil {
		return nil, fmt.Errorf("bench: the recording is no base64 string: %w", err)
	}

	return decodeBase64(encoded)
}

// decodeBase64 is the bytes a command answered as a base64 string.
func decodeBase64(encoded string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(encoded)
}

// recordingProgress is how far the recording under way has come, as
// light answers GET light/recording: frames, the last frame's start and
// the last busy frame's start, -1 for none, in nanoseconds.
type recordingProgress struct {
	Frames int   `json:"frames"`
	At     int64 `json:"at"`
	BusyAt int64 `json:"busyAt"`
}

// Recording asks how far the recording under way has come.
func (s *session) Recording(ctx context.Context) (recordingProgress, error) {
	var progress recordingProgress
	raw, err := s.call(ctx, http.MethodGet, s.in("light/recording"), nil)
	if err != nil {
		return progress, err
	}
	err = json.Unmarshal(raw, &progress)

	return progress, err
}

// SetWindowRect gives the window a size.
func (s *session) SetWindowRect(ctx context.Context, width, height int) error {
	_, err := s.call(ctx, http.MethodPost, s.in("window/rect"), map[string]any{"width": width, "height": height})

	return err
}

// SetDevtools opens or closes light's developer tools and gives the
// panel a height, 0 for its own.
func (s *session) SetDevtools(ctx context.Context, open bool, height int) error {
	_, err := s.call(ctx, http.MethodPost, s.in("light/devtools"), map[string]any{"open": open, "height": height})

	return err
}

// Close ends the session.
func (s *session) Close(ctx context.Context) error {
	_, err := s.call(ctx, http.MethodDelete, "/session/"+s.id, nil)

	return err
}

// call sends one command and returns its value.
func (s *session) call(ctx context.Context, method, path string, body any) (json.RawMessage, error) {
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
		return nil, fmt.Errorf("bench: %s %s answered no JSON: %w", method, path, err)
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
		return errors.New("bench: " + method + " " + path + " failed: " + string(value))
	}

	return fmt.Errorf("bench: %s %s: %s: %s", method, path, failed.Error, failed.Message)
}
