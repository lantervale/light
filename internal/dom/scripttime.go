package dom

import (
	"slices"
	"time"

	"github.com/lantervale/ember/clock"

	"github.com/lantervale/light/pkg/script"
)

// ScriptTime is how long r's scripts have held its engine since it
// began: each call into the engine while no other holds it, from when it
// entered to when it left, the Go its scripts called included.
func (r *Runtime) ScriptTime() time.Duration { return r.scripted }

// scriptedSince adds the time since began to ScriptTime.
func (r *Runtime) scriptedSince(began time.Time) {
	r.scripted += clock.Since(began)
}

// Entry is one call into a Runtime's engine from outside it, while it
// was profiled: what light called (tick for the timers and the frame's
// callbacks, event, script…), when it began and how long it ran.
type Entry struct {
	Kind  string
	Began time.Time
	Took  time.Duration
	// Functions are the JS functions V8 sampled in it, when its
	// functions were profiled (ProfileFunctions).
	Functions script.Sampled
}

// noting is what a profiled Runtime notes of its entries: whether it
// does, those noted, and how many calls are under way, so a call within
// another is not one of its own.
type noting struct {
	on        bool
	functions bool
	entries   []Entry
	depth     int
	// engaged counts the calls into the engine under way, the outermost
	// sampled, and sample is what it sampled, for the entry it is in.
	engaged int
	sample  script.Sampled
	// sampled is whether the engine has sampled since it last stopped:
	// it logs the code it compiles until told to stop.
	sampled bool
}

// ProfileEntries has r note each entry into its engine from now on,
// until ProfileEntries(false); asked again as it is, it keeps what it
// noted.
func (r *Runtime) ProfileEntries(on bool) {
	if r.noting.on == on {
		return
	}
	r.noting.on = on
	r.noting.entries = r.noting.entries[:0]
}

// Entries hands over the entries noted since the last call.
func (r *Runtime) Entries() []Entry {
	entries := slices.Clone(r.noting.entries)
	r.noting.entries = r.noting.entries[:0]
	return entries
}

// ProfileFunctions has r sample the JS functions of each entry it notes,
// as ProfileEntries notes them, until ProfileFunctions(false).
func (r *Runtime) ProfileFunctions(on bool) { r.noting.functions = on }

// noted counts a call of kind under way, when r is profiled, and gives
// what ends it: the outermost is noted, with what was sampled in it. Not
// profiled, it does nothing.
func (r *Runtime) noted(kind string) func() {
	n := &r.noting
	if !n.on {
		return unnoted
	}
	began := clock.Now()
	n.depth++
	return func() {
		n.depth--
		if n.depth != 0 {
			return
		}
		entry := Entry{Kind: kind, Began: began, Took: clock.Since(began), Functions: n.sample}
		n.entries = append(n.entries, entry)
		n.sample = script.Sampled{}
	}
}

// unnoted is what noted gives for a call it does not note.
func unnoted() {}

// sampling runs call, a call into the engine, sampled by its profiler
// when r's functions are profiled and it is the outermost: on the side
// that holds the engine, so the profiler and the script never run apart.
// The first outermost call after its functions are no longer profiled
// has the engine stop sampling.
func (r *Runtime) sampling(call func()) {
	n := &r.noting
	sampler, can := r.ctx.(script.Sampler)
	sampled := n.on && n.functions
	if can && n.sampled && !sampled && n.engaged == 0 {
		sampler.StopSampling()
		n.sampled = false
	}
	if !sampled || n.engaged > 0 || !can {
		n.engaged++
		call()
		n.engaged--
		return
	}
	n.engaged++
	n.sampled = true
	n.sample = sampler.Sample(call)
	n.engaged--
}
