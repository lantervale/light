package app

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/config"
)

// The values of the choice of how pages scroll.
const (
	smoothScrolls  = "smooth"
	instantScrolls = "instant"
)

// choosable is a value of the Tuning page a preset sets and a person
// may then choose among a few.
type choosable struct {
	id, label           string
	does, higher, lower string
	options             []option
	of                  func(config.Config) string
	set                 func(c *config.Config, chosen string)
}

type option struct{ value, label string }

// choosables are the values the presets set, one row each.
func choosables() []choosable {
	return []choosable{{
		id:    "tune-scrolling",
		label: "Scrolling",
		does:  "How a page moves under the wheel and the keys; light's own pages too.",
		higher: "Smooth: the page glides to where it goes, which is easier to follow and draws a frame at every " +
			"step.",
		lower: "Instant: the page is there at once, for fewer frames. A page that asks for a smooth scroll of its " +
			"own still gets it.",
		options: []option{
			{smoothScrolls, "Smooth"},
			{instantScrolls, "Instant"},
		},
		of: func(c config.Config) string {
			if c.InstantScrolls {
				return instantScrolls
			}
			return smoothScrolls
		},
		set: func(c *config.Config, chosen string) { c.InstantScrolls = chosen == instantScrolls },
	}, {
		id:    "tune-render-scale",
		label: "Render scale",
		does: "The size light draws its windows at, the bars and the pages, before it stretches them to the " +
			"display.",
		higher:  "Higher: sharper; 1 draws every pixel of the display.",
		lower:   "Lower: softer text and pictures, for fewer pixels to draw: 0.75 draws 56 % of them, 0.5 a quarter.",
		options: scales(),
		of:      func(c config.Config) string { return strconv.Itoa(c.RenderScale) },
		set:     func(c *config.Config, chosen string) { c.RenderScale, _ = strconv.Atoi(chosen) },
	}, {
		id:    "tune-animated-pictures",
		label: "Animated pictures",
		does:  "How the animated pictures of a page play, such as GIFs; the pages already open too.",
		higher: "Normally: a picture plays as many times as its file says, which is often for ever, and light draws " +
			"for as long as it moves.",
		lower: "Once: each plays through one time and rests on its last picture. Never: each stays on its first. " +
			"Light draws nothing for a picture at rest.",
		options: []option{
			{config.PlayNormally, "Normally"},
			{config.PlayOnce, "Once"},
			{config.PlayNever, "Never"},
		},
		of:  func(c config.Config) string { return c.AnimatedPictures },
		set: func(c *config.Config, chosen string) { c.AnimatedPictures = chosen },
	}, {
		id:    "tune-script-memory",
		label: "Script memory",
		does: "The memory the scripts of one page may use: pages past it are stopped. It applies to the pages " +
			"loaded from now on.",
		higher:  "Higher: a heavier page keeps running, and may take more of the machine's memory.",
		lower:   "Lower: a page that keeps growing is stopped sooner. It saves memory, not time.",
		options: memories(),
		of:      func(c config.Config) string { return strconv.Itoa(c.ScriptMemory) },
		set:     func(c *config.Config, chosen string) { c.ScriptMemory, _ = strconv.Atoi(chosen) },
	}}
}

func scales() []option {
	var options []option
	for _, percent := range config.RenderScales() {
		label := strconv.FormatFloat(float64(percent)/100, 'g', -1, 64)
		options = append(options, option{strconv.Itoa(percent), label})
	}
	return options
}

func memories() []option {
	var options []option
	for _, megabytes := range config.ScriptMemories() {
		label := strconv.Itoa(megabytes) + " MB"
		if megabytes == config.HighScriptMemory {
			label = "1 GB"
		}
		options = append(options, option{strconv.Itoa(megabytes), label})
	}
	return options
}

// presetNames are what the presets are called.
func presetNames() map[string]string {
	return map[string]string{
		config.PresetQuality:  "Quality",
		config.PresetBalanced: "Balanced",
		config.PresetSpeed:    "Speed",
	}
}

// presetRow is the choice of a preset, with what the presets do, and
// the values moved away from the one chosen.
func (s *Screen) presetRow() *ui.Node {
	names := presetNames()
	choice := html.Div(
		ui.ID("tune-preset"),
		ui.Class("choice"),
		ui.Attr("role", "group"),
		ui.Attr("aria-label", "Preset"),
	)
	buttons := map[string]*ui.Node{}
	for _, preset := range config.Presets() {
		button := html.Button(
			ui.ID("tune-preset-"+preset),
			ui.Class("preset"),
			ui.Text(names[preset]),
			ui.OnClick(func() {
				s.configure(func(c *config.Config) { *c = c.WithPreset(preset) })
			}),
		)
		buttons[preset] = button
		choice.Append(button)
	}

	moved := html.Span(ui.ID("tune-moved"), ui.Class("hint"))
	show := func() {
		for preset, button := range buttons {
			button.SetAttr("aria-pressed", strconv.FormatBool(preset == s.config.Preset))
		}
		moved.SetText(movedFrom(s.config))
	}
	s.fields = append(s.fields, show)
	show()

	return html.Div(
		ui.ID("tune-preset-row"),
		ui.Class("setting"),
		html.Label(ui.Text("Preset")),
		choice,
		html.Span(ui.Class("hint"), ui.Text("Sets the scrolling, the render scale, the animated pictures and the "+
			"script memory below, each of which may then be moved. The caches stay as they are.")),
		html.Span(ui.Class("hint"), ui.Text("Quality and Balanced: everything is drawn in full. The two are the same "+
			"until a value tells them apart.")),
		html.Span(ui.Class("hint"), ui.Text("Speed: scrolls are instant, windows are drawn at 0.75 and animated "+
			"pictures play once. In the pages loaded from now on, scripts get 4 ms of each frame in place of 8, and "+
			"one that runs long is asked about after 3 s in place of 5.")),
		moved,
	)
}

// movedFrom says which values are no longer as the preset set them.
func movedFrom(c config.Config) string {
	preset := c.WithPreset(c.Preset)
	var moved []string
	for _, value := range choosables() {
		if value.of(c) != value.of(preset) {
			moved = append(moved, value.label)
		}
	}
	if len(moved) == 0 {
		return ""
	}

	name := presetNames()[c.Preset]
	return "Moved since: " + strings.Join(moved, ", ") + ". Click " + name + " to set it back."
}

// choiceRow is the row of a value chosen among a few, with what it
// does and what its ends do.
func (s *Screen) choiceRow(value choosable) *ui.Node {
	field := html.Select(ui.ID(value.id))
	for _, o := range value.options {
		field.Append(html.Option(ui.Value(o.value), ui.Text(o.label)))
	}
	ui.On(field, ui.EventChange, func() {
		chosen := s.doc.Value(field)
		s.configure(func(c *config.Config) { value.set(c, chosen) })
	})

	show := func() { s.doc.SetValue(field, value.of(s.config)) }
	s.fields = append(s.fields, show)
	show()

	row := setting(value.id, value.label, value.does, field)
	row.SetAttr("id", value.id+"-row")
	row.Append(
		html.Span(ui.Class("hint"), ui.Text(value.higher)),
		html.Span(ui.Class("hint"), ui.Text(value.lower)),
	)
	return row
}
