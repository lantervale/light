package main

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lantervale/light/tools/internal/recording"
)

// kitHost is the host the kit pages are served as: no site, a name of the
// recording alone.
const kitHost = "kit.ember.test"

// kitPagesDir is where ember keeps its kit pages, one program each,
// which export themselves as HTML with EMBER_UI_EXPORT set.
const kitPagesDir = "ui/internal/pages"

// emberDir is the folder of the ember light builds with: the workspace's
// when one is used, the module cache's otherwise.
func emberDir(ctx context.Context, root string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", "list", "-m", "-f", "{{.Dir}}", "github.com/lantervale/ember")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("bench: finding ember: %w", err)
	}

	return strings.TrimSpace(string(out)), nil
}

// kitPages lists ember's kit pages in dir, by name.
func kitPages(ember string) ([]string, error) {
	entries, err := filepath.Glob(filepath.Join(ember, kitPagesDir, "kit-*"))
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		info, statErr := os.Stat(e)
		if statErr != nil || !info.IsDir() {
			continue
		}
		names = append(names, filepath.Base(e))
	}
	sort.Strings(names)
	if len(names) == 0 {
		return nil, fmt.Errorf("bench: no kit page under %s", filepath.Join(ember, kitPagesDir))
	}

	return names, nil
}

// exportKitPage runs the kit page called name in ember's folder and
// returns the HTML it exports.
func exportKitPage(ctx context.Context, ember, name string) ([]byte, error) {
	out := filepath.Join(os.TempDir(), "bench-"+name+".html")
	defer func() { _ = os.Remove(out) }()

	pkg := "./" + kitPagesDir + "/" + name
	cmd := exec.CommandContext(ctx, "go", "run", pkg)
	cmd.Dir = ember
	cmd.Env = append(os.Environ(), "EMBER_HIDDEN=1", "EMBER_UI_EXPORT="+out)
	if msg, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("bench: exporting %s: %w: %s", name, err, msg)
	}

	return os.ReadFile(out)
}

// kitAnswers is the recording of the kit pages: each at /<name>.html on
// kitHost, and an index at / linking them, all answered at once.
func kitAnswers(pages map[string][]byte) map[string]recording.Answer {
	names := make([]string, 0, len(pages))
	for name := range pages {
		names = append(names, name)
	}
	sort.Strings(names)

	kept := map[string]recording.Answer{}
	var index bytes.Buffer
	index.WriteString("<!DOCTYPE html>\n<html><head><meta charset=\"utf-8\"><title>ember kit</title></head><body>\n<ul>\n")
	for _, name := range names {
		path := "/" + name + ".html"
		kept[recording.Key(http.MethodGet, kitHost, path)] = htmlAnswer(pages[name])
		fmt.Fprintf(&index, "<li><a href=\"%s\">%s</a></li>\n", path, html.EscapeString(name))
	}
	index.WriteString("</ul>\n</body></html>\n")
	kept[recording.Key(http.MethodGet, kitHost, "/")] = htmlAnswer(index.Bytes())

	return kept
}

// htmlAnswer is body answered as an HTML page, at once.
func htmlAnswer(body []byte) recording.Answer {
	return recording.Answer{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {"text/html; charset=utf-8"}},
		Body:   body,
	}
}

// recordKit exports every kit page of ember and writes their recording
// into dir.
func recordKit(ctx context.Context, root, dir string) error {
	ember, err := emberDir(ctx, root)
	if err != nil {
		return err
	}
	names, err := kitPages(ember)
	if err != nil {
		return err
	}

	pages := map[string][]byte{}
	for _, name := range names {
		log.Printf("bench: exporting %s", name)
		pages[name], err = exportKitPage(ctx, ember, name)
		if err != nil {
			return err
		}
	}

	if err = os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	return recording.Save(dir, kitAnswers(pages))
}
