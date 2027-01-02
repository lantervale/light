//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	v8 "github.com/lantervale/v8go-tommie"
)

// Engine names the engine of this build.
func Engine() string { return "V8 " + strings.TrimSuffix(v8.Version(), "-v8go") }

// Available reports whether this build runs scripts.
func Available() bool { return true }

// live counts the engines made and not yet closed, and contexts the
// Contexts: more than the engines when some share one.
//
//nolint:gochecknoglobals // counts of the process's engines, for its tests and its tools
var live, contexts atomic.Int64

// Live is how many engines are open: one for each Context but those
// made beside another.
func Live() int { return int(live.Load()) }

// Contexts is how many Contexts are open.
func Contexts() int { return int(contexts.Load()) }

// initialHeap is the heap a context starts with.
const initialHeap = 8 << 20

// errorsSource makes an Error of a message, of the kind named when it
// is one of the engine's.
const errorsSource = `(({ TypeError, SyntaxError, RangeError, ReferenceError }) => (message, kind) =>
	new ({ TypeError, SyntaxError, RangeError, ReferenceError }[kind] || Error)(message))(globalThis)`

// isolate is a V8 isolate and what is its own, whichever of its
// contexts runs: one script runs in it at a time, under one budget.
type isolate struct {
	iso *v8.Isolate
	// kin is who shares it, and contexts those that do.
	kin      string
	contexts map[*v8.Context]*context
	// depth counts the runs and calls in progress: the budget is the
	// outermost's.
	depth int
	// watchdog stops the outermost run once its budget is spent, at
	// due (Pause). armed numbers the outermost runs, and running says
	// one is under way, under watch: a watchdog that fires as its run
	// ends, and reaches the clock once it has, is that run's and acts on
	// no other (#186).
	watchdog *time.Timer
	due      time.Time
	armed    uint64
	running  bool
	// late is told of a run that outlasts its budget in place of
	// stopping it (Options.Late), ran how long it was told the run has
	// taken, wait how long the watchdog was last set for, and paused
	// whether the run's clock is stopped: all under watch.
	late      func(time.Duration) time.Duration
	ran, wait time.Duration
	paused    bool
	// outside is how much memory of the host's V8 was told of (Outside).
	outside int64
	// watch guards expired, which the watchdog sets as it interrupts,
	// and gone, set once the isolate is disposed of.
	watch         sync.Mutex
	expired, gone bool
	stopped       atomic.Bool
	// profiler samples the calls Sample asks for, made the first time
	// and kept until StopSampling, and sampling is set while it does.
	profiler *v8.CPUProfiler
	sampling bool
}

// context is a V8 context in an isolate of its own, or in that of its
// kin: a page shares nothing with another but with those, and closing
// the last of an isolate frees all of it.
type context struct {
	opts Options
	*isolate
	ctx *v8.Context
	// allowed is the limit in the budget's place while Allowed runs, else 0.
	allowed time.Duration
	// closed is set as the context closes, for Interrupt.
	closed atomic.Bool
	// fence stands between the scripts of a context that has kin and
	// the functions light gives it, and shut closes it (fenceSource).
	fence, shut *v8.Function
	// rejected are the promises rejected with no handler since the
	// outermost run began.
	rejected []rejection
	// tell is the script's function told of them (Tells) in the place of
	// Options.Rejected, and heeded those handled once it was.
	tell   *function
	heeded []*v8.Promise
	// answered is what the last bound function gave back, the engine's
	// own by the time of the next call.
	answered *v8.Value
	// errors makes an Error of a message, of the kind named.
	errors *v8.Function
	// own are the engine's own Function and eval (takeOwn).
	own [owns]*v8.Function
	// yes and no are true and false, made once.
	yes, no *v8.Value
	modules
}

// forget releases the last answer of a bound function.
func (c *context) forget() {
	if a := c.answered; a != nil && a != v8.Null(c.iso) && a != v8.Undefined(c.iso) && a != c.yes && a != c.no {
		c.answered.Release()
	}
	c.answered = nil
}

type rejection struct {
	promise *v8.Promise
	reason  *v8.Value
	err     *Error
}

// release lets go of what the engine keeps for r.
func (r rejection) release() {
	r.promise.Release()
	if r.reason != nil {
		r.reason.Release()
	}
}

// New makes a Context with nothing bound.
func New(opts Options) (Context, error) {
	shared, err := opts.isolate()
	if err != nil {
		return nil, err
	}
	c := &context{opts: opts, isolate: shared, ctx: v8.NewContext(shared.iso)}
	shared.contexts[c.ctx] = c
	contexts.Add(1)
	made, err := c.ctx.RunScript(errorsSource, "light:error")
	if err != nil {
		c.Close()
		return nil, err
	}
	c.errors, err = made.AsFunction()
	if err == nil {
		err = c.fencing()
	}
	if err == nil {
		err = c.importing()
	}
	if err == nil {
		err = c.takeOwn()
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// fenceSource makes the fence of a context that has kin. What a
// context holds outlives it in the scripts of its kin, and a function
// of light's that is called once its context closed takes the process
// down; so the scripts never hold such a function, only one that calls
// it until the context closes, and throws from then on.
const fenceSource = `(() => {
	let gone = false;
	return [(fn) => function (...args) {
		if (gone) throw new Error("light: the document this was of is gone");
		return fn.apply(this, args);
	}, () => { gone = true; }];
})()`

// fencing makes the fence of a context that has kin.
func (c *context) fencing() error {
	if c.opts.Kin == "" {
		return nil
	}
	made, err := c.ctx.RunScript(fenceSource, "light:fence")
	if err != nil {
		return err
	}
	defer made.Release()
	pair, err := made.AsObject()
	if err != nil {
		return err
	}
	for i, kept := range []**v8.Function{&c.fence, &c.shut} {
		part, failed := pair.GetIdx(uint32(i))
		if failed != nil {
			return failed
		}
		if *kept, failed = part.AsFunction(); failed != nil {
			return failed
		}
	}
	return nil
}

// fenced is a function of light's as the scripts of the context hold
// it: behind the fence, where the context has one.
func (c *context) fenced(fn *v8.Function) (v8.Valuer, error) {
	if c.fence == nil {
		return fn, nil
	}
	return c.fence.Call(v8.Undefined(c.iso), fn)
}

// isolate is the isolate of a new Context: that of the one it is made
// beside, when they are kin, else a new one.
func (o Options) isolate() (*isolate, error) {
	if o.Beside != nil {
		beside, is := o.Beside.(*context)
		switch {
		case !is || o.Kin == "" || beside.kin != o.Kin:
			return nil, ErrNotKin
		case beside.ctx == nil:
			return nil, ErrClosed
		}
		return beside.isolate, nil
	}
	shared := &isolate{kin: o.Kin, contexts: map[*v8.Context]*context{},
		iso: v8.NewIsolate(v8.WithResourceConstraints(initialHeap, o.memory()), v8.WithExceptionMessages())}
	live.Add(1)
	shared.iso.SetPromiseRejectedCallback(func(m v8.PromiseRejectMessage) {
		if of := shared.contexts[m.Context]; of != nil {
			of.promiseRejected(m)
		}
	})
	return shared, nil
}

// exception is err as an Error of the page's own realm, which a script
// catches as it does any other.
func (c *context) exception(err error) error {
	message, failed := v8.NewValue(c.iso, err.Error())
	if failed != nil {
		return err
	}
	defer message.Release()
	thrown, failed := c.errors.Call(v8.Undefined(c.iso), message)
	if failed != nil {
		return err
	}
	c.forget()
	c.answered = thrown
	return &v8.Exception{Value: thrown}
}

func (c *context) Bind(name string, fn Func) error {
	if c.ctx == nil {
		return ErrClosed
	}
	general := func(info *v8.FunctionCallbackInfo) (*v8.Value, error) {
		defer info.Release()
		c.forget()
		args := make([]any, len(info.Args()))
		for i, arg := range info.Args() {
			// A string and a number, what light's own calls give, are
			// asked first: each test is a call into the engine.
			switch {
			case arg.IsString():
				args[i] = arg.String()
			case arg.IsNumber():
				args[i] = arg.Number()
			case arg.IsFunction():
			case arg.IsSharedArrayBuffer():
				if shared, release, failed := arg.SharedArrayBufferGetContents(); failed == nil {
					args[i] = shared
					defer release()
				}
			default:
				args[i] = c.plain(arg)
			}
		}
		return c.answer(fn(args))
	}
	plain := func(_ *v8.Context, args []any) (any, error) {
		c.forget()
		answer, err := fn(args)
		if err != nil {
			return nil, c.exception(err)
		}

		return c.plainAnswer(answer)
	}
	made := v8.NewPlainFunctionTemplate(c.iso, plain, general).GetFunction(c.ctx)
	bound, err := c.fenced(made)
	if err != nil {
		return err
	}
	return c.ctx.Global().Set(name, bound)
}

// plainAnswer is what a bound function gave back, as the engine takes it
// without a call into it: what is neither a plain value nor a function
// goes as JSON.
func (c *context) plainAnswer(answer any) (any, error) {
	switch a := answer.(type) {
	case nil, bool, string, float64, int:
		return a, nil
	case int32, int64, uint32, uint64:
		return c.answer(a, nil)
	case float32:
		return float64(a), nil
	case *function:
		return a.fn.Value, nil
	}
	text, err := json.Marshal(answer)
	if err != nil {
		return nil, err
	}

	return v8.JSON(text), nil
}

// answer is what a bound function gave back, as the engine's.
func (c *context) answer(result any, err error) (*v8.Value, error) {
	if err != nil {
		return nil, c.exception(err)
	}
	value, err := c.value(result)
	c.answered = value
	return value, err
}

func (c *context) Run(source, origin string) (any, error) {
	if c.ctx == nil {
		return nil, ErrClosed
	}
	source = c.calls(source, origin)
	return c.guarded(func() (*v8.Value, error) { return c.ctx.RunScript(source, origin) })
}

func (c *context) Forbid(text, wasm string) {
	c.ctx.SetCodeGenerationErrors(text, wasm)
	c.ctx.AllowCodeGenerationFromStrings(text == "")
	c.ctx.AllowWasmCodeGeneration(wasm == "")
}

// own is one of the two functions of the engine's that turn a text into code:
// what coded calls is named by it, and so is never a value of the page's.
type own int

const (
	ownFunction own = iota
	ownEval
	owns
)

// takeOwn takes both, before a script of the page's may put another in their
// place.
func (c *context) takeOwn() error {
	for which, name := range [owns]string{ownFunction: "Function", ownEval: "eval"} {
		value, err := c.ctx.RunScript(name, "light:own")
		if err != nil {
			return err
		}
		if c.own[which], err = value.AsFunction(); err != nil {
			return err
		}
	}

	return nil
}

// coded calls one of the engine's own with texts of Go's, and so turns one text
// into code whatever Forbid said. The engine lets one text through, and then no
// other.
//
// That text is this one, for nothing of the page's can run before it: the texts
// are strings of the engine's before the call, so none has a toString or a getter
// of the page's; the call is made from Go, and nothing in it is looked up by a
// name; and Function and eval ask for the text before they run anything. What the
// call did not use is gone before its error is read, whose toString may be the
// page's, and before a microtask runs: the engine's side of the call sees to that
// (CallGeneratingCode).
func (c *context) coded(which own, texts ...string) (*v8.Value, error) {
	strings := [2]any{}
	for i, text := range texts {
		strings[i] = text
	}
	values, given, err := c.arguments(strings[:len(texts)])
	defer c.letGo(given)
	if err != nil {
		return nil, err
	}

	return c.own[which].CallGeneratingCode(v8.Undefined(c.iso), values...)
}

func (c *context) Compile(param, body string) (Function, error) {
	if c.ctx == nil {
		return nil, ErrClosed
	}

	made, err := c.guarded(func() (*v8.Value, error) { return c.coded(ownFunction, param, body) })
	fn, _ := made.(Function)

	return fn, err
}

func (c *context) Line(source string, told Function, args ...any) (any, error) {
	if c.ctx == nil {
		return nil, ErrClosed
	}
	teller, ours := told.(*function)
	if !ours {
		return nil, ErrUnavailable
	}
	values, given, err := c.arguments(args)
	defer c.letGo(given)
	if err != nil {
		return nil, err
	}

	return c.guarded(func() (*v8.Value, error) {
		value, failed := c.coded(ownEval, source)
		if failed != nil {
			return value, c.catchUp(failed)
		}
		defer value.Release()

		return teller.fn.Call(v8.Undefined(c.iso), append(values, value)...)
	})
}

// catchUp runs the microtasks that a line left behind as it threw why: coded
// holds them back, and where the line goes well telling its value runs them. One
// within a script's leaves them to that script's end, and one that was stopped
// runs no more. It gives why, or what stopped the microtasks.
func (c *context) catchUp(why error) error {
	if c.depth > 1 || terminated(why) {
		return why
	}

	// A script that throws, as the line did: its end runs them, and its error says
	// whether they were stopped.
	if _, err := c.ctx.RunScript("throw 0", "light:settle"); terminated(err) {
		return err
	}

	return why
}

func (c *context) Interrupt() {
	if !c.closed.Load() && !c.stopped.Load() {
		c.iso.TerminateExecution()
	}
}

// Close frees the context, and its isolate with the last of those
// that share it.
func (c *context) Close() {
	if c.ctx == nil {
		return
	}
	c.closed.Store(true)
	last := len(c.contexts) == 1
	if last {
		c.stopped.Store(true)
		c.watch.Lock()
		defer c.watch.Unlock()
		c.iso.SetPromiseRejectedCallback(nil)
	}
	if c.shut != nil && !last {
		_, _ = c.shut.Call(v8.Undefined(c.iso))
	}
	c.close()
	delete(c.contexts, c.ctx)
	c.ctx.Close()
	c.ctx = nil
	contexts.Add(-1)
	if last {
		if c.profiler != nil {
			c.profiler.Dispose()
		}
		c.iso.Dispose()
		c.gone = true
		live.Add(-1)
	}
}

// guarded runs one entry into the engine under the budget, and gives
// its value as a plain one.
func (c *context) guarded(enter func() (*v8.Value, error)) (any, error) {
	var value *v8.Value
	err := c.within(func() error {
		var failed error
		value, failed = enter()
		return failed
	})
	if err != nil {
		if value != nil {
			value.Release()
		}
		return nil, err
	}
	plain := c.plain(value)
	if _, kept := plain.(Function); !kept {
		value.Release()
	}
	return plain, nil
}

// within runs one entry into the engine under the budget: the
// outermost's, which also tells of the rejections nobody handled.
func (c *context) within(enter func() error) error {
	c.depth++
	outermost := c.depth == 1
	var watchdog *time.Timer
	if outermost {
		c.watch.Lock()
		c.late, c.ran, c.wait, c.paused = c.opts.Late, 0, c.budget(), false
		if c.allowed > 0 {
			c.late = nil
		}
		c.armed++
		c.running = true
		// Go may hold a stopped timer for a while: it is given the engine, and nothing of the page.
		run, shared := c.armed, c.isolate
		watchdog = time.AfterFunc(c.wait, func() { shared.expire(run) })
		c.watchdog, c.due = watchdog, time.Now().Add(c.wait)
		c.watch.Unlock()
	}
	err := enter()
	c.depth--
	if outermost {
		c.watch.Lock()
		watchdog.Stop()
		c.late, c.running = nil, false
		c.watch.Unlock()
		for _, of := range c.contexts {
			of.forget()
		}
		defer c.isolate.report()
	}
	if err != nil {
		err = c.failure(err, outermost)
	} else if outermost && c.settle() {
		err = ErrInterrupted
	}
	if outermost && (errors.Is(err, ErrInterrupted) || errors.Is(err, ErrOutOfMemory)) {
		c.tellStopped()
	}

	return err
}

// tellStopped tells the scripts of each context that a run was stopped: the
// engine leaves out what such a run has in its finally blocks.
func (i *isolate) tellStopped() {
	for _, of := range i.contexts {
		of.tells("stopped")
	}
}

// noBudget is the budget of a run that has none.
const noBudget = 24 * time.Hour

func (c *context) Promises() {
	if c.ctx == nil || c.depth != 1 {
		return
	}

	c.ctx.PerformMicrotaskCheckpoint()
	c.isolate.report()
}

func (c *context) Tells(tell Function) {
	if fn, is := tell.(*function); is {
		c.tell = fn
	}
}

func (c *context) Outside(bytes int64) {
	if c.ctx == nil {
		return
	}

	c.iso.AdjustExternalMemory(bytes - c.outside)
	c.outside = bytes
}

func (c *context) Collect() {
	if c.ctx == nil {
		return
	}

	c.iso.LowMemoryNotification()
}

func (c *context) Unbounded(do func()) { c.Allowed(noBudget, do) }

func (c *context) Allowed(limit time.Duration, do func()) {
	before := c.allowed
	c.allowed = limit
	defer func() { c.allowed = before }()

	do()
}

func (c *context) budget() time.Duration {
	if c.allowed > 0 {
		return c.allowed
	}

	return c.opts.budget()
}

func (c *context) Pause() func() {
	c.watch.Lock()
	defer c.watch.Unlock()
	if c.depth == 0 || c.watchdog == nil || c.paused {
		return func() {}
	}
	c.watchdog.Stop()
	c.paused = true
	left := time.Until(c.due)
	return func() {
		c.watch.Lock()
		defer c.watch.Unlock()
		c.paused = false
		c.due = time.Now().Add(left)
		c.watchdog.Reset(left)
	}
}

// expire is the watchdog of the run numbered run: the budget is spent.
// The run is stopped, unless its lateness is told of instead; a clock
// that fired as it was being paused fires again once it goes on, and
// one that fired as its run ended does nothing.
func (i *isolate) expire(run uint64) {
	i.watch.Lock()
	defer i.watch.Unlock()
	switch {
	case i.gone || i.paused || !i.running || run != i.armed:
	case i.late == nil:
		i.expired = true
		i.iso.TerminateExecution()
	default:
		i.ran += i.wait
		if i.wait = i.late(i.ran); i.wait > 0 {
			i.due = time.Now().Add(i.wait)
			i.watchdog.Reset(i.wait)
		}
	}
}

// spent reports whether the watchdog fired, and forgets it.
func (c *context) spent() bool {
	c.watch.Lock()
	defer c.watch.Unlock()
	expired := c.expired
	c.expired = false
	return expired
}

// settle reports an interruption the engine did not: one that stopped
// the tasks a script queued, or came as the script was returning. It
// takes it, so the next run is not the one stopped.
func (c *context) settle() bool {
	if !c.spent() {
		return false
	}
	if value, err := c.ctx.RunScript("0", "light:settle"); err == nil {
		value.Release()
	}
	return true
}

// terminated reports whether err is the engine's of a script that was stopped.
func terminated(err error) bool {
	var thrown *v8.JSError

	return errors.Is(err, v8.ErrHeapLimitReached) ||
		errors.As(err, &thrown) && thrown.Location == "" && strings.HasPrefix(thrown.Message, "ExecutionTerminated")
}

// failure is err as the package says it.
func (c *context) failure(err error, outermost bool) error {
	var thrown *v8.JSError
	if !errors.As(err, &thrown) {
		return err
	}
	if errors.Is(err, v8.ErrHeapLimitReached) {
		c.spent()
		return ErrOutOfMemory
	}
	if message := thrown.ExceptionMessage(); message != nil {
		return &Error{Message: strings.TrimPrefix(message.Text, "Uncaught "), Source: message.ScriptResourceName,
			Line: message.LineNumber, Column: message.StartColumn + 1, Stack: thrown.StackTrace}
	}
	if thrown.Location == "" && (c.spent() || !outermost || thrown.Message == "" ||
		strings.Contains(thrown.Message, "terminated")) {
		return ErrInterrupted
	}
	source, line, column := located(thrown.Location)
	return &Error{Message: thrown.Message, Source: source, Line: line, Column: column, Stack: thrown.StackTrace}
}

// located reads "origin:line:column".
func located(location string) (string, int, int) {
	parts := strings.Split(location, ":")
	if len(parts) < 3 {
		return location, 0, 0
	}
	line, _ := strconv.Atoi(parts[len(parts)-2])
	column, _ := strconv.Atoi(parts[len(parts)-1])
	return strings.Join(parts[:len(parts)-2], ":"), line, column
}

// promiseRejected keeps a promise rejected with no handler until the
// script returns, and forgets it when a handler came after all. One told
// of already is kept to be told of again.
func (c *context) promiseRejected(m v8.PromiseRejectMessage) {
	switch m.Event {
	case v8.PromiseRejectWithNoHandler:
		c.rejected = append(c.rejected, rejection{m.Promise, m.Value, c.thrown(m.Value)})
	case v8.PromiseHandlerAddedAfterReject:
		if c.handled(m.Promise) || c.tell == nil {
			m.Promise.Release()

			return
		}
		c.heeded = append(c.heeded, m.Promise)
	}
}

// thrown is the Error of a value a script threw or rejected with.
func (c *context) thrown(value *v8.Value) *Error {
	if value == nil {
		return &Error{Message: "undefined"}
	}
	e := &Error{Message: value.DetailString()}
	if object, err := value.AsObject(); err == nil && value.IsNativeError() {
		if stack, failed := object.Get("stack"); failed == nil {
			e.Stack = stack.String()
			stack.Release()
		}
	}
	return e
}

// report tells of the rejections nobody handled, in each context of
// the isolate: a script of one may reject a promise of another.
func (i *isolate) report() {
	for _, of := range i.contexts {
		of.report()
	}
}

// report tells of the rejections of the context nobody handled, and of
// those handled since they were told of.
func (c *context) report() {
	rejected, heeded := c.rejected, c.heeded
	c.rejected, c.heeded = nil, nil
	for _, promise := range heeded {
		c.tells("handled", promise)
		promise.Release()
	}
	for _, r := range rejected {
		if r.err.Message == unsupported {
			r.err.Message = unreached
		}
		r.err.Message = "Uncaught (in promise) " + r.err.Message
		if !c.tellsRejected(r) && c.opts.Rejected != nil {
			c.opts.Rejected(r.err)
		}
		r.release()
	}
}

// tellsRejected reports whether the script that asked by Tells heard of r.
func (c *context) tellsRejected(r rejection) bool {
	if c.tell == nil || c.ctx == nil {
		return false
	}

	message, err := v8.NewValue(c.iso, r.err.Message)
	if err != nil {
		return false
	}
	defer message.Release()
	stack, err := v8.NewValue(c.iso, r.err.Stack)
	if err != nil {
		return false
	}
	defer stack.Release()

	var reason v8.Valuer = v8.Undefined(c.iso)
	if r.reason != nil {
		reason = r.reason
	}

	return c.tells("rejected", r.promise, reason, message, stack)
}

// tells calls the script that asked by Tells, and reports whether it ran.
func (c *context) tells(what string, about ...v8.Valuer) bool {
	if c.tell == nil || c.ctx == nil || c.stopped.Load() {
		return false
	}

	name, err := v8.NewValue(c.iso, what)
	if err != nil {
		return false
	}
	defer name.Release()

	args := append([]v8.Valuer{name}, about...)
	_, err = c.guarded(func() (*v8.Value, error) { return c.tell.fn.Call(v8.Undefined(c.iso), args...) })

	return err == nil
}

// plain is a value of a script as a Go one.
func (c *context) plain(v *v8.Value) any {
	switch {
	case v == nil || v.IsNullOrUndefined():
		return nil
	case v.IsBoolean():
		return v.Boolean()
	case v.IsNumber():
		return v.Number()
	case v.IsString():
		return v.String()
	case v.IsFunction():
		return c.function(v)
	case v.IsObject():
		return c.decoded(v)
	}
	return v.String()
}

// decoded is an object or an array through JSON, nil for one JSON has
// no word for.
func (c *context) decoded(v *v8.Value) any {
	text, err := v8.JSONStringify(c.ctx, v)
	if err != nil {
		return nil
	}
	var plain any
	if json.Unmarshal([]byte(text), &plain) != nil {
		return nil
	}
	return plain
}

// value is a Go value as a script's.
func (c *context) value(plain any) (*v8.Value, error) {
	switch p := plain.(type) {
	case nil:
		return v8.Null(c.iso), nil
	case bool:
		return c.boolean(p)
	case string, float64, int32, int64, uint32, uint64:
		return v8.NewValue(c.iso, p)
	case int:
		return v8.NewValue(c.iso, float64(p))
	case float32:
		return v8.NewValue(c.iso, float64(p))
	case *function:
		return p.fn.Value, nil
	}
	text, err := json.Marshal(plain)
	if err != nil {
		return nil, err
	}
	return v8.JSONParse(c.ctx, string(text))
}

// function is a script's function kept by Go.
type function struct {
	c  *context
	fn *v8.Function
}

// function keeps v, a function, which is then the Function's to release.
func (c *context) function(v *v8.Value) Function {
	fn, err := v.AsFunction()
	if err != nil {
		return nil
	}
	return &function{c: c, fn: fn}
}

func (f *function) Call(args ...any) (any, error) {
	if f.c.ctx == nil {
		return nil, ErrClosed
	}
	values, made, err := f.c.arguments(args)
	defer f.c.letGo(made)
	if err != nil {
		return nil, err
	}

	return f.c.guarded(func() (*v8.Value, error) { return f.fn.Call(v8.Undefined(f.c.iso), values...) })
}

// arguments are args as a script's, and those of them that were made for the call. The engine keeps
// what is made until it is let go of, or the page closes.
func (c *context) arguments(args []any) ([]v8.Valuer, []*v8.Value, error) {
	values := make([]v8.Valuer, len(args))
	made := make([]*v8.Value, 0, len(args))
	for i, arg := range args {
		value, err := c.value(arg)
		if err != nil {
			return nil, made, err
		}
		values[i] = value

		switch arg.(type) {
		case nil, bool, *function: // the engine's own, made once, or a script's
		default:
			made = append(made, value)
		}
	}

	return values, made, nil
}

// letGo lets go of values made for a call that is over. What a script kept of them stays its own.
func (c *context) letGo(made []*v8.Value) {
	if c.ctx == nil {
		return // they went with the page
	}
	for _, value := range made {
		value.Release()
	}
}

func (f *function) Release() {
	if f.c.ctx != nil {
		f.fn.Release()
	}
}

func (o Options) budget() time.Duration {
	if o.Budget > 0 {
		return o.Budget
	}
	return DefaultBudget
}

func (o Options) memory() uint64 {
	if o.Memory > 0 {
		return o.Memory
	}
	return DefaultMemory
}

// sampleTitle names the profiles Sample takes.
const sampleTitle = "light"

// Sample runs do with V8's CPU profiler on, and gives the tree of the
// functions it sampled. A call within another one sampled is sampled
// with it.
func (c *context) Sample(do func()) Sampled {
	if c.sampling {
		do()
		return Sampled{}
	}
	if c.profiler == nil {
		// Logging the code eagerly, V8 keeps its log of it from one
		// entry to the next, where lazily it would log all of it again
		// at each.
		c.profiler = v8.NewCPUProfilerWithOptions(c.iso, v8.CPUProfilerOptions{EagerLogging: true, RecordSamples: true})
		// Code made for a loop while it ran is missing from that log, and
		// its time goes to what called it. A full collection drops it, as
		// V8 holds it weakly, and the code made next is logged.
		c.iso.LowMemoryNotification()
	}
	c.sampling = true
	c.profiler.StartProfiling(sampleTitle)
	do()
	profile := c.profiler.StopProfiling(sampleTitle)
	c.sampling = false
	defer profile.Delete()
	at := map[*v8.CPUProfileNode][]time.Duration{}
	for i := range profile.GetSamplesCount() {
		node := profile.GetSample(i)
		at[node] = append(at[node], profile.GetSampleTimestamp(i)-profile.GetStartTime())
	}
	return sampledOf(profile.GetTopDownRoot(), at)
}

// StopSampling disposes of the profiler Sample made, and of its log of
// the code: not while a Sample runs.
func (c *context) StopSampling() {
	if c.profiler == nil || c.sampling {
		return
	}
	c.profiler.Dispose()
	c.profiler = nil
}

// sampledOf is the tree under node as Sampled, each node at the times
// of its samples in at.
func sampledOf(node *v8.CPUProfileNode, at map[*v8.CPUProfileNode][]time.Duration) Sampled {
	s := Sampled{
		Name:   node.GetFunctionName(),
		Source: node.GetScriptResourceName(),
		Line:   node.GetLineNumber(),
		Hits:   node.GetHitCount(),
		At:     at[node],
	}
	for i := range node.GetChildrenCount() {
		s.Children = append(s.Children, sampledOf(node.GetChild(i), at))
	}
	return s
}
