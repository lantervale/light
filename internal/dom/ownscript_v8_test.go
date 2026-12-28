//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"
	"time"

	"github.com/lantervale/light/internal/dom"
)

func TestLightsOwnScriptIsNoneOfThePagesBudget(t *testing.T) {
	s := &scripted{t: t, answers: map[string]dom.Response{}}
	s.start(`<p>text</p>`, dom.Host{Budget: time.Microsecond})
}
