package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/lantervale/light/pkg/config"
	"github.com/lantervale/light/tools/internal/driver"
)

// pages are what light shows where no address is given.
//
//go:embed page.html page.css
var pages embed.FS

// The size of the window, in points.
const (
	windowWidth  = 1100
	windowHeight = 760
)

// view is what to show and take a picture of.
type view struct {
	// address is the page to open.
	address string
	// tab is the ID of the tab of the developer tools to open, "" for none, and height how high
	// they are.
	tab    string
	height int
	// clicks are the elements of light's window clicked then, by their selectors, in order.
	clicks []string
	// rest is how long it waits before the picture.
	rest time.Duration
}

// name is what the pictures of v are called, but for the system and the appearance.
func (v view) name() string {
	if v.tab == "" {
		return "page"
	}

	return v.tab
}

// taken shows v in the light at the other end of s, and is the picture of its window.
func (v view) taken(ctx context.Context, s *driver.Session) ([]byte, error) {
	if err := s.SetWindowRect(ctx, windowWidth, windowHeight); err != nil {
		return nil, err
	}
	if err := s.Navigate(ctx, v.address); err != nil {
		return nil, err
	}
	if v.tab != "" {
		if err := s.SetDevtools(ctx, true, v.height); err != nil {
			return nil, err
		}
	}
	if err := s.SetContext(ctx, driver.ContextChrome); err != nil {
		return nil, err
	}

	clicks := v.clicks
	if v.tab != "" {
		clicks = append([]string{"#dt-tab-" + v.tab}, clicks...)
	}
	for _, selector := range clicks {
		if err := clickOn(ctx, s, selector); err != nil {
			return nil, err
		}
	}
	if err := pause(ctx, v.rest); err != nil {
		return nil, err
	}

	var picture []byte
	err := tried(triesOn(runtime.GOOS), os.Stderr, func() error {
		var failed error
		picture, failed = s.Screenshot(ctx)

		return failed
	})

	return picture, err
}

// settle is how long light has to show what a click changed.
const settle = 200 * time.Millisecond

func clickOn(ctx context.Context, s *driver.Session, selector string) error {
	found, err := s.Elements(ctx, selector)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return fmt.Errorf("light's window has no %s", selector)
	}
	if err = s.Click(ctx, found[0]); err != nil {
		return fmt.Errorf("clicking %s: %w", selector, err)
	}

	return pause(ctx, settle)
}

func pause(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// look has the light at bin show v in an appearance, and keeps the picture in out.
func look(ctx context.Context, bin, out, appearance string, v view) error {
	dir, err := profileOf(appearance)
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	listens, err := freeAddress(ctx)
	if err != nil {
		return err
	}
	light := exec.CommandContext(ctx, bin, "drive", "--address", listens, "--dir", dir)
	light.Env = append(os.Environ(), "EMBER_HIDDEN=1", "EMBER_CRASH_DIR="+dir)
	light.Stdout, light.Stderr = os.Stderr, os.Stderr
	if err = light.Start(); err != nil {
		return fmt.Errorf("starting light: %w", err)
	}
	defer func() {
		_ = light.Process.Kill()
		_ = light.Wait()
	}()

	base := "http://" + listens
	if err = driver.Wait(ctx, base); err != nil {
		return err
	}
	s, err := driver.New(ctx, base)
	if err != nil {
		return err
	}
	picture, err := v.taken(ctx, s)
	if err != nil {
		return err
	}

	name := v.name() + "-" + runtime.GOOS + "-" + appearance + ".png"

	return os.WriteFile(filepath.Join(out, name), picture, 0o600)
}

// profileOf is a new folder of light's own, whose settings have it drawn in an appearance.
func profileOf(appearance string) (string, error) {
	dir, err := os.MkdirTemp("", "light-look-")
	if err != nil {
		return "", err
	}
	settings, err := json.Marshal(map[string]string{"appearance": appearance})
	if err != nil {
		return "", err
	}

	return dir, os.WriteFile(filepath.Join(dir, "config.json"), settings, 0o600)
}

// freeAddress is an address of this machine that nothing listens at.
func freeAddress(ctx context.Context) (string, error) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	address := listener.Addr().String()

	return address, listener.Close()
}

// served serves the pages of this folder until ctx ends, and is the address of the first.
func served(ctx context.Context) (string, error) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	server := &http.Server{
		Handler:           http.FileServerFS(pages),
		ReadHeaderTimeout: time.Minute,
	}
	go func() { _ = server.Serve(listener) }()
	context.AfterFunc(ctx, func() { _ = server.Close() })

	return "http://" + listener.Addr().String() + "/page.html", nil
}

// appearances are the two that light is looked at in.
func appearances() []string {
	return []string{config.AppearanceLight, config.AppearanceDark}
}
