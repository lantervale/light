package dom

import (
	"slices"
	"strings"

	"github.com/lantervale/light/internal/webdom"
)

// validity is what the page's own rules said of the controls of a
// tree, the last time a selector asked: light's selectors match
// :valid, :invalid, :in-range and :out-of-range from it, since a
// control's pattern is the page's engine's to read.
type validity struct {
	invalid, valid, outOfRange, inRange map[*webdom.Node]bool
}

// validityTold takes the controls of each state, by their numbers.
func (r *Runtime) validityTold(a arguments) (any, error) {
	set := func(i int) map[*webdom.Node]bool {
		out := map[*webdom.Node]bool{}
		refs, _ := a[i].([]any)
		for _, ref := range refs {
			if number, ok := ref.(float64); ok {
				if n := r.nodes[int(number)]; n != nil {
					out[n] = true
				}
			}
		}
		return out
	}
	if len(a) < 4 {
		return nothing()
	}
	r.validity = validity{invalid: set(0), valid: set(1), outOfRange: set(2), inRange: set(3)}
	return nothing()
}

// holds reports whether an element of a set is under n.
func holds(n *webdom.Node, set map[*webdom.Node]bool) bool {
	found := false
	walk(n, func(c *webdom.Node) bool {
		found = found || set[c]
		return !found
	})
	return found
}

func has(n *webdom.Node, name string) bool {
	_, on := attribute(n, name)
	return on
}

// textInput reports whether n is an input a line of text is typed in:
// the ones readonly and placeholder are for.
func textInput(n *webdom.Node) bool {
	kind, _ := attribute(n, "type")
	return webdom.TagName(n) == input && !untyped[strings.ToLower(kind)]
}

const (
	fieldset = "fieldset"
	option   = "option"
	optgroup = "optgroup"
	checkbox = "checkbox"
	image    = "image"
	textarea = "textarea"
	radios   = "radio"
	reset    = "reset"
)

//nolint:gochecknoglobals // a constant set
var untyped = map[string]bool{
	"hidden": true, checkbox: true, radios: true, "file": true, submit: true, image: true, reset: true,
	button: true, "range": true, "color": true,
}

// disabled reports whether n is a control that is off: by its own
// attribute, by a fieldset round it that is, unless it is in that
// fieldset's first legend, or by its group for an option.
func disabled(n *webdom.Node, _ matcher) bool {
	switch webdom.TagName(n) {
	case optgroup:
		return has(n, "disabled")
	case option:
		group := webdom.Parent(n)
		grouped := group != nil && webdom.TagName(group) == optgroup
		return has(n, "disabled") || grouped && has(group, "disabled")
	case input, button, selects, textarea, fieldset:
	default:
		return false
	}
	if has(n, "disabled") {
		return true
	}
	for in, at := n, webdom.Parent(n); at != nil; in, at = at, webdom.Parent(at) {
		if webdom.TagName(at) != fieldset || !has(at, "disabled") {
			continue
		}
		if legend := firstNamed(at, "legend"); legend == nil || legend != in {
			return true
		}
	}
	return false
}

// firstNamed is the first child of n of a tag.
func firstNamed(n *webdom.Node, tag string) *webdom.Node {
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if webdom.KindOf(c) == webdom.KindElement && webdom.TagName(c) == tag {
			return c
		}
	}
	return nil
}

func enabled(n *webdom.Node, m matcher) bool {
	switch webdom.TagName(n) {
	case input, button, selects, textarea, fieldset, optgroup, option:
		return !disabled(n, m)
	}
	return false
}

// editable reports whether n is in what contenteditable makes
// editable.
func editable(n *webdom.Node) bool {
	for at := n; at != nil && webdom.KindOf(at) == webdom.KindElement; at = webdom.Parent(at) {
		if said, on := attribute(at, "contenteditable"); on {
			switch strings.ToLower(said) {
			case "", "true", "plaintext-only":
				return true
			case "false":
				return false
			}
		}
	}
	return false
}

func readWrite(n *webdom.Node, m matcher) bool {
	if textInput(n) || webdom.TagName(n) == textarea {
		return !has(n, "readonly") && !disabled(n, m)
	}
	return editable(n)
}

// formOf is the form n is in, nil for none.
func formOf(n *webdom.Node) *webdom.Node {
	for at := webdom.Parent(n); at != nil; at = webdom.Parent(at) {
		if webdom.KindOf(at) == webdom.KindElement && webdom.TagName(at) == "form" {
			return at
		}
	}
	return nil
}

// submits reports whether n is a button that sends its form.
func submits(n *webdom.Node) bool {
	kind, _ := attribute(n, "type")
	kind = strings.ToLower(kind)
	if webdom.TagName(n) == button {
		return kind != reset && kind != button
	}
	return webdom.TagName(n) == input && (kind == "submit" || kind == image)
}

// byDefault reports whether n is what its form takes when nothing
// says otherwise: its first button that sends it, a box or an option
// written as chosen.
func byDefault(n *webdom.Node, _ matcher) bool {
	switch {
	case webdom.TagName(n) == option:
		return has(n, "selected")
	case webdom.TagName(n) == input && boxed(n):
		return has(n, checked)
	case !submits(n):
		return false
	}
	form := formOf(n)
	if form == nil {
		return false
	}
	var first *webdom.Node
	walk(form, func(c *webdom.Node) bool {
		if first == nil && webdom.KindOf(c) == webdom.KindElement && submits(c) {
			first = c
		}
		return first == nil
	})
	return first == n
}

// boxed reports whether n is a checkbox or a radio button, and radio
// whether it is the second.
func boxed(n *webdom.Node) bool {
	kind, _ := attribute(n, "type")
	kind = strings.ToLower(kind)
	return webdom.TagName(n) == input && (kind == checkbox || kind == radios)
}

func radio(n *webdom.Node) bool { return inputOf(n, radios) }

// inputOf reports whether n is an input of that type.
func inputOf(n *webdom.Node, kind string) bool {
	said, _ := attribute(n, "type")

	return webdom.TagName(n) == input && strings.EqualFold(said, kind)
}

// undecided reports whether n shows neither state: a checkbox of which a
// script says so, a radio button of a group none of which is chosen, a
// progress bar that has no value.
func undecided(n *webdom.Node, m matcher) bool {
	if showsNeither(n) {
		return true
	}
	if webdom.TagName(n) == "progress" {
		return !has(n, "value")
	}
	if !radio(n) || m.checked == nil {
		return false
	}
	return !slices.ContainsFunc(radioGroup(n), m.checked)
}

// radioGroup are the radio buttons of which one is chosen, n among them:
// those of its name in its form, or in its tree out of any.
func radioGroup(n *webdom.Node) []*webdom.Node {
	name, _ := attribute(n, "name")
	if name == "" {
		return []*webdom.Node{n}
	}

	form, top := formOf(n), n
	for webdom.Parent(top) != nil {
		top = webdom.Parent(top)
	}
	if form != nil {
		top = form
	}

	group := []*webdom.Node{}
	ofIt := func(c *webdom.Node) bool {
		if webdom.KindOf(c) != webdom.KindElement || !radio(c) {
			return false
		}
		other, _ := attribute(c, "name")

		return other == name && formOf(c) == form
	}
	walk(top, func(c *webdom.Node) bool {
		if ofIt(c) {
			group = append(group, c)
		}

		return true
	})
	if top == n {
		group = append(group, n)
	}

	return group
}

// controlStates are the pseudo-classes of form controls and of what
// can be edited.
func controlStates() map[string]func(*webdom.Node, matcher) bool {
	field := func(n *webdom.Node) bool {
		tag := webdom.TagName(n)
		return tag == input || tag == selects || tag == textarea
	}
	grouped := func(n *webdom.Node) bool {
		tag := webdom.TagName(n)
		return tag == "form" || tag == fieldset
	}
	link := func(n *webdom.Node, _ matcher) bool {
		tag := webdom.TagName(n)
		return (tag == "a" || tag == "area") && has(n, "href")
	}
	return map[string]func(*webdom.Node, matcher) bool{
		"disabled": disabled, "enabled": enabled,
		"required":   func(n *webdom.Node, _ matcher) bool { return field(n) && has(n, "required") },
		"optional":   func(n *webdom.Node, _ matcher) bool { return field(n) && !has(n, "required") },
		"read-write": readWrite,
		"read-only":  func(n *webdom.Node, m matcher) bool { return !readWrite(n, m) },
		"placeholder-shown": func(n *webdom.Node, m matcher) bool {
			return (textInput(n) || webdom.TagName(n) == textarea) && has(n, "placeholder") && m.value != nil && m.value(n) == ""
		},
		"default": byDefault, "indeterminate": undecided,
		checked: func(n *webdom.Node, m matcher) bool {
			if webdom.TagName(n) == option {
				return m.chosen != nil && m.chosen(n)
			}
			return m.checked != nil && m.checked(n) && !showsNeither(n)
		},
		"valid": func(n *webdom.Node, m matcher) bool {
			return m.said.valid[n] || grouped(n) && !holds(n, m.said.invalid)
		},
		"invalid": func(n *webdom.Node, m matcher) bool {
			return m.said.invalid[n] || grouped(n) && holds(n, m.said.invalid)
		},
		"in-range":     func(n *webdom.Node, m matcher) bool { return m.said.inRange[n] },
		"out-of-range": func(n *webdom.Node, m matcher) bool { return m.said.outOfRange[n] },
		"defined": func(n *webdom.Node, _ matcher) bool {
			return !ofHTML(n) || !strings.Contains(webdom.TagName(n), "-")
		},
		"link": link, "any-link": link,
		opened: func(n *webdom.Node, m matcher) bool {
			if webdom.TagName(n) == "details" || webdom.TagName(n) == "dialog" {
				return has(n, opened)
			}
			return m.shown != nil && m.shown(n, opened)
		},
		"user-valid":   func(n *webdom.Node, m matcher) bool { return interacted(n, m) && m.said.valid[n] },
		"user-invalid": func(n *webdom.Node, m matcher) bool { return interacted(n, m) && m.said.invalid[n] },
	}
}

// interacted reports whether a person changed the control n, or sent
// its form, since it was made or last reset: then :user-valid and
// :user-invalid say what :valid and :invalid do.
func interacted(n *webdom.Node, m matcher) bool {
	return m.shown != nil && (m.shown(n, "user-valid") || m.shown(n, "user-invalid"))
}
