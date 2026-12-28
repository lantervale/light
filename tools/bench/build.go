package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// emberStamp is the variable of cmd/light that holds the ember commit a
// light was built with. Go names no commit for an ember of the workspace,
// so build writes it with -X, and go version -m reads it back.
const emberStamp = "main.ember"

// changedMark ends the stamped commit of an ember with changes of its own.
const changedMark = "-dirty"

// runBuild parses the build command's flags and builds a light to measure.
func runBuild(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	var out string
	flags.StringVar(&out, "out", ".bench/light", "where the light goes")
	if err := flags.Parse(args); err != nil {
		return err
	}

	root, err := moduleRoot(ctx)
	if err != nil {
		return err
	}
	out, err = filepath.Abs(out)
	if err != nil {
		return err
	}
	commit, changed, err := workspaceEmber(ctx, root)
	if err != nil {
		return err
	}

	//nolint:gosec // go itself, with the flags buildArgs writes
	cmd := exec.CommandContext(ctx, "go", buildArgs(out, commit, changed)...)
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

// workspaceEmber is the commit of the ember of the workspace and whether
// its tree has changes; "" when light builds with the ember its go.mod
// pins, which the binary names by itself.
func workspaceEmber(ctx context.Context, root string) (string, bool, error) {
	cmd := exec.CommandContext(ctx, "go", "list", "-m", "-f", "{{.Main}}", "github.com/lantervale/ember")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "", false, fmt.Errorf("bench: finding ember: %w", err)
	}
	if strings.TrimSpace(string(out)) != "true" {
		return "", false, nil
	}

	dir, err := emberDir(ctx, root)
	if err != nil {
		return "", false, err
	}
	commit, changed := gitState(ctx, dir)

	return commit, changed, nil
}

// buildArgs are go's arguments to build light into out with its JavaScript
// engine, stamped with ember's commit when there is one to stamp.
func buildArgs(out, commit string, changed bool) []string {
	args := []string{"build", "-tags", "v8"}
	if commit != "" {
		stamp := commit
		if changed {
			stamp += changedMark
		}
		args = append(args, "-ldflags", "-X "+emberStamp+"="+stamp)
	}

	return append(args, "-o", out, "./cmd/light")
}

// stampedEmber reads the ember commit of the -ldflags setting, as go version
// -m prints it, and whether that ember had changes; "" for none.
func stampedEmber(setting string) (string, bool) {
	_, after, found := strings.Cut(setting, emberStamp+"=")
	if !found {
		return "", false
	}
	stamp, _, _ := strings.Cut(after, " ")
	stamp = strings.Trim(stamp, `"'`)

	return strings.CutSuffix(stamp, changedMark)
}
