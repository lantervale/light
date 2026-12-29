package app

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/webdriver"
)

// chromePrefix begins the names of the elements of light's own window,
// which no element of a page is known by.
const chromePrefix = "chrome-"

// chromed is what the chrome context knows of light's own window: the
// elements it named, by name and by node.
type chromed struct {
	byName map[string]*ui.Node
	names  map[*ui.Node]string
}

// SetContext makes the session's element commands those of the page or
// of light's own window.
func (d *Driver) SetContext(ctx context.Context, name string) error {
	return d.once(ctx, func() error {
		if _, err := d.window(); err != nil {
			return err
		}
		d.chrome.Store(name == webdriver.ContextChrome)
		return nil
	})
}

// Context is the session's context.
func (d *Driver) Context(ctx context.Context) (string, error) {
	name := webdriver.ContextContent
	err := d.once(ctx, func() error {
		if d.chrome.Load() {
			name = webdriver.ContextChrome
		}
		return nil
	})
	return name, err
}

// isChrome reports whether element is one of light's own window.
func isChrome(element string) bool { return strings.HasPrefix(element, chromePrefix) }

// noScript refuses a script in the chrome context: light's own window
// runs none.
func (d *Driver) noScript() error {
	if !d.chrome.Load() {
		return nil
	}
	return webdriver.Errorf(webdriver.UnsupportedOperation, "light's own window runs no script: "+
		"switch the context to content for the page's")
}

// isChromed reports whether the element commands for element are those
// of light's own window: the session's context is, or element is one of
// it. A page's element in the chrome context is no element of light's
// window, which the command then says.
func (d *Driver) isChromed(element string) bool { return d.chrome.Load() || isChrome(element) }

// chromeName is the name of n, given it the first time.
func (d *Driver) chromeName(n *ui.Node) string {
	if d.chromes.names == nil {
		d.chromes = chromed{byName: map[string]*ui.Node{}, names: map[*ui.Node]string{}}
	}
	if name, ok := d.chromes.names[n]; ok {
		return name
	}
	name := chromePrefix + strconv.Itoa(len(d.chromes.names)+1)
	d.chromes.names[n], d.chromes.byName[name] = name, n
	return name
}

// chromeNode is the element of light's window named element: no such
// element for a name never given, stale once it left the window.
func (d *Driver) chromeNode(s *Screen, element string) (*ui.Node, error) {
	n := d.chromes.byName[element]
	if n == nil {
		return nil, webdriver.Errorf(webdriver.NoSuchElement, "light's window has no element "+element)
	}
	top := n
	for top.Parent() != nil {
		top = top.Parent()
	}
	if top != s.doc.HTML() {
		return nil, webdriver.Errorf(webdriver.StaleElementReference, "the element left light's window")
	}
	return n, nil
}

// chromeMatcher is what a find in light's window matches, by CSS selector
// or tag name.
func chromeMatcher(by webdriver.Locator) (func(n *ui.Node) bool, error) {
	switch by.Using {
	case "css selector":
		list, err := css.ParseSelectors(by.Value)
		if err != nil || len(list) == 0 {
			return nil, webdriver.Errorf(webdriver.InvalidSelector, "no selector light reads: "+by.Value)
		}
		return func(n *ui.Node) bool {
			for _, sel := range list {
				if sel.Matches(n) {
					return true
				}
			}
			return false
		}, nil
	case "tag name":
		return func(n *ui.Node) bool { return n.TagName() == strings.ToLower(by.Value) }, nil
	}
	return nil, webdriver.Errorf(webdriver.InvalidArgument, "light's own window is found in by css selector or "+
		"tag name, not "+by.Using)
}

// chromeFind is FindElements in light's window: the elements under the
// one by.From names, else the whole window, again each frame for as long
// as wait while nothing is found.
func (d *Driver) chromeFind(ctx context.Context, by webdriver.Locator, wait time.Duration) ([]string, error) {
	matches, err := chromeMatcher(by)
	if err != nil {
		return nil, err
	}
	var found []string
	err = d.flowing(ctx, func(f *flow) {
		began := time.Now()
		var look func() error
		look = func() error {
			s, failed := d.window()
			if failed != nil {
				return failed
			}
			root, under := s.doc.HTML(), false
			if by.From != "" {
				if root, failed = d.chromeNode(s, by.From); failed != nil {
					return failed
				}
				under = true
			}
			found = found[:0]
			if !under && matches(root) {
				found = append(found, d.chromeName(root))
			}
			for n := range root.Descendants() {
				if !n.IsText() && matches(n) {
					found = append(found, d.chromeName(n))
				}
			}
			if len(found) == 0 && time.Since(began) < wait {
				f.frames(1)
				f.do(look)
			}
			return nil
		}
		f.do(look)
	})
	return found, err
}

// chromeReading reads an element of light's window.
func (d *Driver) chromeReading(ctx context.Context, element string, read func(s *Screen, n *ui.Node) error) error {
	return d.once(ctx, func() error {
		s, err := d.window()
		if err != nil {
			return err
		}
		n, err := d.chromeNode(s, element)
		if err != nil {
			return err
		}
		return read(s, n)
	})
}

// chromeShown reports whether n is laid out in light's window and
// visible there.
func chromeShown(s *Screen, n *ui.Node) bool {
	box, laid := s.doc.BoxOf(n)
	if !laid || box.W <= 0 && box.H <= 0 {
		return false
	}
	visibility, _ := css.ComputedValue(s.doc, n, "visibility")
	return visibility != "hidden" && visibility != "collapse"
}

// chromeText is the text n shows: its shown text nodes, a line between
// its blocks.
func chromeText(s *Screen, n *ui.Node) string {
	var b strings.Builder
	var walk func(n *ui.Node)
	walk = func(n *ui.Node) {
		if n.IsText() {
			b.WriteString(n.Text())
			return
		}
		if !chromeShown(s, n) {
			return
		}
		display, _ := css.ComputedValue(s.doc, n, "display")
		block := display != "" && !strings.HasPrefix(display, "inline") && display != "contents" || laidOutAsBlock(s, n)
		if block {
			b.WriteString("\n")
		}
		for _, c := range n.Children() {
			walk(c)
		}
		if block {
			b.WriteString("\n")
		}
	}
	walk(n)
	var lines []string
	for _, line := range strings.Split(b.String(), "\n") {
		if line = strings.Join(strings.Fields(line), " "); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

// laidOutAsBlock reports whether n is an item of a flex or a grid, which
// is laid out as a block whatever its display says.
func laidOutAsBlock(s *Screen, n *ui.Node) bool {
	p := n.Parent()
	if p == nil {
		return false
	}
	display, _ := css.ComputedValue(s.doc, p, "display")
	return strings.HasSuffix(display, "flex") || strings.HasSuffix(display, "grid")
}

// chromeRect is n's border box in light's window, in CSS pixels.
func chromeRect(s *Screen, n *ui.Node) webdriver.Rect {
	box, _ := s.doc.BoxOf(n)
	return webdriver.Rect{X: float64(box.X), Y: float64(box.Y), Width: float64(box.W), Height: float64(box.H)}
}

// chromeAim scrolls an element of light's window into view and gives
// its middle, to click: not interactable while it is not shown, or out
// of the window still.
func (d *Driver) chromeAim(f *flow, element string, at *geom.Vec2) {
	d.chromeReveal(f, element)
	f.do(func() error {
		s, err := d.window()
		if err != nil {
			return err
		}
		n, err := d.chromeNode(s, element)
		if err != nil {
			return err
		}
		box, _ := s.doc.BoxOf(n)
		if !chromeShown(s, n) || box.W <= 0 || box.H <= 0 {
			return webdriver.Errorf(webdriver.ElementNotInteractable, "the element is not shown")
		}
		*at = geom.V2(box.X+box.W/2, box.Y+box.H/2)
		if size := s.win.Size(); at.X < 0 || at.Y < 0 || at.X >= size.X || at.Y >= size.Y {
			return webdriver.Errorf(webdriver.ElementNotInteractable, "the element is out of light's window")
		}
		return nil
	})
}

// chromeReveal scrolls an element of light's window into view, and lets
// the frames that scroll it pass.
func (d *Driver) chromeReveal(f *flow, element string) {
	f.do(func() error {
		s, err := d.window()
		if err != nil {
			return err
		}
		n, err := d.chromeNode(s, element)
		if err == nil {
			s.doc.ScrollIntoView(n)
		}
		return err
	}).frames(2)
}

func (d *Driver) chromeClick(ctx context.Context, element string) error {
	return d.flowing(ctx, func(f *flow) {
		var at geom.Vec2
		d.chromeAim(f, element, &at)
		d.click(f, &at)
	})
}

func (d *Driver) chromeScreenshot(ctx context.Context, element string) ([]byte, error) {
	var picture []byte
	err := d.flowing(ctx, func(f *flow) {
		if element != "" {
			d.chromeReveal(f, element)
		}
		d.picturing(f, &picture, func(s *Screen) (geom.Rect, error) {
			if element == "" {
				size := s.win.Size()
				return geom.Rect{W: size.X, H: size.Y}, nil
			}
			n, err := d.chromeNode(s, element)
			if err != nil {
				return geom.Rect{}, err
			}
			box, _ := s.doc.BoxOf(n)
			return box, nil
		})
	})
	return picture, err
}

// chromeUnsupported refuses an element command light's window has no
// answer to.
func chromeUnsupported(what string) error {
	return webdriver.Errorf(webdriver.UnsupportedOperation, "light's own window has no "+what+
		" over WebDriver: switch the context to content for the page's")
}
