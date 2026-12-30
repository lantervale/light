package netlog

import (
	"net/http"
	"unsafe"
)

// Weight is how many rows the log keeps, and about the bytes of them in memory: the bodies with the
// room they were read into, what is known of each request, and its headers.
func (l *Log) Weight() (int, int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	bytes := 0
	for _, row := range l.rows {
		bytes += row.weight()
	}

	return len(l.rows), bytes
}

func (r *Row) weight() int {
	bytes := int(unsafe.Sizeof(*r)) + cap(r.Body) + cap(r.Sent)
	if r.Body == nil {
		// The preview of a body that is kept is the start of it.
		bytes += cap(r.Preview)
	}
	bytes += len(r.Address) + len(r.Initiator) + len(r.Err)

	return bytes + headerWeight(r.Request) + headerWeight(r.Response)
}

// headerWeight is about the bytes of h: its names and values, each with the word that points to it.
func headerWeight(h http.Header) int {
	const (
		text = int(unsafe.Sizeof(""))
		list = int(unsafe.Sizeof([]string(nil)))
	)

	bytes := 0
	for name, values := range h {
		bytes += text + len(name) + list
		for _, value := range values {
			bytes += text + len(value)
		}
	}

	return bytes
}
