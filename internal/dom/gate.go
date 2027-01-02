package dom

import (
	"bytes"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/lantervale/light/pkg/script"
)

// proven is whether the hand-over between the frame and the script's
// side is proven as it is used: under test, where a call on the wrong
// goroutine panics.
var proven = testing.Testing() //nolint:gochecknoglobals // set once, for the tests of every package that runs scripts

// goroutine is the number of the goroutine that runs.
func goroutine() uint64 {
	var stack [64]byte
	fields := bytes.Fields(stack[:runtime.Stack(stack[:], false)])
	if len(fields) < 2 {
		return 0
	}
	id, _ := strconv.ParseUint(string(fields[1]), 10, 64)
	return id
}

// onScript checks that what enters the engine runs on the script's
// side.
func (r *Runtime) onScript() {
	if proven && goroutine() == r.asking.frame {
		panic("light: the engine of a page is entered from the frame while its script runs")
	}
}

// offScript checks that what the browser answers runs on the frame.
func (r *Runtime) offScript() {
	if p := &r.asking; proven && (p.script || p.entered && goroutine() != p.frame) {
		panic("light: the browser answers a script off the frame's goroutine")
	}
}

// gate is the engine of a Runtime as the Runtime uses it: every call
// that enters it goes through, so none does while a script waits for
// an answer, and all do on the script's side.
type gate struct {
	r       *Runtime
	ctx     script.Context
	modules map[script.Module]*gatedModule
}

// engine makes the Runtime's engine behind its gate.
func (r *Runtime) engine(o script.Options) (script.Context, error) {
	g := &gate{r: r, modules: map[script.Module]*gatedModule{}}
	if answer := o.Import; answer != nil {
		o.Import = func(from string, what script.Import, done func(script.Module, error)) {
			r.inGo(func() { answer(from, what, func(m script.Module, err error) { done(bare(m), err) }) })
		}
	}
	if resolve := o.Resolve; resolve != nil {
		o.Resolve = func(from, specifier string) (string, error) {
			var address string
			var err error
			r.inGo(func() { address, err = resolve(from, specifier) })
			return address, err
		}
	}
	if rejected := o.Rejected; rejected != nil {
		o.Rejected = func(e *script.Error) { r.inGo(func() { rejected(e) }) }
	}
	var ctx script.Context
	err := ErrAsking
	r.through(func() { r.inEngine(func() { ctx, err = script.New(o) }) })
	if err != nil {
		return nil, err
	}
	g.ctx = ctx
	return g, nil
}

// runs runs touch, which runs a script, where one may run: not from
// outside an entry while a document of the tab waits for an answer,
// but for light's own script, which gives a new page its globals.
func (g *gate) runs(touch func()) bool {
	if p := &g.r.asking; g.r.entry != nil && !p.script && !p.entered && g.r.withheld() {
		if proven {
			panic("light: a script of a page is run while a document of its tab waits for an answer")
		}
		return false
	}
	return g.r.through(touch)
}

func (g *gate) Bind(name string, fn script.Func) error {
	err := ErrAsking
	called := func(args []any) (any, error) {
		var value any
		var failed error
		g.r.inGo(func() { value, failed = fn(args) })
		return value, failed
	}
	g.r.through(func() { g.r.inEngine(func() { err = g.ctx.Bind(name, called) }) })
	return err
}

func (g *gate) Run(source, origin string) (any, error) {
	var value any
	err := ErrAsking
	g.runs(func() { g.r.inEngine(func() { value, err = g.ctx.Run(source, origin) }) })
	if fn, kept := value.(script.Function); kept {
		value = &gatedFunction{g: g, fn: fn}
	}
	return value, err
}

func (g *gate) Module(source, address string) (script.Module, error) {
	var m script.Module
	err := ErrAsking
	g.r.through(func() { g.r.inEngine(func() { m, err = g.ctx.Module(source, address) }) })
	return g.module(m), err
}

func (g *gate) JSON(text, address string) (script.Module, error) {
	var m script.Module
	err := ErrAsking
	g.r.through(func() { g.r.inEngine(func() { m, err = g.ctx.JSON(text, address) }) })
	return g.module(m), err
}

// Interrupt stops the script that runs, from any goroutine.
func (g *gate) Interrupt() { g.ctx.Interrupt() }

func (g *gate) Unbounded(do func()) { g.ctx.Unbounded(do) }

func (g *gate) Forbid(text, wasm string) {
	g.r.through(func() { g.r.inEngine(func() { g.ctx.Forbid(text, wasm) }) })
}

func (g *gate) Compile(param, body string) (script.Function, error) {
	var fn script.Function
	err := ErrAsking
	g.r.through(func() { g.r.inEngine(func() { fn, err = g.ctx.Compile(param, body) }) })

	return fn, err
}

func (g *gate) Line(source string, told script.Function, args ...any) (any, error) {
	if gated, is := told.(*gatedFunction); is {
		told = gated.fn
	}
	var value any
	err := ErrAsking
	g.runs(func() { g.r.inEngine(func() { value, err = g.ctx.Line(source, told, args...) }) })

	return value, err
}

func (g *gate) Allowed(limit time.Duration, do func()) { g.ctx.Allowed(limit, do) }

func (g *gate) Collect() {
	g.r.through(func() { g.r.inEngine(g.ctx.Collect) })
}

func (g *gate) Outside(bytes int64) {
	g.r.through(func() { g.r.inEngine(func() { g.ctx.Outside(bytes) }) })
}

func (g *gate) Promises() {
	g.r.through(func() { g.r.inEngine(g.ctx.Promises) })
}

func (g *gate) Tells(tell script.Function) {
	if gated, is := tell.(*gatedFunction); is {
		tell = gated.fn
	}

	g.r.through(func() { g.r.inEngine(func() { g.ctx.Tells(tell) }) })
}

func (g *gate) Pause() func() {
	if !g.r.asking.script {
		return func() {}
	}
	return g.ctx.Pause()
}

func (g *gate) Close() {
	g.r.unanswered()
	g.r.through(g.ctx.Close)
}

// module is m behind the gate, the same for the same module.
func (g *gate) module(m script.Module) script.Module {
	if m == nil {
		return nil
	}
	if g.modules[m] == nil {
		g.modules[m] = &gatedModule{g: g, m: m}
	}
	return g.modules[m]
}

// bare is the engine's own module of one behind a gate.
func bare(m script.Module) script.Module {
	if gated, is := m.(*gatedModule); is {
		return gated.m
	}
	return m
}

type gatedFunction struct {
	g  *gate
	fn script.Function
}

func (f *gatedFunction) Call(args ...any) (any, error) {
	for i, arg := range args {
		if gated, is := arg.(*gatedFunction); is {
			args[i] = gated.fn
		}
	}
	var value any
	err := ErrAsking
	call := func() { value, err = f.fn.Call(args...) }
	f.g.runs(func() { f.g.r.inEngine(func() { f.g.r.sampling(call) }) })
	if fn, kept := value.(script.Function); kept {
		value = &gatedFunction{g: f.g, fn: fn}
	}
	return value, err
}

// Release lets the function go, once the answer came if the page's
// scripts wait for one, or once the script that runs on ended.
func (f *gatedFunction) Release() {
	if p := &f.g.r.asking; !p.script && (p.parked || p.late && !p.answering) {
		p.queued = append(p.queued, f.fn.Release)
		return
	}
	f.g.r.through(f.fn.Release)
}

type gatedModule struct {
	g *gate
	m script.Module
}

func (m *gatedModule) Imports() []script.Import { return m.m.Imports() }

func (m *gatedModule) Link(resolve func(from script.Module, what script.Import) (script.Module, error)) error {
	err := ErrAsking
	m.g.r.through(func() {
		m.g.r.inEngine(func() {
			err = m.m.Link(func(from script.Module, what script.Import) (script.Module, error) {
				var to script.Module
				var failed error
				m.g.r.inGo(func() { to, failed = resolve(m.g.module(from), what) })
				return bare(to), failed
			})
		})
	})
	return err
}

func (m *gatedModule) Run(done func(error)) {
	ended := func(err error) { m.g.r.inGo(func() { done(err) }) }
	if !m.g.runs(func() { m.g.r.inEngine(func() { m.m.Run(ended) }) }) {
		done(ErrAsking)
	}
}

// Sample runs do sampled by the engine's profiler, when the engine
// samples; do runs alone otherwise.
func (g *gate) Sample(do func()) script.Sampled {
	sampler, ok := g.ctx.(script.Sampler)
	if !ok {
		do()
		return script.Sampled{}
	}
	return sampler.Sample(do)
}

// StopSampling has the engine stop sampling, when it samples.
func (g *gate) StopSampling() {
	if sampler, ok := g.ctx.(script.Sampler); ok {
		sampler.StopSampling()
	}
}
