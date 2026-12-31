package fetch

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"sync"
)

// counted has req carry body and says to gone how much of it has.
func counted(req *http.Request, body []byte, gone func(int64)) {
	carry := func() (io.ReadCloser, error) {
		return io.NopCloser(&outgoing{body: bytes.NewReader(body), gone: gone}), nil
	}

	req.Body, _ = carry()
	req.GetBody = carry
}

// furthest tells the most of a body that has gone, and never less than before: a request sent again, to
// a redirect or on another connection, starts its body anew.
type furthest struct {
	mu   sync.Mutex
	most int64
	told func(int64)
}

func (f *furthest) reached(n int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if n <= f.most {
		return
	}

	f.most = n
	f.told(n)
}

// outgoing is a body as it is read to be sent.
type outgoing struct {
	body *bytes.Reader
	gone func(int64)
}

func (o *outgoing) Read(p []byte) (int, error) {
	n, err := o.body.Read(p)
	if n > 0 {
		o.gone(o.body.Size() - int64(o.body.Len()))
	}
	return n, err
}

// firstRoom is what a body read in parts is given to start with.
const firstRoom = 32 << 10

// readInParts is all of from, as io.ReadAll gives it, and says to came what there is of it each time
// more has come. What was given to came is not written to again.
func readInParts(from io.Reader, came func([]byte)) ([]byte, error) {
	read := make([]byte, 0, firstRoom)
	for {
		if len(read) == cap(read) {
			read = append(read, 0)[:len(read)]
		}
		n, err := from.Read(read[len(read):cap(read)])
		read = read[:len(read)+n]
		if n > 0 {
			came(read)
		}
		if errors.Is(err, io.EOF) {
			return read, nil
		}
		if err != nil {
			return read, err
		}
	}
}
