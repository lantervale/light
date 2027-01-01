package web

import (
	"errors"
	"io/fs"
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui"
)

// madeFont is the scheme of the address a font that a script made has in light's own sheet for them: nothing
// is ever asked for there.
const madeFont = "light-font:"

// MadeFontAddress is the address of the font a script made that is called id.
func MadeFontAddress(id int) string { return madeFont + strconv.Itoa(id) }

// MadeFonts gives the font a script made, by its number: what it holds, or what waits for it off the frame. It
// is called on the frame, and does not wait.
type MadeFonts func(id int) (held []byte, wait func() ([]byte, error))

// ShowFonts has the page's text drawn with the fonts its scripts make, which made gives.
func (t *Tree) ShowFonts(made MadeFonts) { t.scriptFonts = made }

var errNoMadeFont = errors.New("no script of the page made this font")

// fontMade is the font a script made at address, and whether address is of one.
func (b *builder) fontMade(address string) ([]byte, func() ([]byte, error), bool) {
	number, made := strings.CutPrefix(address, madeFont)
	if !made {
		return nil, nil, false
	}

	id, err := strconv.Atoi(number)
	if err != nil || b.tree == nil || b.tree.scriptFonts == nil {
		return nil, func() ([]byte, error) { return nil, errNoMadeFont }, true
	}
	held, wait := b.tree.scriptFonts(id)

	return held, wait, true
}

// ReadFont is why data is no font that light draws, nil where it is one.
func ReadFont(data []byte) error {
	const file = "font"
	doc := ui.NewDocument(ui.Defaults(), ui.FontFace(file, oneFile(data), file))
	if warnings := doc.Warnings(); len(warnings) > 0 {
		return warnings[0]
	}

	return nil
}

// oneFile is a file system whose every file holds the same.
type oneFile []byte

func (oneFile) Open(string) (fs.File, error) { return nil, fs.ErrNotExist }

func (f oneFile) ReadFile(string) ([]byte, error) { return f, nil }
