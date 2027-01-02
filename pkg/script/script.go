// Package script is the boundary to the engine that runs a page's
// scripts: a Context runs sources and calls the functions they gave
// back, and scripts call the Go functions bound into it. Values cross as
// plain Go ones; nothing of the engine shows through, and a build
// without one (engine_none.go) has no Context at all.
package script

import (
	"errors"
	"fmt"
	"time"
)

var (
	// ErrUnavailable is why New gives nothing in a build without an
	// engine.
	ErrUnavailable = errors.New("this build of light has no JavaScript engine")
	// ErrInterrupted is how a script that ran over its budget ended.
	ErrInterrupted = errors.New("the script ran too long and was stopped")
	// ErrOutOfMemory is how a script that outgrew its memory ended.
	ErrOutOfMemory = errors.New("the script used too much memory and was stopped")
	// ErrClosed is what a closed Context answers.
	ErrClosed = errors.New("the script's context is closed")
	// ErrNotKin is why no Context is made beside another: the two are
	// not of the same kin.
	ErrNotKin = errors.New("a context shares an engine only with its kin")
)

// Func is a Go function scripts call. Its arguments and its result are
// plain values: nil for null and undefined, bool, float64, string,
// []any and map[string]any. A SharedArrayBuffer comes as []byte, the
// script's own memory, to read and to write until the function returns:
// how bytes cross either way. An error is thrown to the script.
type Func func(args []any) (any, error)

// Function is a function of a script, kept to be called later.
type Function interface {
	// Call calls it with plain values and gives its result as Run does.
	Call(args ...any) (any, error)
	// Release lets the engine forget it.
	Release()
}

// Context is one page's scripts: their globals, and what they kept.
// Only one goroutine uses it at a time.
type Context interface {
	// Bind makes fn a global function of that name.
	Bind(name string, fn Func) error
	// Run runs source as a classic script that origin names in errors,
	// then the tasks it queued. Its value comes back as a plain one, a
	// function as a Function.
	Run(source, origin string) (any, error)
	// Module reads source as a module that address names in errors and
	// in its import.meta.url; nothing of it runs yet. JSON is the module
	// whose default export is what a JSON text says.
	Module(source, address string) (Module, error)
	JSON(text, address string) (Module, error)
	// Forbid has the scripts turn no text into code, by eval and its like, and
	// compile no WebAssembly, each where its error's message is not "". What Run
	// and Module are given is not held.
	Forbid(text, wasm string)
	// Compile is the function of one parameter that body is the text of, as new
	// Function makes it, whatever Forbid said and whatever the scripts put in the
	// place of the engine's own.
	Compile(param, body string) (Function, error)
	// Line runs source as eval does, so, and hands its value to told, as it is,
	// after args, for what told gives. An eval within source is held.
	Line(source string, told Function, args ...any) (any, error)
	// Interrupt stops the script that is running, from any goroutine.
	Interrupt()
	// Pause stops the clock of the script that is running, from a
	// function it called: the time until resume is called is none of
	// its budget.
	Pause() (resume func())
	// Unbounded runs do, whose runs and calls have no budget: for what
	// the host runs of its own, which is none of the page's time.
	Unbounded(do func())
	// Allowed runs do, whose runs and calls each stop at that limit, in the place of
	// the budget and without asking Late: for work of the host's that calls what a
	// page may have replaced.
	Allowed(limit time.Duration, do func())
	// Promises runs what promises left to do, from a function that the outermost run or
	// call asked for: a browser does so after each callback, and the engine by itself
	// only as that run ends. Asked from further in, where a script waits below, it does
	// nothing.
	Promises()
	// Tells has tell, a function of a script's, called with "stopped" once a run was stopped,
	// as no finally of that run is run then, and told of the promises rejected with
	// nobody to handle them, in the place of Rejected: once the script that left one so has
	// returned, or at Promises, it is called with "rejected", the promise, its reason, and the
	// message and the stack that Rejected would have, and with "handled" and the promise where one it
	// was told of is handled after all.
	Tells(tell Function)
	// Outside tells the engine how many bytes of the host's memory stay for the objects of
	// its scripts, all in all: it collects them in time for that, too.
	Outside(bytes int64)
	// Collect has the engine free all that its scripts hold no more, at once: it takes longer
	// the more they hold, a tenth of a second for a large page.
	Collect()
	// Close frees the context; it is safe to call twice.
	Close()
}

// Sampler is a Context that can sample the JS functions a call runs.
// Sample runs do with the engine's CPU profiler on, and gives what it
// saw: the functions, from the outermost, each with the samples taken in
// it. The engine samples about once a millisecond, so a short call may
// give none.
//
// From the first Sample on, the engine logs the code it compiles, so
// each Sample starts at once, however much code the page has; StopSampling
// ends that, and a later Sample begins it again.
type Sampler interface {
	Sample(do func()) Sampled
	StopSampling()
}

// Sampled is a function the profiler saw running: its name, the source
// and line it is at, the samples taken in it alone and when each was
// taken, from when Sample began, and the functions it called.
type Sampled struct {
	Name, Source string
	Line, Hits   int
	At           []time.Duration
	Children     []Sampled
}

// Import is one module another asks for: its specifier as written, and
// the type its attributes name, "" for a script.
type Import struct {
	Specifier, Type string
}

// Module is a module of a page: read, linked to those it imports, then
// run, once.
type Module interface {
	// Imports are the modules it imports by name, in its order.
	Imports() []Import
	// Link binds it to the modules it imports and those to theirs, each
	// asked of resolve by the module that names it. A module already
	// linked is left as it is.
	Link(resolve func(from Module, what Import) (Module, error)) error
	// Run runs the modules it imports, then it, each once in the life
	// of the Context. done is told how it ended, an Error for what it
	// threw: before Run returns, or when what it awaits at its top
	// level has come.
	Run(done func(error))
}

// Options are a Context's limits and who hears of its failures.
type Options struct {
	// Budget is how long one Run or Call may take, DefaultBudget when 0.
	Budget time.Duration
	// Memory is the heap a context may grow to in bytes, DefaultMemory
	// when 0.
	Memory uint64
	// Late, when set, has a Run or a Call that outlasts Budget go on
	// instead of being stopped: it is told how long the run has taken,
	// the time it was paused left out, and says how long from now to
	// tell again, 0 for never. It is called from a goroutine of the
	// Context's own while the script runs, so it must not wait, nor
	// call the Context but to Interrupt it, which stops the run.
	Late func(ran time.Duration) (again time.Duration)
	// Rejected is told each promise rejected with nobody to handle it,
	// once the script that left it so has returned.
	Rejected func(*Error)
	// Import is asked for the module an import() names, from the
	// script or the module at the address from: done is given it once
	// it ran, or why there is none, an Error whose Message begins with
	// the name of its kind ("TypeError: …"). Without it an import() is
	// rejected.
	Import func(from string, what Import, done func(Module, error))
	// Resolve is the address import.meta.resolve gives for a specifier
	// in the module at from; without it a module has no such function.
	Resolve func(from, specifier string) (string, error)
	// Beside is a Context whose engine the new one shares: the two then
	// hold each other's objects, though each has its own globals, and
	// one budget and one memory are theirs both. Kin names who may: a
	// Context is made beside another only when both name the same kin,
	// and one that names none shares its engine with nobody.
	Beside Context
	Kin    string
}

const (
	// DefaultBudget is how long a script runs before it is stopped.
	DefaultBudget = 2 * time.Second
	// DefaultMemory is the heap of a context.
	DefaultMemory = 512 << 20
)

// Error is an exception no script caught.
type Error struct {
	Message string
	// Source is the origin of the script it was thrown in, and Line and
	// Column where, from 1; 0 when the engine does not say.
	Source       string
	Line, Column int
	Stack        string
}

func (e *Error) Error() string {
	if e.Source == "" {
		return e.Message
	}
	return fmt.Sprintf("%s (%s:%d)", e.Message, e.Source, e.Line)
}
