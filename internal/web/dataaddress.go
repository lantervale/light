package web

import (
	"errors"
	"mime"
	"net/http"
	"strings"

	"github.com/lantervale/light/pkg/content"
	"github.com/lantervale/light/pkg/fetch"
)

// dataScheme starts an address that holds what it stands for.
const dataScheme = "data:"

// cssType is the type of a sheet, and typeHeader the header an answer says its type in.
const (
	cssType    = "text/css"
	typeHeader = "Content-Type"
)

// breaks writes the line breaks and the tabs of a data: address as Chrome does, which keeps them.
var breaks = strings.NewReplacer("\n", "%0A", "\r", "%0D", "\t", "%09") //nolint:gochecknoglobals // a table

// Embedded is ref as the data: address it is, false for another reference.
func Embedded(ref string) (string, bool) {
	ref = strings.TrimSpace(ref)
	if len(ref) < len(dataScheme) || !strings.EqualFold(ref[:len(dataScheme)], dataScheme) {
		return "", false
	}
	return dataScheme + breaks.Replace(ref[len(dataScheme):]), true
}

var errNotHeld = errors.New("its data: address is not well written")

// Held is the answer a data: address holds, an error for one that is not well written.
func Held(address string) (*fetch.Answer, error) {
	media, data, held := content.Data(address)
	if !held {
		return nil, errNotHeld
	}

	address, _, _ = strings.Cut(address, "#")
	return &fetch.Answer{
		Address: address,
		Status:  http.StatusOK,
		Header:  http.Header{typeHeader: {media}},
		Body:    data,
	}, nil
}

// HeldSheet is the text of the sheet a data: address holds, an error for one that is not well written
// or is not what integrity says. A type other than CSS's holds an empty one, but in a page in quirks
// mode.
func HeldSheet(address, integrity string, quirks bool) (string, error) {
	answer, err := Held(address)
	if err != nil {
		return "", err
	}
	if err = CheckIntegrity(integrity, answer.Body); err != nil {
		return "", err
	}
	media, _, _ := mime.ParseMediaType(answer.Header.Get(typeHeader))
	if media != cssType && !quirks {
		return "", nil
	}
	return cut(answer.Code()), nil
}
