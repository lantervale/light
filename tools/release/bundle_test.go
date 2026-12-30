package release_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The lists of words that light breaks lines by are other people's, and their notices go with them.
func TestAnArchiveCarriesTheNoticesOfTheWordLists(t *testing.T) {
	needs(t, "sh", "cp", "chmod")
	text, err := os.ReadFile("bundle.sh")
	require.NoError(t, err)
	copies := regexp.MustCompile(`(?ms)^wordNotices\(\) \{.*?^\}`).Find(text)
	require.NotEmpty(t, copies)

	ember, archive := t.TempDir(), t.TempDir()
	lists := filepath.Join(ember, "ui", "words")
	require.NoError(t, os.MkdirAll(lists, 0o700))
	notices := []string{"LICENSE-chromium-icu", "LICENSE-icu", "LICENSE-icu-69-1"}
	for _, name := range append(notices, "thai.trie") {
		require.NoError(t, os.WriteFile(filepath.Join(lists, name), []byte(name), 0o400))
	}

	run := exec.Command("sh", "-c", string(copies)+"\nwordNotices \"$1\"", "sh", filepath.ToSlash(archive))
	run.Env = append(os.Environ(), "ember="+filepath.ToSlash(ember))
	out, err := run.CombinedOutput()
	require.NoError(t, err, string(out))

	var carried []string
	entries, err := os.ReadDir(archive)
	require.NoError(t, err)
	for _, entry := range entries {
		carried = append(carried, entry.Name())
	}
	assert.Equal(t, notices, carried)
}
