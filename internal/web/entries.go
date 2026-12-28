package web

import (
	"bytes"
	"crypto/rand"
	"net/url"
	"strings"

	"golang.org/x/net/html/charset"
	"golang.org/x/text/encoding"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/fetch"
)

// Entry is a name a form sends and its value, a text or a file.
type Entry struct {
	Name, Value string
	File        *File
}

// File is a file a form sends.
type File struct {
	Name, Type string
	Body       []byte
}

// text is what e says where only text goes: its value, or the name of
// its file.
func (e Entry) text() string {
	if e.File != nil {
		return e.File.Name
	}
	return e.Value
}

// writer writes a form's entries in the encoding the form is sent in.
type writer struct {
	charset string
	in      encoding.Encoding
}

// Charset is the encoding form is sent in: the first its accept-charset
// names, else its page's.
func (t *Tree) Charset(form *ui.Node) string { return t.b.writerOf(form).charset }

func (b *builder) writerOf(form *ui.Node) writer {
	labels := []string{b.charset}
	if accepted, says := form.Attr("accept-charset"); says && strings.TrimSpace(accepted) != "" {
		labels = strings.Fields(strings.ReplaceAll(accepted, ",", " "))
	}

	for _, label := range labels {
		in, name := charset.Lookup(label)
		if in == nil {
			continue
		}
		if strings.HasPrefix(name, "utf-16") || name == "replacement" {
			break
		}
		return writer{charset: encodingName(name), in: in}
	}

	return writer{charset: encodingName("utf-8"), in: encoding.Nop}
}

// encoded is text in the form's encoding: a character it has none for is
// a character reference.
func (w writer) encoded(text string) string {
	if w.in == encoding.Nop {
		return text
	}

	encoder := encoding.HTMLEscapeUnsupported(w.in.NewEncoder())
	out, err := encoder.String(text)
	if err != nil {
		return text
	}
	return out
}

// line is text as a form sends it: each of its lines ended as the
// network ends them, in the form's encoding.
func (w writer) line(text string) string { return w.encoded(lines(text)) }

// lines is a text of several lines, each ended as the network ends
// them.
func lines(text string) string {
	ended := strings.NewReplacer("\r\n", "\r\n", "\r", "\r\n", "\n", "\r\n")
	return ended.Replace(text)
}

// query is the entries as the query of an address has them.
func (w writer) query(entries []Entry) string {
	pairs := make([]string, 0, len(entries))
	for _, e := range entries {
		name := url.QueryEscape(w.line(e.Name))
		value := url.QueryEscape(w.line(e.text()))
		pairs = append(pairs, name+"="+value)
	}
	return strings.Join(pairs, "&")
}

func (w writer) plain(entries []Entry) string {
	var out strings.Builder
	for _, e := range entries {
		out.WriteString(w.line(e.Name) + "=" + w.line(e.text()) + "\r\n")
	}
	return out.String()
}

// parts is the entries as multipart/form-data, and its whole type, which
// names the line between them.
func (w writer) parts(entries []Entry) ([]byte, string) {
	quoted := strings.NewReplacer("\r", "%0D", "\n", "%0A", `"`, "%22")
	boundary := "----lightFormBoundary" + rand.Text()

	var out bytes.Buffer
	for _, e := range entries {
		name := quoted.Replace(w.line(e.Name))
		out.WriteString("--" + boundary + "\r\n")
		out.WriteString(`Content-Disposition: form-data; name="` + name + `"`)

		if e.File == nil {
			out.WriteString("\r\n\r\n" + w.line(e.Value) + "\r\n")
			continue
		}

		kind := e.File.Type
		if kind == "" {
			kind = "application/octet-stream"
		}
		out.WriteString(`; filename="` + quoted.Replace(w.encoded(e.File.Name)) + `"` + "\r\n")
		out.WriteString("Content-Type: " + kind + "\r\n\r\n")
		out.Write(e.File.Body)
		out.WriteString("\r\n")
	}
	out.WriteString("--" + boundary + "--\r\n")

	return out.Bytes(), multipart + "; boundary=" + boundary
}

// form is what a POST of the entries carries in the type kind.
func (w writer) form(kind string, entries []Entry) *fetch.Form {
	switch kind {
	case multipart:
		body, whole := w.parts(entries)
		return &fetch.Form{Type: whole, Body: body}
	case plainText:
		return &fetch.Form{Type: plainText, Body: []byte(w.plain(entries))}
	}
	return &fetch.Form{Type: urlencoded, Body: []byte(w.query(entries))}
}
