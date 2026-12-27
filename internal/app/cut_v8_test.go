//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the bar is checked with the screen that shows it

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheBarOfACutPageGoesWithWhatWasLeftOut(t *testing.T) {
	s, at := longPages(t)
	s.visit(at + "/scripted")
	s.frame()
	require.NotNil(t, s.doc.ByID("cut"))
	run := func(script string) {
		t.Helper()
		_, err := s.session().scripts.rt.Evaluate(script)
		require.NoError(t, err)
		s.frame()
	}

	run(`document.body.firstElementChild.append("more")`)
	assert.NotNil(t, s.doc.ByID("cut"), "its end is missing still")

	run(`document.body.replaceChildren("short now")`)
	assert.Nil(t, s.doc.ByID("cut"))
}
