//go:build gpu && v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// aHomeOfItsOwn is the environment of a light whose home, config and
// temporary folders are home's, its crash log's folder not named.
func aHomeOfItsOwn(home string) []string {
	temporary := filepath.Join(home, "tmp")

	return []string{
		"EMBER_CRASH_DIR=",
		"LIGHT_DIR=",
		"HOME=" + home,
		"USERPROFILE=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"AppData=" + filepath.Join(home, "AppData"),
		"TMPDIR=" + temporary,
		"TMP=" + temporary,
		"TEMP=" + temporary,
	}
}

// crashLogs are the crash logs under folder, by their path in it.
func crashLogs(t *testing.T, folder string) []string {
	t.Helper()

	var found []string
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() == "crash.log" {
			inside, _ := filepath.Rel(folder, path)
			found = append(found, inside)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return found
}

func TestTheRealLightWritesItsCrashLogInTheFolderGiven(t *testing.T) {
	home, given := t.TempDir(), t.TempDir()

	litWith(t, "--dir "+given, aHomeOfItsOwn(home)...)

	if got := crashLogs(t, given); len(got) != 1 || got[0] != "crash.log" {
		t.Errorf("the folder given holds the crash logs %q", got)
	}
	if got := crashLogs(t, home); len(got) != 0 {
		t.Errorf("the person's folders hold the crash logs %q", got)
	}
}

func TestTheRealLightDrivenWithNoFolderLeavesThePersonsCrashLog(t *testing.T) {
	home := t.TempDir()

	litWith(t, "", aHomeOfItsOwn(home)...)

	got := crashLogs(t, home)
	if len(got) != 1 {
		t.Fatalf("a driven light given no folder has its crash logs at %q", got)
	}

	temporary := filepath.Join("tmp", "light-*", "crash.log")
	if matched, _ := filepath.Match(temporary, got[0]); !matched {
		t.Errorf("a driven light given no folder has its crash log at %q", got[0])
	}
}

// ends asks the light of c to stop by the signal, and waits for its end.
func (c *client) ends(asked os.Signal) {
	c.t.Helper()
	if err := c.process.Process.Signal(asked); err != nil {
		c.t.Fatal(err)
	}

	ended := make(chan error, 1)
	go func() { ended <- c.process.Wait() }()
	select {
	case err := <-ended:
		if err != nil {
			c.t.Errorf("asked to stop by %v, light ends with %v", asked, err)
		}
	case <-time.After(5 * time.Second):
		c.t.Fatalf("asked to stop by %v, light goes on", asked)
	}
}

func TestTheRealLightAskedToStopKeepsItsFolderForAnErrorAlone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no signal that asks a program to stop")
	}

	for _, asked := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		for _, failed := range []bool{false, true} {
			home := t.TempDir()
			c := litWith(t, "", aHomeOfItsOwn(home)...)
			folders := filepath.Join(home, "tmp", "light-*")
			made, _ := filepath.Glob(folders)
			if len(made) != 1 {
				t.Fatalf("a driven light has the folders %q", made)
			}
			if failed {
				if err := os.WriteFile(filepath.Join(made[0], "errors.log"), []byte("an error"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			c.ends(asked)

			left, _ := filepath.Glob(folders)
			if kept := len(left) == 1; kept != failed {
				t.Errorf("asked to stop by %v, with an error written: %v, light leaves %q", asked, failed, left)
			}
		}
	}
}
