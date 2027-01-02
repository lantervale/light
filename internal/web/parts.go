package web

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/lantervale/light/internal/webdom"
)

// partsFile names the file each page's parts are written to, a line for a page. It is there to measure
// light#751 and is not for main.
const partsFile = "LIGHT_PARTS"

// The places of a part, by what Chrome waits for before its first paint.
const (
	// InHead are the sheets and plain scripts of the head, which hold it.
	InHead = "head"
	// InBody are those of the body, which hold what follows them alone.
	InBody = "body"
	// Late are those that hold nothing: deferred and async scripts, sheets for print.
	Late = "late"
)

// Part is a sheet or a script that a page waited for, and when it had come, in ms after the HTML was read.
type Part struct {
	Address string  `json:"address"`
	Place   string  `json:"place"`
	Ms      float64 `json:"ms"`
}

// Waited is what one page waited for, with the time before its HTML was read and that its build took.
type Waited struct {
	Page   string  `json:"page"`
	HTMLMs float64 `json:"htmlMs"`
	WaitMs float64 `json:"waitMs"`
	MakeMs float64 `json:"makeMs"`
	Parts  []Part  `json:"parts"`
}

type partsLog struct {
	mu    sync.Mutex
	from  time.Time
	parts []Part
}

func (l *partsLog) came(address, place string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.parts = append(l.parts, Part{Address: address, Place: place, Ms: ms(time.Since(l.from))})
}

func partPlace(n *webdom.Node) string {
	_, deferred := lookup(n, "defer")
	_, async := lookup(n, "async")
	media := strings.ToLower(strings.TrimSpace(attr(n, "media")))
	if deferred || async || media == "print" {
		return Late
	}
	for p := webdom.Parent(n); p != nil; p = webdom.Parent(p) {
		if webdom.IsHTML(p, webdom.Head) {
			return InHead
		}
	}

	return InBody
}

func (l *partsLog) write(page string, t *Timing) {
	path := os.Getenv(partsFile)
	if path == "" {
		return
	}
	line, err := json.Marshal(Waited{
		Page:   page,
		HTMLMs: ms(t.At(Parsed).Sub(t.At(Started))),
		WaitMs: ms(t.At(Gathered).Sub(t.At(Parsed))),
		MakeMs: ms(t.At(Built).Sub(t.At(Gathered))),
		Parts:  l.parts,
	})
	if err != nil {
		return
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	_, _ = file.Write(append(line, '\n'))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
