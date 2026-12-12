package files //nolint:testpackage // the mapping of each system is tried on every system

import (
	"net/url"
	"testing"
)

func TestAFilesAddressKeepsItsDriveOnWindowsAndItsRootElsewhere(t *testing.T) {
	for _, c := range []struct {
		system, path, address string
	}{
		{"windows", `C:\Users\me\site\index.html`, "file:///C:/Users/me/site/index.html"},
		{"windows", `c:\Users\me\a b.html`, "file:///c:/Users/me/a%20b.html"},
		{"windows", `\\server\share\page.html`, "file://server/share/page.html"},
		{"darwin", "/Users/me/site/index.html", "file:///Users/me/site/index.html"},
		{"linux", "/home/me/a b.html", "file:///home/me/a%20b.html"},
	} {
		onWindows := c.system == windows
		if got := address(c.path, onWindows); got != c.address {
			t.Errorf("on %s, %s is addressed %s, want %s", c.system, c.path, got, c.address)
		}
		at, err := url.Parse(c.address)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := pathOf(at, onWindows); !ok || got != c.path {
			t.Errorf("on %s, %s names %q (%v), want %s", c.system, c.address, got, ok, c.path)
		}
	}
}

func TestAFilesAddressWrittenOtherwiseStillNamesItsPath(t *testing.T) {
	for _, c := range []struct {
		system, address, path string
		named                 bool
	}{
		{"windows", "file://C:/Users/me/page.html", `C:\Users\me\page.html`, true},
		{"windows", "file://localhost/C:/Users/me/page.html", `C:\Users\me\page.html`, true},
		{"windows", "file:///Users/me/page.html", `\Users\me\page.html`, true},
		{"darwin", "file://localhost/Users/me/page.html", "/Users/me/page.html", true},
		{"darwin", "https://example.test/page.html", "", false},
		{"windows", "file:///", `\`, true},
		{"windows", "file:", "", false},
	} {
		at, err := url.Parse(c.address)
		if err != nil {
			t.Fatal(err)
		}
		got, named := pathOf(at, c.system == windows)
		if named != c.named || got != c.path {
			t.Errorf("on %s, %s names %q (%v), want %q (%v)", c.system, c.address, got, named, c.path, c.named)
		}
	}
}
