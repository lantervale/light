//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the driver is checked against the screens it drives

import (
	"testing"

	"github.com/lantervale/light/pkg/webdriver"
)

// The page and light's window keep their elements apart: a page's is no
// element in the chrome context, its scripts do not run there, and back
// in content the page is found and run as before.
func TestThePageAndLightsWindowKeepTheirElementsApart(t *testing.T) {
	d, _ := drivenAt(t, "/")
	count := d.find("#count")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	d.fails(webdriver.NoSuchElement, "GET", "/{s}/element/"+count+"/text", "")
	d.fails(webdriver.NoSuchElement, "POST", "/{s}/element", `{"using":"css selector","value":"#count"}`)
	d.fails(webdriver.UnsupportedOperation, "POST", "/{s}/execute/sync", `{"script":"return 1","args":[]}`)
	tabs := d.chromeElement("#tabs")

	d.ok("POST", "/{s}/light/context", `{"context":"content"}`)
	if again := d.find("#count"); again != count {
		t.Errorf("the page's element is %q again, was %q", again, count)
	}
	if got := d.run(`return 1 + 1`); got != "2" {
		t.Errorf("a script back in content gives %s", got)
	}
	if tag := d.text("/{s}/element/" + tabs + "/name"); tag != "nav" {
		t.Errorf("an element of light's window found before reads %q in content", tag)
	}
}
