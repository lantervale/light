package config

import (
	"slices"
	"time"
)

// The presets: how much quality and care light trades for speed.
const (
	PresetQuality  = "quality"
	PresetBalanced = "balanced"
	PresetSpeed    = "speed"
)

// The scales light may draw its windows at, in percent of the
// display's pixels.
const (
	FullScale          = 100
	ThreeQuartersScale = 75
	HalfScale          = 50
)

// The memory the scripts of one page may be given, in megabytes.
const (
	LowScriptMemory    = 256
	NormalScriptMemory = 512
	HighScriptMemory   = 1024
)

// The ways an animated picture may play: as many times as its file
// says, one time, or not at all.
const (
	PlayNormally = "normally"
	PlayOnce     = "once"
	PlayNever    = "never"
)

// Presets are the presets, from the most care to the most speed.
func Presets() []string { return []string{PresetQuality, PresetBalanced, PresetSpeed} }

// RenderScales are the scales a person may choose, ScriptMemories the
// memories, and PicturePlays the ways a picture plays.
func RenderScales() []int { return []int{FullScale, ThreeQuartersScale, HalfScale} }

func ScriptMemories() []int {
	return []int{LowScriptMemory, NormalScriptMemory, HighScriptMemory}
}

func PicturePlays() []string { return []string{PlayNormally, PlayOnce, PlayNever} }

// WithPreset is c with every value a preset rules as the preset of that
// name has it; the others stay.
func (c Config) WithPreset(name string) Config {
	c.Preset = name
	c.InstantScrolls = name == PresetSpeed
	c.ScriptMemory = NormalScriptMemory

	c.RenderScale = FullScale
	c.AnimatedPictures = PlayNormally
	if name == PresetSpeed {
		c.RenderScale = ThreeQuartersScale
		c.AnimatedPictures = PlayOnce
	}
	return c
}

// ScriptSlice is how long of each frame a page's scripts are given,
// and SlowNotice how long one runs before the person is asked whether
// to stop it: the preset alone rules them.
func (c Config) ScriptSlice() time.Duration {
	if c.Preset == PresetSpeed {
		return 4 * time.Millisecond
	}
	return 8 * time.Millisecond
}

func (c Config) SlowNotice() time.Duration {
	if c.Preset == PresetSpeed {
		return 3 * time.Second
	}
	return 5 * time.Second
}

// validPreset is c with the preset and the values it rules within what
// may be chosen.
func (c Config) validPreset() Config {
	d := Default()
	c.Preset = among(c.Preset, Presets(), d.Preset)
	c.RenderScale = among(c.RenderScale, RenderScales(), d.RenderScale)
	c.ScriptMemory = among(c.ScriptMemory, ScriptMemories(), d.ScriptMemory)
	c.AnimatedPictures = among(c.AnimatedPictures, PicturePlays(), d.AnimatedPictures)
	return c
}

func among[T comparable](value T, allowed []T, fallback T) T {
	if slices.Contains(allowed, value) {
		return value
	}
	return fallback
}
