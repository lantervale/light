package dom

import (
	"errors"
	"net/http"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/fetch"
)

var errNotHeld = errors.New("its data: address is not well written")

// heldBy is what the data: address of a request holds, whatever the method.
func heldBy(q Request) Response {
	answer, well := web.Held(q.Address)
	if !well {
		return Response{Err: errNotHeld}
	}

	response := Response{
		Status:     answer.Status,
		StatusText: "OK",
		Address:    answer.Address,
		Header:     map[string]string{"Content-Type": answer.Header.Get("Content-Type")},
		Text:       answer.Code(),
		Body:       answer.Body,
		Kind:       string(fetch.Basic),
	}
	if q.Method == http.MethodHead {
		response.Text, response.Body = "", nil
	}
	return response
}

// heldSheet is the sheet the data: address of a link holds, whose own references are read from the
// page's address.
func (r *Runtime) heldSheet(q Request) Response {
	text, well := web.HeldSheet(q.Address, r.tree.Quirks())
	if !well {
		return Response{Err: errNotHeld}
	}
	return Response{Status: http.StatusOK, Address: r.references(), Text: text}
}

// soon has run done between two frames, unless what it returns was called before.
func (r *Runtime) soon(run func()) func() {
	live := true
	r.waiting = append(r.waiting, func() {
		if live {
			run()
		}
	})
	return func() { live = false }
}
