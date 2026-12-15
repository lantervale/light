package recording_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/lantervale/light/tools/internal/recording"
)

func TestAnswersSavedAreLoadedAsTheyWere(t *testing.T) {
	dir := t.TempDir()
	key := recording.Key(http.MethodGet, "a.test", "/page?x=1")
	kept := map[string]recording.Answer{
		key: {
			Status: http.StatusOK,
			Header: http.Header{"Content-Type": {"text/html"}},
			Body:   []byte("<p>hi</p>"),
			First:  10 * time.Millisecond,
			Last:   30 * time.Millisecond,
		},
	}

	err := recording.Save(dir, kept)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := recording.Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	got := loaded[key]
	if key != "GET https://a.test/page?x=1" {
		t.Errorf("key %q", key)
	}
	if got.Status != http.StatusOK || string(got.Body) != "<p>hi</p>" || got.Last != 30*time.Millisecond ||
		got.Header.Get("Content-Type") != "text/html" {
		t.Errorf("loaded %+v", got)
	}
}

func TestAFolderWithoutAnswersDoesNotLoad(t *testing.T) {
	_, err := recording.Load(t.TempDir())

	if err == nil {
		t.Fatal("loaded answers from an empty folder")
	}
}
