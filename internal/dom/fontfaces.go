package dom

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/fetch"
)

// The fonts the page's scripts make (FontFace). Each has a number, and those added to document.fonts are the
// @font-face rules of one sheet of light's own, which name them by it. ember then asks for one as for any other
// font, once a text needs it, and is given its bytes.

// madeFonts are those fonts, and that sheet.
type madeFonts struct {
	// made is read by what waits for a font, off the frame.
	sync.Mutex

	made []*madeFont
	// rules are the @font-face rules of the sheet, by the family or the font each is for, in the order of
	// places. sheet is nil before the first, and behind says that it does not say them yet.
	rules  map[string]string
	places []string
	sheet  *ui.Sheet
	behind bool
	// loading is how many of those added are on their way.
	loading int
	// sought are those whose local() fonts are being looked for, and answered those of them that the machine
	// lacks, which ember has not let go of yet.
	sought, answered []int
}

// madeFont is one of them: over is closed once it has its bytes, or why it has none, wanted says that a text
// needs it, and noLocal that the machine has none of the local() fonts it names first.
type madeFont struct {
	over    chan struct{}
	wanted  bool
	noLocal bool
	data    []byte
	err     error
}

// fontWait is how long a text waits for a font that a script made and that is still on its way.
const fontWait = 30 * time.Second

var (
	errFontLost = errors.New("its font did not come")
	errFontLate = errors.New("its font did not come in time")
)

// faceOps are the operations FontFace is made of.
func (r *Runtime) faceOps() {
	r.tree.ShowFonts(r.fontMade)

	r.ops["faceMade"] = func(arguments) (any, error) {
		r.faces.Lock()
		defer r.faces.Unlock()
		r.faces.made = append(r.faces.made, &madeFont{over: make(chan struct{})})

		return len(r.faces.made) - 1, nil
	}
	r.ops["faceRead"] = func(a arguments) (any, error) {
		data, _ := a[1].([]byte)

		return r.fontCame(int(a.number(0)), append([]byte{}, data...)), nil
	}
	r.ops["faceLost"] = func(a arguments) (any, error) {
		r.settleFont(int(a.number(0)), nil, errFontLost)

		return nothing()
	}
	r.ops["faceAsked"] = func(a arguments) (any, error) {
		r.askFont(int(a.number(0)), a.text(1))

		return nothing()
	}
	r.ops["faceNeeded"] = func(a arguments) (any, error) {
		r.faces.Lock()
		defer r.faces.Unlock()

		return r.faces.made[int(a.number(0))].wanted, nil
	}
	r.ops["faceSought"] = func(a arguments) (any, error) {
		id := int(a.number(0))
		r.faces.sought = append(r.faces.sought, id)
		r.fonts.waited = true
		r.ruleFont(soughtAs(id), a.text(1))
		r.fresh()
		r.doc.LoadFonts([]string{soughtAs(id)}, plainWeight, false, soughtText)

		return nothing()
	}
	r.ops["faceShown"] = func(a arguments) (any, error) {
		r.ruleFont(strconv.Itoa(int(a.number(0))), a.text(1))
		r.faces.loading = int(a.number(2))
		r.fonts.waited = true

		return nothing()
	}
}

// fontCame gives the font id its bytes, and reports whether they are a font.
func (r *Runtime) fontCame(id int, data []byte) bool {
	if web.ReadFont(data) != nil {
		return false
	}
	r.settleFont(id, data, nil)

	return true
}

func (r *Runtime) settleFont(id int, data []byte, why error) {
	r.faces.Lock()
	defer r.faces.Unlock()

	made := r.faces.made[id]
	select {
	case <-made.over:
	default:
		made.data, made.err = data, why
		close(made.over)
	}
}

// askFont asks for the font id at address, as a page does for one of its sheets that names where it is: of
// another origin only where that shares it. Scripts are told whether it is one.
func (r *Runtime) askFont(id int, address string) {
	r.loaded.asked--
	request := r.loaded.asked
	asking := Request{
		Method:      methodGet,
		Address:     r.resolve(address),
		Mode:        string(fetch.ModeCORS),
		Credentials: string(fetch.CredentialsSameOrigin),
		Font:        true,
	}

	came := func(answer Response) {
		delete(r.requests, request)
		is := answer.Err == nil && answer.Status >= 200 && answer.Status <= 299 && r.fontCame(id, answer.Body)
		r.enter("faceCame", id, is)
	}

	if strings.HasPrefix(asking.Address, objectScheme+":") {
		answer := r.objectAnswer(asking)
		r.waiting = append(r.waiting, func() { came(answer) })
		return
	}
	r.requests[request] = r.request(asking, came)
}

// ruleFont has the page draw with rule, the @font-face called name, and no longer with it where it is "".
func (r *Runtime) ruleFont(name, rule string) {
	f := &r.faces
	said, had := f.rules[name]
	if said == rule {
		return
	}

	switch {
	case rule == "":
		delete(f.rules, name)
		f.places = slices.DeleteFunc(f.places, func(place string) bool { return place == name })
	case !had:
		f.places = append(f.places, name)
	}
	if rule != "" {
		if f.rules == nil {
			f.rules = map[string]string{}
		}
		f.rules[name] = rule
	}
	f.behind = true
	r.sheets.changes++
}

// writeFonts has the sheet of the fonts say their rules, once for all that changed since it last did.
func (r *Runtime) writeFonts() {
	f := &r.faces
	if !f.behind {
		return
	}
	f.behind = false

	rules := make([]string, len(f.places))
	for i, name := range f.places {
		rules[i] = f.rules[name]
	}
	text := strings.Join(rules, "\n")
	if f.sheet == nil {
		f.sheet = css.InsertSheet(r.doc, nil, text)
		return
	}
	css.Replace(f.sheet, text)
}

// soughtText is a text that needs a font, and plainWeight the weight it is asked in.
const (
	soughtText  = "a"
	plainWeight = 400
)

// soughtAs is the family that the font id has while its local() fonts are looked for.
func soughtAs(id int) string { return "light-font:" + strconv.Itoa(id) }

// lookForFonts tells scripts which of the faces sought are fonts of the machine's. ember tries a face's local()
// fonts before it waits for its file, so a file waited for says that the machine has none of them.
func (r *Runtime) lookForFonts() {
	r.faces.answered = slices.DeleteFunc(r.faces.answered, r.soughtOver)

	sought := r.faces.sought
	r.faces.sought = nil
	for _, id := range sought {
		switch {
		case r.lacksLocal(id):
			r.faces.answered = append(r.faces.answered, id)
			r.enter("faceCame", id, false)
		case r.soughtOver(id):
			r.enter("faceCame", id, true)
		default:
			r.faces.sought = append(r.faces.sought, id)
		}
	}
}

// soughtOver reports whether ember is done with the font id as it is looked for, whose rule then goes.
func (r *Runtime) soughtOver(id int) bool {
	if !r.doc.FontsReady([]string{soughtAs(id)}, plainWeight, false, soughtText) {
		return false
	}
	r.ruleFont(soughtAs(id), "")

	return true
}

func (r *Runtime) lacksLocal(id int) bool {
	r.faces.Lock()
	defer r.faces.Unlock()

	return r.faces.made[id].noLocal
}

// fontMade gives the font id to ember, or what waits for it: a script's own load of it, which the text that
// needs it begins.
func (r *Runtime) fontMade(id int) ([]byte, func() ([]byte, error)) {
	r.faces.Lock()
	defer r.faces.Unlock()
	if id < 0 || id >= len(r.faces.made) {
		return nil, func() ([]byte, error) { return nil, errFontLost }
	}

	made := r.faces.made[id]
	if !made.wanted {
		made.wanted = true
		r.land(func() { r.enter("faceWanted", id) })
	}
	select {
	case <-made.over:
		if made.err == nil {
			return made.data, nil
		}
	default:
	}

	return nil, func() ([]byte, error) {
		r.faces.Lock()
		made.noLocal = true
		r.faces.Unlock()

		select {
		case <-made.over:
			return made.data, made.err
		case <-time.After(fontWait):
			return nil, errFontLate
		}
	}
}
