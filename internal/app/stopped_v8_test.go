//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // drives the Screen through its unexported parts

import (
	"bytes"
	"log"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/web"
)

func TestOnlyADrivenRunWritesThatAScriptWasStopped(t *testing.T) {
	page := &web.Page{Address: "https://site.test/clock"}
	for driven, want := range map[bool]string{true: "light: https://site.test/clock: it ran too long\n", false: ""} {
		var written bytes.Buffer
		before, flags := log.Writer(), log.Flags()
		log.SetOutput(&written)
		log.SetFlags(0)
		s := &Screen{Profile: &Profile{opts: Options{Driven: driven}}}

		s.noteStopped(page, "it ran too long")

		log.SetOutput(before)
		log.SetFlags(flags)
		assert.Equal(t, want, written.String())
	}
}
