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

// fonts fetches the fonts of the page's @font-face rules as ui asks
// for them, when text first needs one, long after the page's load.
// They are recorded where ctx says, as asked by their sheet, and
// outlive it.
func (b *builder) fonts(ctx context.Context) ui.FontFetcher {
	detached := context.WithoutCancel(ctx)
	return func(ref, sheet string) ([]byte, error) {
		address := b.resolve(ref)
		if address == "" {
			return nil, fmt.Errorf("%q is no http or https address", ref)
		}
		if sheet == "" {
			sheet = b.base.String()
		}
		timed, cancel := context.WithTimeout(detached, fontTimeout)
		defer cancel()
		return b.loader.Font(timed, address, sheet)
	}
}

// Font gets the font file at address for the sheet at sheet, which the
// request names as where it comes from. A font the Loader keeps from a
// page before is not asked for.
func (l *Loader) Font(ctx context.Context, address, sheet string) ([]byte, error) {
	from, _ := url.Parse(sheet)
	if _, err := url.Parse(address); err != nil {
		return nil, err
	}

	key, keeps := l.fontKey(ctx, address)
	if keeps {
		if body, ok := l.Fonts.Get(key); ok {
			return body, nil
		}
	}

	ctx = fetch.Asking(netlog.As(ctx, bySheet, netlog.Font), identity.Request{Destination: identity.Font, Referrer: from})
	answer, err := l.Client.Get(ctx, address, identity.Accept(identity.Font))
	switch {
	case err != nil:
		return nil, err
	case !answer.OK():
		return nil, fmt.Errorf("the server answered %d %s", answer.Status, http.StatusText(answer.Status))
	case len(answer.Body) > maxFont:
		return nil, errors.New("the font is over " + megabytes(maxFont))
	}

	if keeps && answer.Hops == 0 {
		l.Fonts.Put(key, answer.Header, answer.Body)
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
