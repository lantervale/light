package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// commandHere is a program of its own, in a module of its own, that go
// builds with args as light is built.
func commandHere(t *testing.T, args []string) {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":            "module a.test/light\n\ngo 1.27.0\n",
		"cmd/light/main.go": "package main\n\nvar ember string\n\nfunc main() { println(ember) }\n",
	}
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.CommandContext(t.Context(), "go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func TestABuildKeepsTheEmberItWasBuiltWithWhateverTheWorkspaceHoldsLater(t *testing.T) {
	const commit = "b185172d3e4f5a6b7c8d9e0f1a2b3c4d5e6f7a8b"
	bin := filepath.Join(t.TempDir(), "light")
	commandHere(t, buildArgs(bin, commit, true))

	b, err := buildOf(t.Context(), bin)

	if err != nil {
		t.Fatal(err)
	}
	if b.Ember != commit || !b.EmberModified || b.EmberFrom != "stamp" {
		t.Errorf("ember %q, modified %v, from %q: want the commit stamped at the build", b.Ember, b.EmberModified,
			b.EmberFrom)
	}
}

func TestAWorkspaceBuildWithoutAStampNamesNoEmber(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "light")
	commandHere(t, buildArgs(bin, "", false))

	b, err := buildOf(t.Context(), bin)

	if err != nil {
		t.Fatal(err)
	}
	if b.Ember != "" || b.EmberFrom != unstamped {
		t.Errorf("ember %q from %q: want none, as nothing says which it was", b.Ember, b.EmberFrom)
	}
}

func TestALightOnItsPinnedEmberIsBuiltWithoutAStamp(t *testing.T) {
	pinned := buildArgs("light", "", false)
	workspace := buildArgs("light", "abc", false)

	if slices.Contains(pinned, "-ldflags") {
		t.Errorf("the binary names its pinned ember by itself: %v", pinned)
	}
	if !slices.Contains(workspace, "-X main.ember=abc") {
		t.Errorf("a workspace's ember is stamped: %v", workspace)
	}
}

func TestTheStampIsReadAmongOtherFlags(t *testing.T) {
	for setting, want := range map[string]string{
		`"-X main.ember=abc"`:                "abc",
		`"-X main.ember=abc -X main.date=x"`: "abc",
		`"-s -w"`:                            "",
	} {
		if got, changed := stampedEmber(setting); got != want || changed {
			t.Errorf("%s reads %q, changed %v; want %q", setting, got, changed, want)
		}
	}
	if got, changed := stampedEmber(`"-X main.ember=abc-dirty"`); got != "abc" || !changed {
		t.Errorf("a changed ember reads %q, changed %v", got, changed)
	}
}
