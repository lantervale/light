package release_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A build from a clean tree is stamped with its version, its commit and
// the commit's date, as a release is: light --version then names them,
// where it said "dirty" for a commit nobody gave it.
func TestABuildIsStampedWithItsCommitAndItsDate(t *testing.T) {
	needs(t, "sh", "git")
	dir := repo(t, "feat: one", "tag v0.2.0", "fix: two")
	sha, date := git(t, dir, "rev-parse", "HEAD"), git(t, dir, "log", "-1", "--format=%cI")
	out, failed := script(t, dir, "ldflags.sh", nil)
	if failed {
		t.Fatal(out)
	}
	for _, want := range []string{"-X main.version=0.2.0-1-g" + sha[:7], "-X main.commit=" + sha, "-X main.date=" + date} {
		if !strings.Contains(out, want) {
			t.Errorf("the flags %q lack %q", out, want)
		}
	}
	if strings.Contains(out, "dirty") {
		t.Errorf("a clean tree's flags say dirty: %q", out)
	}
}

// A tree with changes not committed says so in its version, and its
// commit is the one they were made on.
func TestABuildOfAChangedTreeSaysItIsDirty(t *testing.T) {
	needs(t, "sh", "git")
	dir := repo(t, "feat: one", "tag v0.2.0")
	sha := git(t, dir, "rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(dir, "file"), []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, failed := script(t, dir, "ldflags.sh", nil)
	if failed {
		t.Fatal(out)
	}
	if !strings.Contains(out, "-X main.version=0.2.0-dirty") || !strings.Contains(out, "-X main.commit="+sha) {
		t.Errorf("a changed tree's flags: %q", out)
	}
}

// The version alone, as the bundle names its folder.
func TestTheVersionAloneIsWhatTheBundleIsNamedAfter(t *testing.T) {
	needs(t, "sh", "git")
	dir := repo(t, "feat: one", "tag v0.2.0")
	out, failed := script(t, dir, "ldflags.sh", nil, "version")
	if failed || strings.TrimSpace(out) != "0.2.0" {
		t.Errorf("the version alone: %q", out)
	}
}
