//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/input"

	"github.com/lantervale/light/internal/dom"
)

// heardWhile presses and lets go of the key k on an element of the page keyed, whose script prevents
// the event stop and runs for busy meanwhile. It is what the page heard, and whether its box is
// ticked.
func heardWhile(t *testing.T, id string, k input.Key, stop string, busy time.Duration) string {
	t.Helper()
	_, transport := framingOf(t, map[string]answer{"site.test/": page(keyed)})
	s := showWith(t, Options{
		Transport: transport,
		Downloads: t.TempDir(),
		Patient:   busy > 0,
		Patience:  dom.Patience{After: busy / 4, Notice: time.Minute, Again: time.Minute},
	})
	s.visit("https://site.test/")
	s.running("")
	s.clickAt(s.inPage("end"))

	spin := strconv.FormatInt(busy.Milliseconds(), 10)
	s.does("", `ready("`+id+`"); stop = "`+stop+`"; globalThis.done = false; setTimeout(() => {
		const until = Date.now() + `+spin+`;
		while (Date.now() < until) {}
		done = true;
	}, 0)`)
	for end := time.Now().Add(busy / 2); time.Now().Before(end); {
		s.frame()
	}
	if k == input.KeySpace {
		s.in.AddText(' ')
	}
	if k == input.KeyA {
		s.in.AddText('a')
	}
	s.press(k)
	s.frame()
	if busy > 0 {
		time.Sleep(busy)
	}
	s.until("the script ended", func() bool { return s.within("", `String(done)`) == "true" })
	for range 4 {
		s.frame()
	}

	return s.within("", `told() + ", ticked: " + document.getElementById("checkbox").checked`)
}

// TestABusyPageHearsTheKeysAsACalmOne presses keys while a script runs long: the page hears each
// once it ended, and once, whatever light did by then.
func TestABusyPageHearsTheKeysAsACalmOne(t *testing.T) {
	const busy = 800 * time.Millisecond
	for _, c := range []struct {
		id   string
		key  input.Key
		stop string
	}{
		{id: "checkbox", key: input.KeySpace},
		{id: "checkbox", key: input.KeyEnter},
		{id: "radio", key: input.KeySpace},
		{id: "button", key: input.KeySpace},
		{id: "button", key: input.KeyEnter},
		{id: "summary", key: input.KeyEnter},
		{id: "submit", key: input.KeyEnter},
		{id: "submit", key: input.KeyEnter, stop: "keydown"},
		{id: "submit", key: input.KeySpace, stop: "keydown"},
		{id: "submit", key: input.KeySpace, stop: "click"},
		{id: "button", key: input.KeyA},
	} {
		t.Run(c.id+" "+strconv.Itoa(int(c.key))+" "+c.stop, func(t *testing.T) {
			calm := heardWhile(t, c.id, c.key, c.stop, 0)

			assert.Contains(t, calm, "keyup")
			assert.Equal(t, calm, heardWhile(t, c.id, c.key, c.stop, busy))
		})
	}
}
