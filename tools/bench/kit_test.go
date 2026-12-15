package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lantervale/light/tools/internal/recording"
)

func TestTheKitRecordingServesEveryPageAndAnIndexOfThem(t *testing.T) {
	pages := map[string][]byte{
		"kit-09-button": []byte("<p>button</p>"),
		"kit-01-label":  []byte("<p>label</p>"),
	}

	kept := kitAnswers(pages)

	button := kept[recording.Key(http.MethodGet, kitHost, "/kit-09-button.html")]
	if button.Status != http.StatusOK || string(button.Body) != "<p>button</p>" ||
		!strings.HasPrefix(button.Header.Get("Content-Type"), "text/html") {
		t.Errorf("the button page is answered %+v", button)
	}
	index := string(kept[recording.Key(http.MethodGet, kitHost, "/")].Body)
	label := strings.Index(index, "kit-01-label.html")
	if label < 0 || label > strings.Index(index, "kit-09-button.html") {
		t.Errorf("the index lists the pages in order:\n%s", index)
	}
	if len(kept) != 3 {
		t.Errorf("%d answers, want the two pages and the index", len(kept))
	}
}

func TestTheKitPagesAreTheKitFoldersOfEmbersPagesByName(t *testing.T) {
	ember := t.TempDir()
	for _, name := range []string{"kit-09-button", "kit-01-label", "ascii-breaks"} {
		if err := os.MkdirAll(filepath.Join(ember, kitPagesDir, name), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(ember, kitPagesDir, "kit-file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	names, err := kitPages(ember)

	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, " ") != "kit-01-label kit-09-button" {
		t.Errorf("kit pages %v", names)
	}
}

func TestAnEmberWithoutKitPagesIsRefused(t *testing.T) {
	_, err := kitPages(t.TempDir())

	if err == nil {
		t.Fatal("accepted an ember without kit pages")
	}
}
