package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/internal/profiler"
	"github.com/lantervale/light/tools/internal/driver"
)

// tabbedDriver is a fakeDriver with tabs, which keeps the order they were shown in.
type tabbedDriver struct {
	fakeDriver

	tabs  int
	shown []string
}

func (f *tabbedDriver) handler() http.Handler {
	answer := func(w http.ResponseWriter, value any) {
		_ = json.NewEncoder(w).Encode(map[string]any{"value": value})
	}

	mux := http.NewServeMux()
	mux.Handle("/", f.fakeDriver.handler())
	mux.HandleFunc("GET /session/s1/window", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, "tab0")
	})
	mux.HandleFunc("POST /session/s1/window/new", func(w http.ResponseWriter, _ *http.Request) {
		f.tabs++
		answer(w, map[string]string{"handle": "tab" + strconv.Itoa(f.tabs), "type": "tab"})
	})
	mux.HandleFunc("POST /session/s1/window", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Handle string `json:"handle"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.shown = append(f.shown, body.Handle)
		answer(w, nil)
	})
	mux.HandleFunc("POST /session/s1/actions", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, nil)
	})

	return mux
}

func TestTabsAreReadLeftAndComeBackTo(t *testing.T) {
	fake := &tabbedDriver{}
	fake.frames = []profiler.Frame{
		{
			Took:   90 * time.Millisecond,
			Style:  2 * time.Millisecond,
			Layout: 3 * time.Millisecond,
			Paint:  25 * time.Millisecond,
		},
		{Took: 16 * time.Millisecond, Paint: 4 * time.Millisecond},
	}
	server := httptest.NewServer(fake.handler())
	defer server.Close()

	ctx := context.Background()
	s, err := driver.New(ctx, server.URL)
	if err != nil {
		t.Fatal(err)
	}

	held := []float64{700, 500}
	memory := func() (float64, error) {
		next := held[0]
		held = held[1:]

		return next, nil
	}

	r := &tabsRunner{tabs: 3, wait: time.Millisecond}
	got, err := r.measure(ctx, s, "https://a.test/", memory)
	if err != nil {
		t.Fatal(err)
	}

	want := measures{
		measureOpen: 700, measureWaited: 500,
		measureSwitchFrame: 30, measureSwitchWork: 34,
		measureReturnFrame: 30, measureReturnWork: 34,
	}
	for name, value := range want {
		if got[name] != value {
			t.Errorf("%s is %v, want %v", name, got[name], value)
		}
	}

	read := []string{"tab0", "tab1", "tab2"}
	toAndFro := []string{"tab1", "tab2", "tab1", "tab2"}
	back := []string{"tab0", "tab1"}
	if order := slices.Concat(read, toAndFro, back); !slices.Equal(fake.shown, order) {
		t.Errorf("shown %v, want %v", fake.shown, order)
	}
	if len(fake.navigated) != 3 {
		t.Errorf("%d pages were opened in 3 tabs", len(fake.navigated))
	}
}

func TestLightsMemoryIsReadFromWhatTheSystemSays(t *testing.T) {
	for said, want := range map[string]float64{
		"light [71]: 64-bit    Footprint: 1.5 GB (16384 bytes per page)": 1536,
		"light [71]: 64-bit    Footprint: 703 MB (16384 bytes per page)": 703,
		"light [71]: 64-bit    Footprint: 512 KB (16384 bytes per page)": 0.5,
	} {
		if got, err := footprintOf(said); err != nil || got != want {
			t.Errorf("%q is %v MB (%v), want %v", said, got, err, want)
		}
	}
	if _, err := footprintOf("no such process"); err == nil {
		t.Error("an answer without a footprint is no error")
	}

	if got, err := residentOf(" 2048\n"); err != nil || got != 2 {
		t.Errorf("2048 kB are %v MB (%v)", got, err)
	}
	if _, err := residentOf(""); err == nil {
		t.Error("an empty answer is no error")
	}
}

func TestTheTableOfTabsHasBothLights(t *testing.T) {
	samples := []sample{
		{target: tabsPage, scenario: tabsScenario, build: BuildLight, measures: measures{measureWaited: 500}},
		{target: tabsPage, scenario: tabsScenario, build: BuildAgainst, measures: measures{measureWaited: 650}},
	}
	table := tabsTable(&Report{Results: aggregate(samples)})
	if !strings.Contains(table, "| memory.waited.mb | 500.0 ±0 % | 650.0 ±0 % |") {
		t.Errorf("the table is\n%s", table)
	}
}
