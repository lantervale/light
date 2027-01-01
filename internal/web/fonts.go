package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/frames"
	"github.com/lantervale/light/pkg/httpcache"
	"github.com/lantervale/light/pkg/identity"
	"github.com/lantervale/light/pkg/netlog"
)

const (
	bySheet = "stylesheet"
	// fontTimeout is how long one font of a page may take, and maxFont
	// the largest read.
	fontTimeout = 30 * time.Second
	maxFont     = 16 << 20
)

// fonts answers for the fonts of the page's @font-face rules as ui asks
// for them, when text first needs one, long after the page's load: with
// the font a page before brought, which the layout that asks then uses,
// or with its fetch. Fetches are recorded where ctx says, as asked by
// their sheet, and outlive it.
func (b *builder) fonts(ctx context.Context) ui.FontFetcher {
	detached := context.WithoutCancel(ctx)
	return func(ref, sheet string, modifiers ui.RequestModifiers) ([]byte, func() ([]byte, error)) {
		if held, wait, made := b.fontMade(ref); made {
			return held, wait
		}

		address := b.resolve(ref)
		if address == "" {
			return nil, func() ([]byte, error) {
				return nil, fmt.Errorf("%q is no http or https address", ref)
			}
		}
		if sheet == "" {
			sheet = b.base.String()
		}

		held, wait := b.askFont(detached, address, sheet, modifiers)

		return b.askedFonts.watched(address, held, wait)
	}
}

// askFont is the font at address, which the sheet at sheet names, as a page before brought it, or its fetch.
func (b *builder) askFont(
	ctx context.Context, address, sheet string, modifiers ui.RequestModifiers,
) ([]byte, func() ([]byte, error)) {
	if modifiers.CrossOrigin != ui.CrossOriginNone || modifiers.Integrity != "" {
		return nil, func() ([]byte, error) {
			timed, cancel := context.WithTimeout(ctx, fontTimeout)
			defer cancel()
			return b.loader.FontAs(timed, address, sheet, modifiers)
		}
	}
	if held, ok := b.loader.HeldFont(ctx, address); ok {
		return held, nil
	}
	return nil, func() ([]byte, error) {
		timed, cancel := context.WithTimeout(ctx, fontTimeout)
		defer cancel()
		return b.loader.Font(timed, address, sheet, identity.ReferrerPolicy(modifiers.ReferrerPolicy))
	}
}

// HeldFont is the font at address when the Loader keeps it for the page
// ctx is by. It never waits.
func (l *Loader) HeldFont(ctx context.Context, address string) ([]byte, bool) {
	key, keeps := l.fontKey(ctx, address)
	if !keeps {
		return nil, false
	}
	return l.Fonts.Get(key)
}

// Font gets the font file at address for the sheet at sheet, which the
// request names as where it comes from, and keeps it for the next page
// when its answer is fresh.
func (l *Loader) Font(ctx context.Context, address, sheet string, policy identity.ReferrerPolicy) ([]byte, error) {
	if _, err := url.Parse(address); err != nil {
		return nil, err
	}

	key, keeps := l.fontKey(ctx, address)
	answer, err := l.Client.Get(askingFont(ctx, sheet, policy), address, identity.Accept(identity.Font))
	if err != nil {
		return nil, err
	}
	data, err := fontIn(answer)
	if err != nil {
		return nil, err
	}

	if keeps && answer.Hops == 0 {
		l.Fonts.Put(key, answer.Header, data)
	}
	return data, nil
}

// FontAs is Font for a url() with a cross-origin() or an integrity(): another origin's
// font is an error unless it shares it with the page (a *fetch.BlockedError), and so is
// one that has none of the hashes. It is neither taken from the fonts a page before
// brought, which were asked for otherwise, nor kept with them.
func (l *Loader) FontAs(ctx context.Context, address, sheet string, modifiers ui.RequestModifiers) ([]byte, error) {
	asked := askingFont(ctx, sheet, identity.ReferrerPolicy(modifiers.ReferrerPolicy))
	answer, err := l.shared(asked, address, identity.Accept(identity.Font), fetch.ModeCORS, credentialsOf(modifiers))
	if err != nil {
		return nil, err
	}
	data, err := fontIn(answer)
	if err != nil {
		return nil, err
	}
	if err = CheckIntegrity(modifiers.Integrity, data); err != nil {
		return nil, err
	}
	return data, nil
}

// askingFont is ctx for the request of a font for the sheet at sheet, which
// says by policy that it comes from there.
func askingFont(ctx context.Context, sheet string, policy identity.ReferrerPolicy) context.Context {
	from, _ := url.Parse(sheet)
	recorded := netlog.As(ctx, bySheet, netlog.Font)

	return fetch.Asking(recorded, identity.Request{
		Destination: identity.Font,
		Referrer:    from,
		Policy:      policy,
	})
}

// fontIn is the font answer holds, or why it holds none.
func fontIn(answer *fetch.Answer) ([]byte, error) {
	switch {
	case !answer.OK():
		return nil, fmt.Errorf("the server answered %d %s", answer.Status, http.StatusText(answer.Status))
	case len(answer.Body) > maxFont:
		return nil, errors.New("the font is over " + megabytes(maxFont))
	}
	return answer.Body, nil
}

// fontKey is what the font at address is kept for when the page ctx is
// by asks for it, and whether it is kept: not for a page that is not of
// the web, nor for a frame whose origin nothing shares.
func (l *Loader) fontKey(ctx context.Context, address string) (httpcache.Key, bool) {
	page := fetch.PageOf(ctx)
	if l.Fonts == nil || page == nil {
		return httpcache.Key{}, false
	}

	top := page
	if l.Frame != nil {
		if l.Frame.Opaque {
			return httpcache.Key{}, false
		}
		top = l.Frame.Top
	}

	key := httpcache.Key{
		Top:     frames.Site(top),
		Asker:   fetch.OriginOf(page),
		Address: address,
	}
	return key, key.Top != ""
}
