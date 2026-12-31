package web

import (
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

// Held is the answer a data: address holds, false for one that is not well written.
func Held(address string) (*fetch.Answer, bool) {
	media, data, held := content.Data(address)
	if !held {
		return nil, false
	}

	address, _, _ = strings.Cut(address, "#")
	return &fetch.Answer{
		Address: address,
		Status:  http.StatusOK,
		Header:  http.Header{typeHeader: {media}},
		Body:    data,
	}, true
}

// HeldSheet is the text of the sheet a data: address holds, false for one that is not well written. A
// type other than CSS's holds an empty one, but in a page in quirks mode.
func HeldSheet(address string, quirks bool) (string, bool) {
	answer, held := Held(address)
	if !held {
		return "", false
	}
	media, _, _ := mime.ParseMediaType(answer.Header.Get(typeHeader))
	if media != cssType && !quirks {
		return "", true
	}
	return cut(answer.Code()), true
}
