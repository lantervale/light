package app //nolint:testpackage // the driver is checked against the screen whose tools it opens

import (
	"encoding/json"
	"testing"

	"github.com/lantervale/light/pkg/webdriver"
)

func TestTheDeveloperToolsOpenAndTakeAHeightOverWebDriver(t *testing.T) {
	srv, _ := crypt(t)
	d := drive(t)
	d.begin("{}")
	d.open(srv.URL + "/")

	var state webdriver.Devtools
	read := func(answer string) webdriver.Devtools {
		if err := json.Unmarshal([]byte(answer), &state); err != nil {
			t.Fatalf("the tools' state is no JSON: %v", err)
		}
		return state
	}
	if got := read(d.ok("GET", "/{s}/light/devtools", "")); got.Open {
		t.Fatalf("the tools show before they are opened: %+v", got)
	}

	got := read(d.ok("POST", "/{s}/light/devtools", `{"open":true,"height":240}`))
	d.world.RunFrames(2)
	if !got.Open || !d.session().tools.Open {
		t.Fatalf("the tools did not open: %+v", got)
	}
	if got.Height != 240 || d.tools.Height() != 240 {
		t.Errorf("the panel is %d high, asked 240", got.Height)
	}

	got = read(d.ok("POST", "/{s}/light/devtools", `{"open":false}`))
	if got.Open || d.session().tools.Open || got.Height != 0 {
		t.Errorf("the tools did not close with their height given back: %+v", got)
	}
	d.clean()
}
