package config_test

import (
	"testing"
	"time"

	"github.com/lantervale/light/pkg/config"
)

func TestAFileFromBeforeThePresetsReadsAsBalanced(t *testing.T) {
	c, err := config.Decode([]byte(`{"zoom": 120}`))
	if err != nil {
		t.Fatal(err)
	}
	if c.Preset != config.PresetBalanced || c != c.WithPreset(config.PresetBalanced) {
		t.Fatalf("it reads %+v", c)
	}
}

func TestEachPresetSetsWhatMerlinRuled(t *testing.T) {
	for _, want := range []struct {
		preset        string
		instant       bool
		scale, memory int
		slice, notice time.Duration
	}{
		{config.PresetQuality, false, 100, 512, 8 * time.Millisecond, 5 * time.Second},
		{config.PresetBalanced, false, 100, 512, 8 * time.Millisecond, 5 * time.Second},
		{config.PresetSpeed, true, 75, 512, 4 * time.Millisecond, 3 * time.Second},
	} {
		moved := config.Default()
		moved.InstantScrolls = !want.instant
		moved.RenderScale = config.HalfScale
		moved.ScriptMemory = config.HighScriptMemory
		moved.SheetCache = 64

		c := moved.WithPreset(want.preset)
		if c.InstantScrolls != want.instant || c.RenderScale != want.scale || c.ScriptMemory != want.memory {
			t.Errorf("%s sets %+v", want.preset, c)
		}
		if c.ScriptSlice() != want.slice || c.SlowNotice() != want.notice {
			t.Errorf("%s gives scripts %v a frame and asks at %v", want.preset, c.ScriptSlice(), c.SlowNotice())
		}
		if c.SheetCache != 64 {
			t.Errorf("%s moves the stylesheet cache to %d MB", want.preset, c.SheetCache)
		}
		if c != c.Valid() {
			t.Errorf("%s is not valid: %+v", want.preset, c)
		}
	}
}

func TestAValueNobodyMayChooseIsTheDefault(t *testing.T) {
	c := config.Default()
	c.Preset = "fastest"
	c.RenderScale = 60
	c.ScriptMemory = 4096
	if got := c.Valid(); got != config.Default() {
		t.Fatalf("they are kept as %+v", got)
	}
}
