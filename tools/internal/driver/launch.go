package driver

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
)

// Launch starts the light at bin, hidden and driven, with dir as its own folder, and opens a session
// on it. What it gives back ends that light.
func Launch(ctx context.Context, bin, dir string) (*Session, func(), error) {
	listens, err := freeAddress(ctx)
	if err != nil {
		return nil, nil, err
	}

	light := exec.CommandContext(ctx, bin, "drive", "--address", listens, "--dir", dir)
	light.Env = append(os.Environ(), "EMBER_HIDDEN=1", "EMBER_CRASH_DIR="+dir)
	light.Stdout, light.Stderr = os.Stderr, os.Stderr
	if err = light.Start(); err != nil {
		return nil, nil, fmt.Errorf("starting light: %w", err)
	}
	stop := func() {
		_ = light.Process.Kill()
		_ = light.Wait()
	}

	base := "http://" + listens
	if err = Wait(ctx, base); err != nil {
		stop()
		return nil, nil, err
	}
	session, err := New(ctx, base)
	if err != nil {
		stop()
		return nil, nil, err
	}

	return session, stop, nil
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
