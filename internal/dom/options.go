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
//
// The same is noted on its select. One without that goes by its markup alone, which ui does by
// itself, and is not asked: ui reads the whole list for an answer once anything of it changed.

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
		switch htmlNameOf(at) {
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
func optionsOf(list *webdom.Node) []*webdom.Node { return offeredIn(list, false, nil) }

// offeredIn adds the options that a select counts under n to options, n within an optgroup of it
// or not: selectOf, asked from above.
func offeredIn(n *webdom.Node, grouped bool, options []*webdom.Node) []*webdom.Node {
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if webdom.KindOf(c) != webdom.KindElement {
			continue
		}
		switch {
		case webdom.IsHTML(c, option):
			options = append(options, c)
		case countsNone(c) || grouped && webdom.IsHTML(c, optgroup):
		default:
			options = offeredIn(c, grouped || webdom.IsHTML(c, optgroup), options)
		}
	}

	return options
}

// options are the options of a select, for its scripts.
func (r *Runtime) options(list *webdom.Node, _ arguments) (any, error) {
	return r.found(optionsOf(list), true), nil
}

// countsNone reports whether a select counts no option within n: in one inside it, a separator or
// a datalist.
func countsNone(n *webdom.Node) bool {
	switch htmlNameOf(n) {
	case selects, "hr", "datalist":
		return true
	}

	return false
}

// htmlNameOf is the name of an element of HTML, "" for another.
func htmlNameOf(n *webdom.Node) string {
	if webdom.NamespaceOf(n) != webdom.NamespaceHTML {
		return ""
	}

	return webdom.TagName(n)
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

// leavesChosen answers whether the option o is chosen as it leaves its select, nothing for one that
// is in none. In a select that goes by its markup, one without a mark is chosen only as the first
// that may be, and with no mark on another.
func (r *Runtime) leavesChosen(o *webdom.Node, _ arguments) (any, error) {
	list := selectOf(o)
	switch {
	case list == nil:
		return nothing()
	case has(o, selectedMark) || about(list).byHand:
		return r.chosenOptions()(o), nil
	case showsAll(list) || !mayBeChosen(o) || !firstOffered(o, list):
		return false, nil
	}

	return !holdsMarked(list, false), nil
}

// firstOffered reports whether o is the first option of the select list that may be chosen by
// itself. Most are not, as one beside them says at once.
func firstOffered(o, list *webdom.Node) bool {
	for at := webdom.PreviousSibling(o); at != nil; at = webdom.PreviousSibling(at) {
		if webdom.IsHTML(at, option) && mayBeChosen(at) {
			return false
		}
	}
	if webdom.Parent(o) == list && webdom.PreviousSibling(o) == nil {
		return true
	}

	options := optionsOf(list)
	first := slices.IndexFunc(options, mayBeChosen)

	return first < 0 || slices.Index(options, o) <= first
}

// holdsMarked reports whether an option that a select counts under n has the mark: as offeredIn, but
// without a list, as it is asked for each option that leaves.
func holdsMarked(n *webdom.Node, grouped bool) bool {
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if webdom.KindOf(c) != webdom.KindElement {
			continue
		}
		group := webdom.IsHTML(c, optgroup)
		switch {
		case webdom.IsHTML(c, option):
			if has(c, selectedMark) {
				return true
			}
		case webdom.FirstChild(c) == nil || group && grouped || countsNone(c):
		case holdsMarked(c, grouped || group):
			return true
		}
	}

	return false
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
// none chosen, once changed did: the select itself, or an option or a group of it. One that goes
// by its markup has one chosen where another option could be before.
func (r *Runtime) choosesOne(list, changed *webdom.Node) {
	if showsAll(list) || changed != list && !about(list).byHand && offersBeside(list, changed) {
		return
	}
	if len(r.doc.SelectedOptions(list)) == 0 {
		r.chooses(list, nil)
	}
}

// offersBeside reports whether a select has an option that may be chosen by itself, but for
// changed and those in it.
func offersBeside(list, changed *webdom.Node) bool {
	return slices.ContainsFunc(optionsOf(list), func(o *webdom.Node) bool {
		return o != changed && webdom.Parent(o) != changed && mayBeChosen(o)
	})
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
	if list == nil || !about(list).byHand {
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

// turn has a script choose the option o, at a place of a select, besides the others where that
// takes several, or let go of it. As in Chrome, one that is so already is not chosen by hand.
func (r *Runtime) turn(o *webdom.Node, a arguments) (any, error) {
	list, at, on := selectOf(o), int(a.number(1)), a.flag(2)
	if list == nil {
		return nothing()
	}
	places := slices.Clone(r.doc.SelectedOptions(list))
	if slices.Contains(places, at) == on {
		return nothing()
	}

	r.setByHand(o)
	r.setByHand(list)
	switch {
	case !on:
		places = slices.DeleteFunc(places, func(place int) bool { return place == at })
	case has(list, "multiple"):
		places = append(places, at)
	default:
		places = []int{at}
	}
	if len(places) == 0 {
		r.chooses(list, nil)
		return nothing()
	}
	r.doc.SetSelectedOptions(list, places...)

	return nothing()
}

// choose has a script choose these options of a select alone, by their places.
func (r *Runtime) choose(list *ui.Node, a arguments) (any, error) {
	r.setByHand(list)
	r.doc.SetSelectedOptions(list, placesIn(a)...)

	return nothing()
}

// rechoose has a select choose the options it had chosen, by their places, once others came.
func (r *Runtime) rechoose(list *ui.Node, a arguments) (any, error) {
	r.setByHand(list)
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
	r.forgetByHand(list)
	var marked []*webdom.Node
	for _, o := range optionsOf(list) {
		r.forgetByHand(o)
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

func (r *Runtime) forgetByHand(n *webdom.Node) {
	if about(n).byHand {
		r.note(n, func(k *nodeRecord) { k.byHand = false })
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
		r.setByHand(list)
	}
}

// choseByHand notes that the reader changed what a select has chosen, or ticked a box.
func (r *Runtime) choseByHand(list *webdom.Node) {
	if isBox(list) {
		r.setByHand(list)
		r.othersLetGo(list)
	}
	if !webdom.IsHTML(list, selects) {
		return
	}
	r.setByHand(list)
	for _, o := range r.chosenIn(list) {
		r.setByHand(o)
	}
}
