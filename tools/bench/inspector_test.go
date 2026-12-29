package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/light/tools/internal/driver"
)

// fakeInspector answers the commands that select an element in the
// Inspector, and keeps them in order. It shows rows rows, and a box once
// one of them was clicked, unless it is deaf.
type fakeInspector struct {
	rows int
	deaf bool

	asked    []string
	selected bool
}

func (f *fakeInspector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	command := strings.TrimPrefix(r.URL.Path, "/session/s1/")
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)

	var value any
	switch command {
	case "light/devtools":
		f.asked = append(f.asked, "devtools")
	case "light/context":
		f.asked = append(f.asked, "context "+text(body["context"]))
	case "elements":
		value = f.found(text(body["value"]))
	default:
		f.asked = append(f.asked, command)
		if strings.HasPrefix(command, "element/row") && !f.deaf {
			f.selected = true
		}
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"value": value})
}

// text is a value of a body that is a string.
func text(value any) string {
	s, _ := value.(string)
	return s
}

// found are the elements the selector finds.
func (f *fakeInspector) found(selector string) []map[string]string {
	elements := []map[string]string{}
	add := func(reference string) {
		elements = append(elements, map[string]string{driver.ElementKey: reference})
	}

	switch selector {
	case inspectorTab:
		add("tab")
	case inspectorRows:
		for i := range f.rows {
			add("row" + strconv.Itoa(i))
		}
	case inspectorBox:
		if f.selected {
			add("box")
		}
	}

	return elements
}

// inspected opens the Inspector of fake.
func inspected(t *testing.T, fake *fakeInspector) error {
	t.Helper()
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	s := driver.At(server.URL, "s1", server.Client())

	return openInspector(t.Context(), s)
}

func TestTheInspectorIsOpenedOnAnElementAndThePageGivenBack(t *testing.T) {
	fake := &fakeInspector{rows: 9}

	if err := inspected(t, fake); err != nil {
		t.Fatal(err)
	}

	want := []string{"devtools", "context chrome", "element/tab/click", "element/row4/click", "context content"}
	if !slices.Equal(fake.asked, want) {
		t.Errorf("asked %v, want %v", fake.asked, want)
	}
}

func TestAnInspectorWithNothingSelectedIsAnErrorAndThePageIsGivenBack(t *testing.T) {
	fakes := map[string]*fakeInspector{
		"too few elements":    {rows: 2},
		"no element selected": {rows: 9, deaf: true},
	}

	for want, fake := range fakes {
		err := inspected(t, fake)

		if err == nil {
			t.Errorf("%s: no error, and the scroll would measure something else", want)
		}
		if last := fake.asked[len(fake.asked)-1]; last != "context content" {
			t.Errorf("%s: the last command is %q, want the page given back", want, last)
		}
	}
}
