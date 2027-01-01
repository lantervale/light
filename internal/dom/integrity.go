package dom

import (
	"errors"
	"net/http"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/fetch"
)

var errOpaque = errors.New("its integrity cannot be checked: another origin's answer needs a request with CORS")

// by is q asked as the element n asks: with its integrity, when that asks for anything.
func (q Request) by(n *webdom.Node) Request {
	asking := web.AskingOf(n)
	q.Integrity, q.Mode, q.Credentials = asking.Integrity, string(asking.Mode), string(asking.Credentials)
	return q
}

// checked is the answer to q held to the integrity q asks for.
func (q Request) checked(answer Response) Response {
	if q.Integrity == "" {
		return answer
	}
	if q.Script || q.Sheet {
		answer.Err = web.Asking{Integrity: q.Integrity}.Unchecked(answer.Err)
	}
	if answer.Err != nil {
		return answer
	}
	if answer.Kind == string(fetch.Opaque) {
		return Response{Err: errOpaque}
	}

	raw := answer.Body
	if raw == nil {
		raw = []byte(answer.Text)
	}
	if err := web.CheckIntegrity(q.Integrity, raw); err != nil {
		return Response{Err: err}
	}
	if (q.Script || q.Sheet) && answer.Body != nil {
		whole := fetch.Answer{Header: http.Header{}, Body: answer.Body}
		whole.Header.Set("Content-Type", lowered(answer.Header)["content-type"])
		answer.Text = whole.Code()
	}
	return answer
}
