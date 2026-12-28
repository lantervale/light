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
	// module version the binary names, "stamp" for an ember of the
	// workspace, written in the binary as it was built, unstamped when
	// nothing says which ember it was. A report of before 28 December
	// 2026 may say "workspace": the commit there was the workspace's when
	// the bench ran.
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

// unstamped is where the ember of a workspace build comes from when the
// build did not stamp it.
const unstamped = "not stamped: build it with task bench:build"

// buildOf reads what bin was built from: go version -m for light's
// commit and ember's version, or the ember commit its build stamped when
// it was the workspace's.
func buildOf(ctx context.Context, bin string) (Build, error) {
	b := Build{Path: bin}
	out, err := exec.CommandContext(ctx, "go", "version", "-m", bin).Output()
	if err != nil {
		return b, err
	}
	info := parseBuildInfo(string(out))
	b.Light, b.LightModified, b.Ember = info.revision, info.modified, info.ember
	b.EmberFrom = "binary"

	if b.Ember == "" || b.Ember == "(devel)" {
		b.Ember, b.EmberModified = info.stamped, info.stampedChanged
		b.EmberFrom = "stamp"
		if b.Ember == "" {
			b.EmberFrom = unstamped
		}
	}

	return b, nil
}

// buildInfo is what go version -m says of a binary: light's vcs.revision
// and vcs.modified, ember's version among the dependencies, and the ember
// commit stamped in it with whether that ember had changes.
type buildInfo struct {
	revision       string
	modified       bool
	ember          string
	stamped        string
	stampedChanged bool
}

// parseBuildInfo reads go version -m's lines.
func parseBuildInfo(text string) buildInfo {
	var info buildInfo
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if setting, isSetting := strings.CutPrefix(line, "build\t"); isSetting {
			info.readSetting(setting)
			continue
		}

		fields := strings.Fields(line)
		if len(fields) >= 3 && fields[0] == "dep" && fields[1] == "github.com/lantervale/ember" {
			info.ember = fields[2]
		}
	}

	return info
}

// readSetting reads one setting of the build, as vcs.modified=true.
func (info *buildInfo) readSetting(setting string) {
	key, value, _ := strings.Cut(setting, "=")
	switch key {
	case "vcs.revision":
		info.revision = value
	case "vcs.modified":
		info.modified = setting == "vcs.modified=true"
	case "-ldflags":
		info.stamped, info.stampedChanged = stampedEmber(value)
	}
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
