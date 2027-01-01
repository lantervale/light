package dom

import (
	"net/http"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/fetch"
)

// heldBy is what the data: address of a request holds, whatever the method.
func heldBy(q Request) Response {
	answer, err := web.Held(q.Address)
	if err != nil {
		return Response{Err: err}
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
	return q.checked(response)
}

// heldSheet is the sheet the data: address of a link holds, whose own references are read from the
// page's address.
func (r *Runtime) heldSheet(q Request) Response {
	text, err := web.HeldSheet(q.Address, q.Integrity, r.tree.Quirks())
	if err != nil {
		return Response{Err: err}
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
