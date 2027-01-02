package web

import (
	"context"

	"github.com/lantervale/light/internal/webdom"
)

// Coming is a script a page does not wait for (defer, async), on its way or there.
type Coming struct {
	done chan struct{}
	got  gotScript
}

// Done is closed once the script came, or could not.
func (c *Coming) Done() <-chan struct{} { return c.done }

// Here reports whether the script came already, or could not.
func (c *Coming) Here() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

// Of is s with what came, once Done says so.
func (c *Coming) Of(s Script) Script {
	s.Coming = nil
	s.Source, s.Address, s.Skipped, s.Refused = c.got.source, c.got.address, c.got.skipped, c.got.refused

	return s
}

type lateKey struct{}

// withLate is ctx for a load whose late scripts go on once it ended, until the time it had is over or the
// function it gives is called.
func withLate(ctx context.Context) (context.Context, context.CancelFunc) {
	late, stop := context.WithCancel(context.Background())

	return context.WithValue(ctx, lateKey{}, late), stop
}

// outliving is ctx for a late script of its load (withLate).
func outliving(ctx context.Context) context.Context {
	late, _ := ctx.Value(lateKey{}).(context.Context)
	if late == nil {
		late = context.Background()
	}
	on := context.WithoutCancel(ctx)

	if until, timed := ctx.Deadline(); timed {
		asking, cancel := context.WithDeadline(on, until)
		context.AfterFunc(late, cancel)

		return asking
	}
	asking, cancel := context.WithCancel(on)
	context.AfterFunc(late, cancel)

	return asking
}

// LetGo stops asking for what the page no longer needs, once it is left.
func (p *Page) LetGo() {
	if p.letGo != nil {
		p.letGo()
	}
}

// isLate reports whether the page does not wait for the script element n, a classic one with a src.
func isLate(n *webdom.Node) bool {
	_, deferred := lookup(n, "defer")
	_, async := lookup(n, "async")

	return deferred || async
}

// comes asks for a script the page does not wait for, a few at a time.
func (b *builder) comes(ctx context.Context, asked *preload, fetch func(context.Context) gotScript) *Coming {
	coming := &Coming{done: make(chan struct{})}
	go func() {
		defer close(coming.done)

		if asked != nil {
			<-asked.done
			coming.got = asked.gotScript
			if coming.got.refused == nil {
				return
			}
		}
		b.fetchingLate <- struct{}{}
		defer func() { <-b.fetchingLate }()
		coming.got = fetch(outliving(ctx))
	}()

	return coming
}
