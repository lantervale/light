package webdom_test

import (
	"testing"

	"github.com/lantervale/ember/dom"

	"github.com/lantervale/light/internal/webdom"
)

func TestANodeKeepsItsPageAndItsRecordApart(t *testing.T) {
	n := webdom.NewElementNS(webdom.NamespaceHTML, "a")
	page, record := &struct{ name string }{"page"}, &struct{ name string }{"record"}

	if webdom.PageOf(n) != nil || webdom.RecordOf(n) != nil {
		t.Error("a new node keeps something")
	}

	webdom.SetPage(n, page)
	webdom.SetRecord(n, record)
	if webdom.PageOf(n) != any(page) || webdom.RecordOf(n) != any(record) {
		t.Errorf("it keeps %v and %v", webdom.PageOf(n), webdom.RecordOf(n))
	}

	webdom.SetPage(n, nil)
	if webdom.PageOf(n) != nil || webdom.RecordOf(n) != any(record) {
		t.Errorf("without its page it keeps %v and %v", webdom.PageOf(n), webdom.RecordOf(n))
	}

	webdom.SetRecord(n, nil)
	if dom.RefOf(n) != nil {
		t.Error("with nothing left to keep, something stays on the node")
	}
}

func TestAnElementKeepsItsPrefixThroughAllElseThatIsKept(t *testing.T) {
	n := webdom.NewElementNS("urn:p", "a")

	webdom.SetPrefix(n, "p")
	webdom.SetPage(n, &struct{ name string }{"page"})
	webdom.SetPage(n, nil)
	webdom.SetRecord(n, nil)
	if got := webdom.Prefix(n); got != "p" {
		t.Errorf("its prefix is %q", got)
	}
	if got := webdom.Prefix(webdom.CopyOf(n)); got != "p" {
		t.Errorf("its copy's is %q", got)
	}

	webdom.SetPrefix(n, "")
	if dom.RefOf(n) != nil {
		t.Error("with nothing left to keep, something stays on the node")
	}
}
