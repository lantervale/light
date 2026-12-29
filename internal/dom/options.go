package dom

import (
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// ui keeps which options of a select are chosen, and goes by their selected attributes. A browser
// does so too, but for an option that a script or the reader chose, or let go of: that one keeps
// what it was given, whatever becomes of its attribute, until its form is reset (nodeRecord.byHand).

const (
	// selectedMark is the attribute by which markup chooses an option, and disabledMark the one
	// that keeps one from being chosen by itself.
	selectedMark = "selected"
	disabledMark = "disabled"
)

// selectOf is the select that counts the option o among its own, nil for none: not from within
// another option, a separator, a datalist or an optgroup inside another.
func selectOf(o *webdom.Node) *webdom.Node {
	grouped := false
	for at := webdom.Parent(o); at != nil; at = webdom.Parent(at) {
		if !webdom.IsHTML(at, webdom.TagName(at)) {
			continue
		}
		switch webdom.TagName(at) {
		case selects:
			return at
		case option, "hr", "datalist":
			return nil
		case optgroup:
			if grouped {
				return nil
			}
			grouped = true
		}
	}

	return nil
}

// optionsOf are the options of a select in their order, whose places ui goes by.
func optionsOf(list *webdom.Node) []*webdom.Node {
	var options []*webdom.Node
	walk(list, func(n *webdom.Node) bool {
		if webdom.IsHTML(n, option) && selectOf(n) == list {
			options = append(options, n)
		}

		return true
	})

	return options
}

// showsAll reports whether a select is a list, which may have none chosen: one that opens its
// list has its first option then that may be chosen.
func showsAll(list *webdom.Node) bool {
	rows, _ := attribute(list, "size")
	count, _ := strconv.Atoi(strings.TrimSpace(rows))

	return has(list, "multiple") || count > 1
}

// chosen are the options a select has chosen, by their places: of a list each, else the one.
func (r *Runtime) chosen(n *ui.Node, _ arguments) (any, error) {
	chosen := r.doc.SelectedOptions(n)
	if chosen == nil {
		return []int{}, nil
	}

	return chosen, nil
}

// chosenOptions answers whether an option is chosen, asking each select once: the answers hold
// while nothing changes.
func (r *Runtime) chosenOptions() func(option *webdom.Node) bool {
	asked := map[*webdom.Node][]*webdom.Node{}

	return func(o *webdom.Node) bool {
		list := selectOf(o)
		if list == nil {
			return has(o, selectedMark)
		}

		chosen, known := asked[list]
		if !known {
			chosen = r.chosenIn(list)
			asked[list] = chosen
		}

		return slices.Contains(chosen, o)
	}
}

func (r *Runtime) chosenIn(list *webdom.Node) []*webdom.Node {
	options := optionsOf(list)
	var chosen []*webdom.Node
	for _, at := range r.doc.SelectedOptions(list) {
		if at < len(options) {
			chosen = append(chosen, options[at])
		}
	}

	return chosen
}

func (r *Runtime) isChosen(o *webdom.Node, _ arguments) (any, error) {
	return r.chosenOptions()(o), nil
}

// chooses has a select choose these options alone, and with none its first that may be chosen,
// where it always has one.
func (r *Runtime) chooses(list *webdom.Node, chosen []*webdom.Node) {
	options := optionsOf(list)
	var places []int
	for at, o := range options {
		if slices.Contains(chosen, o) {
			places = append(places, at)
		}
	}
	if len(places) == 0 && !showsAll(list) {
		if first := slices.IndexFunc(options, mayBeChosen); first >= 0 {
			places = append(places, first)
		}
	}

	r.doc.SetSelectedOptions(list, places...)
}

// listAsked is the select that a change of the attribute name of n may leave without a choice, or
// give one to choose: nil for none.
func listAsked(n *webdom.Node, name string) *webdom.Node {
	switch {
	case (name == "size" || name == "multiple") && webdom.IsHTML(n, selects):
		return n
	case name == disabledMark && webdom.IsHTML(n, option):
		return selectOf(n)
	case name == disabledMark && webdom.IsHTML(n, optgroup):
		for at := webdom.Parent(n); at != nil; at = webdom.Parent(at) {
			if webdom.IsHTML(at, selects) {
				return at
			}
		}
	}

	return nil
}

// choosesOne has a select that is no list, or no longer one, choose its first option where it has
// none chosen.
func (r *Runtime) choosesOne(list *webdom.Node) {
	if !showsAll(list) && len(r.doc.SelectedOptions(list)) == 0 {
		r.chooses(list, nil)
	}
}

func mayBeChosen(o *webdom.Node) bool {
	group := webdom.Parent(o)

	if webdom.IsHTML(group, optgroup) && has(group, disabledMark) {
		return false
	}

	return !has(o, disabledMark)
}

// marking is asked before the selected attribute of the option o changes, and answers what has
// its select choose as a browser does then.
func (r *Runtime) marking(o *webdom.Node) func() {
	list := selectOf(o)
	if list == nil {
		return func() {}
	}

	was, chosen := has(o, selectedMark), r.chosenIn(list)

	return func() {
		marked := has(o, selectedMark)
		if marked == was {
			return
		}
		switch {
		case about(o).byHand:
		case !marked:
			chosen = slices.DeleteFunc(chosen, func(n *webdom.Node) bool { return n == o })
		case has(list, "multiple"):
			chosen = append(chosen, o)
		default:
			chosen = []*webdom.Node{o}
		}

		r.chooses(list, chosen)
	}
}

// turn has a script choose the option at a place, besides the others where the select takes
// several, or let go of it. As in Chrome, one that is so already is not chosen by hand.
func (r *Runtime) turn(list *ui.Node, a arguments) (any, error) {
	at, on := int(a.number(1)), a.flag(2)
	options := optionsOf(list)
	if at < 0 || at >= len(options) {
		return nothing()
	}

	o, chosen := options[at], r.chosenIn(list)
	if slices.Contains(chosen, o) == on {
		return nothing()
	}

	r.setByHand(o)
	switch {
	case !on:
		chosen = slices.DeleteFunc(chosen, func(n *webdom.Node) bool { return n == o })
	case has(list, "multiple"):
		chosen = append(chosen, o)
	default:
		chosen = []*webdom.Node{o}
	}
	r.chooses(list, chosen)

	return nothing()
}

// choose has a script choose these options of a select alone, by their places.
func (r *Runtime) choose(list *ui.Node, a arguments) (any, error) {
	places := placesIn(a)
	for at, o := range optionsOf(list) {
		if slices.Contains(places, at) {
			r.setByHand(o)
		}
	}
	r.doc.SetSelectedOptions(list, places...)

	return nothing()
}

// rechoose has a select choose the options it had chosen, by their places, once others came.
func (r *Runtime) rechoose(list *ui.Node, a arguments) (any, error) {
	options := optionsOf(list)
	var chosen []*webdom.Node
	for _, at := range placesIn(a) {
		if at < len(options) {
			chosen = append(chosen, options[at])
		}
	}
	r.chooses(list, chosen)

	return nothing()
}

func placesIn(a arguments) []int {
	places := make([]int, 0, len(a)-1)
	for i := 1; i < len(a); i++ {
		places = append(places, int(a.number(i)))
	}

	return places
}

// resetChoice has a select choose what its markup chooses, as its form is reset.
func (r *Runtime) resetChoice(list *ui.Node, _ arguments) (any, error) {
	var marked []*webdom.Node
	for _, o := range optionsOf(list) {
		if about(o).byHand {
			r.note(o, func(k *nodeRecord) { k.byHand = false })
		}
		if has(o, selectedMark) {
			marked = append(marked, o)
		}
	}
	if len(marked) > 0 && !has(list, "multiple") {
		marked = marked[len(marked)-1:]
	}
	r.chooses(list, marked)

	return nothing()
}

// byHand answers whether an option was chosen or let go of by hand, and notes that it was where
// a script says so of one that is in no select.
func (r *Runtime) byHand(o *webdom.Node, a arguments) (any, error) {
	if a.flag(1) {
		r.setByHand(o)
	}

	return about(o).byHand, nil
}

func (r *Runtime) setByHand(o *webdom.Node) {
	if !about(o).byHand {
		r.note(o, func(k *nodeRecord) { k.byHand = true })
	}
}

// pickedByHand notes that the reader clicked n, where it is an option of a list, chosen before or
// not.
func (r *Runtime) pickedByHand(n *webdom.Node) {
	if !webdom.IsHTML(n, option) {
		return
	}
	if list := selectOf(n); list != nil && showsAll(list) {
		r.setByHand(n)
	}
}

// choseByHand notes that the reader changed what a select has chosen.
func (r *Runtime) choseByHand(list *webdom.Node) {
	if !webdom.IsHTML(list, selects) {
		return
	}
	for _, o := range r.chosenIn(list) {
		r.setByHand(o)
	}
}
