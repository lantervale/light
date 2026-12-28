//go:build darwin || windows

package downloads //nolint:testpackage // a disk that keeps no mark is stood for by a file that is not there

import (
	"bytes"
	"log"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAFileThatCannotBeMarkedIsOnlySaidInTheLog(t *testing.T) {
	var said bytes.Buffer
	before := log.Writer()
	log.SetOutput(&said)
	defer log.SetOutput(before)

	mark(filepath.Join(t.TempDir(), "nowhere", "paper.pdf"))

	assert.Contains(t, said.String(), "a saved file is not marked as downloaded")
}
