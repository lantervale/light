//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the presets are checked against the settings they write and what they apply

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/pkg/config"
)

// tuned is a light with the Tuning page open, driven in its own window.
func tuned(t *testing.T, opts Options) *driven {
	t.Helper()
	d := driveWith(t, opts)
	d.begin("{}")
	d.open(own + tuningName)
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	return d
}

// drawnAs fails unless the window scrolls and draws so.
func (d *driven) drawnAs(instant bool, scale float32) {
	d.t.Helper()
	if d.doc.InstantScrolls() != instant || d.doc.RenderScale() != scale {
		d.t.Fatalf("the window scrolls at once: %v, and draws at %v; want %v and %v", d.doc.InstantScrolls(),
			d.doc.RenderScale(), instant, scale)
	}
}

// chosenPreset is the button of the preset the page shows as chosen.
func (d *driven) chosenPreset() string {
	var chosen []string
	for _, button := range d.node("tune-preset").Children() {
		if pressed, _ := button.Attr("aria-pressed"); pressed == "true" {
			chosen = append(chosen, button.Text())
		}
	}
	return strings.Join(chosen, ", ")
}

func TestAPresetSetsItsValuesAtOnceAndIsKept(t *testing.T) {
	opts := Options{Dir: t.TempDir(), Downloads: t.TempDir()}
	d := tuned(t, opts)
	if chosen := d.chosenPreset(); chosen != "Balanced" {
		t.Fatalf("light starts on %q", chosen)
	}
	d.drawnAs(false, 1)

	d.clickOn("#tune-preset-speed")
	if chosen := d.chosenPreset(); chosen != "Speed" {
		t.Fatalf("after a click on Speed the page shows %q", chosen)
	}
	d.drawnAs(true, 0.75)
	if scrolling := d.doc.Value(d.node("tune-scrolling")); scrolling != instantScrolls {
		t.Errorf("the scrolling's row shows %q", scrolling)
	}
	if scale := d.doc.Value(d.node("tune-render-scale")); scale != "75" {
		t.Errorf("the render scale's row shows %q", scale)
	}

	if play := d.doc.Value(d.node("tune-animated-pictures")); play != config.PlayOnce {
		t.Errorf("the animated pictures' row shows %q", play)
	}

	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	kept, err := config.Load(filepath.Join(opts.Dir, configFile))
	if err != nil || kept != config.Default().WithPreset(config.PresetSpeed) {
		t.Fatalf("the file holds %+v, %v", kept, err)
	}
	again := tuned(t, opts)
	again.drawnAs(true, 0.75)
}

func TestAValueMovedFromItsPresetIsSaidAndSetBack(t *testing.T) {
	d := tuned(t, Options{Downloads: t.TempDir()})
	if said := d.node("tune-moved").Text(); said != "" {
		t.Fatalf("at first the page says %q", said)
	}

	d.clickOn("#tune-render-scale")
	d.ok("POST", "/{s}/actions", keys("", "", ""))
	d.drawnAs(false, 0.5)
	if said := d.shownText("#tune-moved"); said != "Moved since: Render scale. Click Balanced to set it back." {
		t.Errorf("the page says %q", said)
	}

	d.clickOn("#tune-preset-balanced")
	d.drawnAs(false, 1)
	if said := d.node("tune-moved").Text(); said != "" {
		t.Errorf("set back, the page says %q", said)
	}
}

func TestTheChoiceOfAnimatedPicturesHoldsInThePageAlreadyOpen(t *testing.T) {
	srv, _ := answers(t, map[string]answer{
		"/":           typed("text/html", `<title>Reel</title><img src="/moving.gif">`),
		"/moving.gif": typed("image/gif", string(reel(t))),
	})
	d := driveWith(t, Options{Downloads: t.TempDir()})
	d.begin("{}")
	d.open(srv.URL)
	if moves := d.moves(); !moves {
		t.Fatal("a picture that plays for ever is at rest at first")
	}

	for _, choice := range []struct {
		play  string
		want  ui.PicturePlay
		moves bool
	}{
		{config.PlayNever, ui.PlayNever, false},
		{config.PlayNormally, ui.PlayNormally, true},
		{config.PlayOnce, ui.PlayOnce, false},
	} {
		d.configure(func(c *config.Config) { c.AnimatedPictures = choice.play })
		if got := d.doc.AnimatedPictures(); got != choice.want {
			t.Errorf("%s: the window plays pictures as %v, want %v", choice.play, got, choice.want)
		}
		d.until("the page's picture as "+choice.play+" has it", func() bool { return d.moves() == choice.moves })
	}
}

// reel is a picture of two frames that plays for ever.
func reel(t *testing.T) []byte {
	t.Helper()
	bounds := image.Rect(0, 0, 8, 8)
	moving := &gif.GIF{Delay: []int{5, 5}}
	for _, shade := range []color.Color{color.Black, color.White} {
		frame := image.NewPaletted(bounds, color.Palette{shade})
		moving.Image = append(moving.Image, frame)
	}

	var file bytes.Buffer
	if err := gif.EncodeAll(&file, moving); err != nil {
		t.Fatal(err)
	}
	return file.Bytes()
}

// moves is whether the window asks for a frame soon, once it has drawn
// what changed.
func (d *driven) moves() bool {
	const soon = 200 * time.Millisecond
	for range 3 {
		d.frame()
	}
	now, at := d.win.TakeFrameRequest()

	return now || !at.IsZero() && time.Until(at) < soon
}

func TestEachValueAPresetSetsSaysWhatItDoes(t *testing.T) {
	d := tuned(t, Options{Downloads: t.TempDir()})
	for row, words := range map[string][]string{
		"#tune-preset-row":            {"Quality", "Balanced", "Speed", "play once", "4 ms", "after 3 s"},
		"#tune-scrolling-row":         {"Smooth", "Instant", "the wheel and the keys"},
		"#tune-render-scale-row":      {"0.75", "0.5", "Higher:", "Lower:"},
		"#tune-animated-pictures-row": {"Normally", "Once", "Never", "the pages already open"},
		"#tune-script-memory-row":     {"256 MB", "512 MB", "1 GB", "pages past it are stopped", "from now on"},
	} {
		text := d.node(strings.TrimPrefix(row, "#")).Text()
		for _, said := range words {
			if !strings.Contains(text, said) {
				t.Errorf("%s does not say %q: %q", row, said, text)
			}
		}
	}
}

func TestThePagesLoadedFromNowOnAreGivenWhatIsSet(t *testing.T) {
	d := tuned(t, Options{Downloads: t.TempDir()})
	d.clickOn("#tune-preset-speed")
	d.clickOn("#tune-script-memory")
	d.ok("POST", "/{s}/actions", keys("", ""))
	if d.config.ScriptMemory != config.HighScriptMemory {
		t.Fatalf("the script memory is %d MB", d.config.ScriptMemory)
	}

	srv, _ := answers(t, map[string]answer{
		"/":      typed("text/html", `<title>Page</title><script>1</script><iframe src="/frame"></iframe>`),
		"/frame": typed("text/html", `<title>Frame</title><script>1</script>`),
	})
	d.ok("POST", "/{s}/light/context", `{"context":"content"}`)
	d.open(srv.URL)

	session := d.session()
	hosts := map[string]dom.Host{"the page": d.scriptHost(d.browser.Tab(), session, session.scripts)}
	for _, f := range d.framesOf(d.browser.Tab(), session.scripts.page).all {
		hosts["its frame"] = d.frameHost(f, f.run)
	}
	if len(hosts) != 2 {
		t.Fatalf("the page and its frame make %d hosts", len(hosts))
	}
	for of, host := range hosts {
		if host.Memory != 1<<30 || host.Slice != 4*time.Millisecond || host.Patience.Notice != 3*time.Second {
			t.Errorf("%s is given %d bytes, %v a frame, and is asked about at %v", of, host.Memory, host.Slice,
				host.Patience.Notice)
		}
	}
}

func TestTheArrowOfAChoiceStandsBesideItsText(t *testing.T) {
	const arrow = `"26px"`
	d := tuned(t, Options{Downloads: t.TempDir()})
	for _, choice := range []string{"#tune-scrolling", "#tune-render-scale", "#tune-animated-pictures",
		"#tune-script-memory"} {
		element := d.find(choice)
		if room := d.ok("GET", "/{s}/element/"+element+"/css/padding-right", ""); room != arrow {
			t.Errorf("%s leaves its arrow %v, want %s", choice, room, arrow)
		}
	}
}
