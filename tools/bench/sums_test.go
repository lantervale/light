package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lantervale/light/tools/internal/recording"
)

func TestTheSumsOfACorpusNameEachRecordingThatHasAnswers(t *testing.T) {
	dir := t.TempDir()
	pages := []Page{
		{Name: "a", Recording: "a"},
		{Name: "b", Recording: "b"},
		{Name: "c", Recording: "a"},
	}
	kept := map[string]recording.Answer{recording.Key(http.MethodGet, "a.test", "/"): {Status: http.StatusOK}}
	if err := os.MkdirAll(filepath.Join(dir, "a"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := recording.Save(filepath.Join(dir, "a"), kept); err != nil {
		t.Fatal(err)
	}

	err := writeSums(dir, pages)
	if err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(filepath.Join(dir, sumsFile))
	if err != nil {
		t.Fatal(err)
	}
	sums, err := parseSums(strings.NewReader(string(written)))
	if err != nil {
		t.Fatal(err)
	}

	if len(sums) != 1 || len(sums["a"]) != 64 {
		t.Errorf("sums %v, want the one recording with answers", sums)
	}
	if !strings.HasSuffix(strings.TrimSpace(string(written)), "  a/answers.json") {
		t.Errorf("the sums file reads %q", written)
	}
}

func TestSumsDifferWhereAChecksumChangedOrARecordingIsOnOneSideOnly(t *testing.T) {
	have := map[string]string{"a": "1", "b": "2", "d": "4"}
	want := map[string]string{"a": "1", "b": "3", "c": "5"}

	differ := sumsDiffer(have, want)

	if strings.Join(differ, " ") != "b c d" {
		t.Errorf("differ %v", differ)
	}
}

func TestASumsLineIsAChecksumAndAPath(t *testing.T) {
	_, err := parseSums(strings.NewReader("abc\n"))

	if err == nil {
		t.Fatal("accepted a line without a path")
	}
}
