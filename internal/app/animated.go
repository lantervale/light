package app

import (
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// animationReaders hear what the CSS animations and transitions of
// pages did, to tell the pages' scripts.
type animationReaders struct {
	started  world.Reader[ui.AnimationStarted]
	iterated world.Reader[ui.AnimationIterated]
	ended    world.Reader[ui.AnimationEnded]
	canceled world.Reader[ui.AnimationCanceled]

	ran         world.Reader[ui.TransitionRan]
	began       world.Reader[ui.TransitionStarted]
	finished    world.Reader[ui.TransitionEnded]
	interrupted world.Reader[ui.TransitionCanceled]
}

// animationTold is an animation event as scripts hear it: the element
// it is at, its type and what it carries.
type animationTold struct {
	node *ui.Node
	kind string
	init map[string]any
}

func toldOf(node *ui.Node, kind, name string, elapsed float32) animationTold {
	init := map[string]any{
		"animationName": name,
		"elapsedTime":   float64(elapsed),
	}

	return animationTold{node: node, kind: kind, init: init}
}

func transitionTold(node *ui.Node, kind, property string, elapsed float32) animationTold {
	init := map[string]any{
		"propertyName": property,
		"elapsedTime":  float64(elapsed),
	}

	return animationTold{node: node, kind: kind, init: init}
}

// read is what the animations and transitions did since the last frame,
// in the order of the DOM's events for each.
func (r *animationReaders) read(w *world.World) []animationTold {
	var told []animationTold
	for e := range r.started.Read(w) {
		told = append(told, toldOf(e.Node, "animationstart", e.Name, e.Elapsed))
	}
	for e := range r.iterated.Read(w) {
		told = append(told, toldOf(e.Node, "animationiteration", e.Name, e.Elapsed))
	}
	for e := range r.ended.Read(w) {
		told = append(told, toldOf(e.Node, "animationend", e.Name, e.Elapsed))
	}
	for e := range r.canceled.Read(w) {
		told = append(told, toldOf(e.Node, "animationcancel", e.Name, e.Elapsed))
	}
	for e := range r.ran.Read(w) {
		told = append(told, transitionTold(e.Node, "transitionrun", e.Property, e.Elapsed))
	}
	for e := range r.began.Read(w) {
		told = append(told, transitionTold(e.Node, "transitionstart", e.Property, e.Elapsed))
	}
	for e := range r.finished.Read(w) {
		told = append(told, transitionTold(e.Node, "transitionend", e.Property, e.Elapsed))
	}
	for e := range r.interrupted.Read(w) {
		told = append(told, transitionTold(e.Node, "transitioncancel", e.Property, e.Elapsed))
	}

	return told
}

// tellAnimations tells the scripts of the shown page and its frames of
// what their CSS animations did; a runtime hears only of its own
// elements.
func (s *Screen) tellAnimations(told []animationTold) {
	session := s.session()
	page := session.pages[s.browser.Tab().Current()]
	if page == nil {
		return
	}
	for _, live := range s.scripted(session.frames[page]) {
		if live.rt.Closed() {
			continue
		}
		for _, t := range told {
			live.rt.Fire(t.node, t.kind, t.init)
		}
	}
}
