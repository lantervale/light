package main

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Build is what a light binary was built from: its path, light's commit
// and whether its tree was modified, and ember's.
type Build struct {
	Path          string `json:"path"`
	Light         string `json:"light"`
	LightModified bool   `json:"lightModified"`
	Ember         string `json:"ember"`
	EmberModified bool   `json:"emberModified"`
	// EmberFrom says where ember's commit was read: "binary" for a
	// module version the binary names, "workspace" for the ember beside
	// light, which the binary names as (devel).
	EmberFrom string `json:"emberFrom"`
}

// Provenance is what a report's numbers were measured with and on.
type Provenance struct {
	At        time.Time        `json:"at"`
	Machine   string           `json:"machine"`
	OS        string           `json:"os"`
	Arch      string           `json:"arch"`
	Go        string           `json:"go"`
	LoadBegin string           `json:"loadBegin"`
	LoadEnd   string           `json:"loadEnd"`
	HiddenFPS string           `json:"hiddenFPS"`
	Runs      int              `json:"runs"`
	Builds    map[string]Build `json:"builds"`
}

// buildOf reads what bin was built from: go version -m for light's
// commit and ember's version, the workspace's ember when the binary
// names none.
func buildOf(ctx context.Context, root, bin string) (Build, error) {
	b := Build{Path: bin}
	out, err := exec.CommandContext(ctx, "go", "version", "-m", bin).Output()
	if err != nil {
		return b, err
	}
	info := parseBuildInfo(string(out))
	b.Light, b.LightModified, b.Ember = info.revision, info.modified, info.ember
	b.EmberFrom = "binary"

	if b.Ember == "" || b.Ember == "(devel)" {
		ember, emberErr := emberDir(ctx, root)
		if emberErr != nil {
			return b, emberErr
		}
		b.Ember, b.EmberModified = gitState(ctx, ember)
		b.EmberFrom = "workspace"
	}

	return b, nil
}

// buildInfo is what go version -m says of a binary: light's vcs.revision
// and vcs.modified, and ember's version among the dependencies.
type buildInfo struct {
	revision string
	modified bool
	ember    string
}

// parseBuildInfo reads go version -m's lines.
func parseBuildInfo(text string) buildInfo {
	var info buildInfo
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch {
		case fields[0] == "build" && strings.HasPrefix(fields[1], "vcs.revision="):
			info.revision = strings.TrimPrefix(fields[1], "vcs.revision=")
		case fields[0] == "build" && fields[1] == "vcs.modified=true":
			info.modified = true
		case fields[0] == "dep" && fields[1] == "github.com/lantervale/ember" && len(fields) >= 3:
			info.ember = fields[2]
		}
	}

	return info
}

// gitState is the commit checked out in dir and whether its tree has
// changes; "" when dir is no git checkout.
func gitState(ctx context.Context, dir string) (string, bool) {
	head, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", false
	}
	status, err := exec.CommandContext(ctx, "git", "-C", dir, "status", "--porcelain").Output()
	if err != nil {
		return strings.TrimSpace(string(head)), false
	}

	return strings.TrimSpace(string(head)), len(strings.TrimSpace(string(status))) > 0
}

// machine names the machine: its host name and, on macOS, its chip.
func machine(ctx context.Context) string {
	host, _ := os.Hostname()
	chip, err := exec.CommandContext(ctx, "sysctl", "-n", "machdep.cpu.brand_string").Output()
	if err != nil {
		return host
	}

	return host + " (" + strings.TrimSpace(string(chip)) + ")"
}

// loadAverage is the machine's load average, as the system prints it;
// "" where it cannot be read.
func loadAverage(ctx context.Context) string {
	if runtime.GOOS == "darwin" {
		out, err := exec.CommandContext(ctx, "sysctl", "-n", "vm.loadavg").Output()
		if err == nil {
			return strings.Trim(strings.TrimSpace(string(out)), "{} ")
		}
	}
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return ""
	}

	return strings.Join(fields[:3], " ")
}
