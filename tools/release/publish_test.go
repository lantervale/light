package release_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeGh stands for GitHub's gh: it answers the list of releases with $LAST, fails at it where
// that is "none can be read", and writes what it is asked to create to $ASKED, an argument a line.
const fakeGh = `#!/bin/sh
case "$1 $2" in
	"release list")
		[ "$LAST" != "none can be read" ] || exit 1
		printf '%s' "$LAST"
		;;
	"release create") printf '%s\n' "$@" > "$ASKED" ;;
esac
`

// published runs publish.sh for tag after the release last, and returns what gh is asked to create.
func published(t *testing.T, tag, last string) (string, bool) {
	t.Helper()
	needs(t, "sh")
	dir := t.TempDir()
	programs := filepath.Join(dir, "bin")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "dist"), 0o750))
	require.NoError(t, os.MkdirAll(programs, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(programs, "gh"), []byte(fakeGh), 0o700)) //nolint:gosec // it is run
	require.NoError(t, os.WriteFile(filepath.Join(dir, "dist", "light.dmg"), nil, 0o600))
	asked := filepath.Join(dir, "asked")
	path := programs + string(os.PathListSeparator) + os.Getenv("PATH")

	_, failed := script(t, dir, "publish.sh", []string{"PATH=" + path, "LAST=" + last, "ASKED=" + asked}, tag)

	created, _ := os.ReadFile(asked)

	return string(created), failed
}

func TestAReleaseListsWhatChangedSinceTheLastOnePublished(t *testing.T) {
	created, failed := published(t, "v1.2.4", "v1.2.3")

	require.False(t, failed)
	assert.True(t, strings.HasPrefix(created, "release\ncreate\nv1.2.4\ndist/light.dmg\n"), created)
	assert.Contains(t, created, "--generate-notes\n--notes-start-tag\nv1.2.3\n")
	assert.NotContains(t, created, "--prerelease")
}

func TestTheFirstReleaseNamesNoneBeforeIt(t *testing.T) {
	created, failed := published(t, "v0.0.1", "")

	require.False(t, failed)
	assert.Contains(t, created, "--generate-notes\n")
	assert.NotContains(t, created, "--notes-start-tag")
}

func TestATagWithADashIsAPrerelease(t *testing.T) {
	created, failed := published(t, "v1.3.0-rc.1", "v1.2.3")

	require.False(t, failed)
	assert.Contains(t, created, "--notes-start-tag\nv1.2.3\n--prerelease\n")
}

func TestNothingIsPublishedWhereTheReleasesCannotBeRead(t *testing.T) {
	created, failed := published(t, "v1.2.4", "none can be read")

	assert.True(t, failed)
	assert.Empty(t, created)
}
