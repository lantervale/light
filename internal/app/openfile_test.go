package app //nolint:testpackage // the files opened are checked against the screen's tabs and pages

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lantervale/ember/platform"

	"github.com/lantervale/light/pkg/files"
)

// localSite is a folder holding a page with a picture beside it, a page
// below it, and a secret above it.
func localSite(t *testing.T) (string, string, string) {
	t.Helper()
	root := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	secret := write("secret.html", "<title>Secret</title>")
	tree := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18"><rect width="24" height="18"/></svg>`
	write("site/art/tree.svg", tree)
	below := write("site/notes/more.html", "<title>More</title>")
	page := write("site/index.html", `<title>Mine</title><img id="tree" src="art/tree.svg">`)
	return page, below, secret
}

// openAsked is the one Open dialog the screen asked and waits on.
func (s *shown) openAsked() *platform.FileDialog {
	s.t.Helper()
	if len(s.filesAsked) != 1 {
		s.t.Fatalf("%d Open dialogs asked", len(s.filesAsked))
	}
	for dialog := range s.filesAsked {
		return dialog
	}
	return nil
}

// failed is why the page the shown tab has at address failed, "" for
// one that did not.
func (s *shown) failed(address string) string {
	s.t.Helper()
	page := s.session().pages[address]
	if page == nil {
		s.t.Fatalf("no page at %s", address)
	}
	if page.Err == nil {
		return ""
	}
	return page.Err.Error()
}

func TestAFileChosenInTheOpenDialogOpensWithWhatIsBesideIt(t *testing.T) {
	page, below, _ := localSite(t)
	s := show(t)
	s.openFile()
	s.openAsked().Answer(page, below)
	address := files.Address(page)
	s.until("the file's page", func() bool {
		shown := s.session().pages[address]
		return shown != nil && shown.Doc != nil
	})
	if got := s.failed(address); got != "" {
		t.Fatalf("the file failed: %s", got)
	}
	doc := s.session().pages[address].Doc
	s.until("its picture, beside it", func() bool {
		r := box(t, doc, "tree")
		return r.W == 24 && r.H == 18
	})
	if len(s.browser.Tabs) != 2 || s.browser.Tab().Current() != address {
		t.Fatalf("%d tabs, the shown one at %s", len(s.browser.Tabs), s.browser.Tab().Current())
	}
	if behind := s.browser.Tabs[1].Current(); behind != files.Address(below) {
		t.Fatalf("the second file opened at %s", behind)
	}
	if len(s.filesAsked) != 0 {
		t.Fatal("the dialog answered still waits")
	}
}

func TestOnlyTheFolderOfAFileTheyChoseIsOpened(t *testing.T) {
	page, _, secret := localSite(t)
	s := show(t)
	s.OpenTyped(files.Address(page))
	s.until("the typed file", func() bool { return s.session().pages[files.Address(page)] != nil })
	if got := s.failed(files.Address(page)); got != "" {
		t.Fatalf("the typed file failed: %s", got)
	}
	s.visit(files.Address(secret))
	if got := s.failed(files.Address(secret)); !strings.Contains(got, "not within a folder you opened a file of") {
		t.Fatalf("a file above the folder chosen: %q", got)
	}
}

func TestAPageOfTheWebOpensNoFile(t *testing.T) {
	page, _, _ := localSite(t)
	address := files.Address(page)
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<title>Web</title><a id="go" href="`+address+`">mine</a>`),
	})
	s := show(t)
	s.chooseFile(page)
	s.visit(srv.URL + "/")
	s.linked(address)
	s.until("the link's answer", func() bool { return s.session().pages[address] != nil })
	if got := s.failed(address); !strings.Contains(got, "a page of the web opens no file of this machine") {
		t.Fatalf("a web page's link to a file chosen: %q", got)
	}
}
