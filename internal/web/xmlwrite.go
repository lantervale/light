package web

import (
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/light/internal/webdom"
)

//nolint:gochecknoglobals // how XML escapes text and attribute values
var (
	xmlText  = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	xmlValue = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "\t", "&#9;", "\n", "&#10;",
		"\r", "&#13;")
)

// MarkupXML is n written as XML, or only what it holds, as the DOM
// says a node is serialised: every element closed, one that holds
// nothing in its start tag unless it is HTML's, and each element and
// attribute of a namespace under a prefix declared for it around it,
// the one it was written with where that still names its namespace,
// else one made for it (ns1, ns2…). What is written stands alone, so
// it starts in no namespace whatever n is in. prefix is the prefix an
// element was written or made with.
func MarkupXML(n *webdom.Node, outer bool, prefix func(*webdom.Node) string) string {
	w := xmlWriter{prefix: prefix, made: 1}
	declared := declarations{xmlAddress: {xmlPrefix}}
	if outer {
		w.node(n, "", declared)
	} else {
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			w.node(c, "", declared)
		}
	}
	return w.out.String()
}

type xmlWriter struct {
	out    strings.Builder
	prefix func(*webdom.Node) string
	// made numbers the next prefix made for a namespace none names.
	made int
}

// declarations are the prefixes declared for each namespace where an
// element is written, the nearest last.
type declarations map[string][]string

func (d declarations) copy() declarations {
	out := make(declarations, len(d))
	for space, prefixes := range d {
		out[space] = slices.Clone(prefixes)
	}
	return out
}

// preferred is the prefix to write a name of a namespace with: the one
// it has when that is declared for it, else the nearest declared.
func (d declarations) preferred(space, prefix string) (string, bool) {
	declared := d[space]
	if len(declared) == 0 {
		return "", false
	}
	if slices.Contains(declared, prefix) {
		return prefix, true
	}
	return declared[len(declared)-1], true
}

// generate makes a prefix for a namespace and declares it.
func (w *xmlWriter) generate(d declarations, space string) string {
	prefix := "ns" + strconv.Itoa(w.made)
	w.made++
	d[space] = append(d[space], prefix)
	return prefix
}

func (w *xmlWriter) node(n *webdom.Node, around string, declared declarations) {
	switch webdom.KindOf(n) {
	case webdom.KindText:
		w.out.WriteString(xmlText.Replace(webdom.Text(n)))
	case webdom.KindCDATA:
		w.out.WriteString(cdataOpen + webdom.Text(n) + "]]>")
	case webdom.KindInstruction:
		w.out.WriteString("<?" + webdom.TagName(n))
		if text := webdom.Text(n); text != "" {
			w.out.WriteString(" " + text)
		}
		w.out.WriteString("?>")
	case webdom.KindComment:
		w.out.WriteString("<!--" + webdom.Text(n) + "-->")
	case webdom.KindDoctype:
		w.out.WriteString("<!DOCTYPE " + webdom.TagName(n))
		public, system := attr(n, doctypePublic), attr(n, doctypeSystem)
		switch {
		case public != "":
			w.out.WriteString(` PUBLIC "` + public + `" "` + system + `"`)
		case system != "":
			w.out.WriteString(` SYSTEM "` + system + `"`)
		}
		w.out.WriteString(">")
	case webdom.KindDocument:
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			w.node(c, around, declared)
		}
	case webdom.KindElement:
		w.element(n, around, declared)
	}
}

// declares reports whether a declares the namespace of the names
// written without a prefix: browsers take any attribute called xmlns
// for it, whatever its own namespace.
func declares(space, prefix, local string) bool {
	return prefix == "" && local == xmlnsPrefix && (space == xmlnsAddress || space == "")
}

// record takes the prefixes n declares into declared and local, and
// tells the namespace n declares for names without a prefix.
func record(n *webdom.Node, declared declarations, local map[string]string) (string, bool) {
	fallback, has := "", false
	for a := range webdom.AttributesOf(n) {
		space, prefix, name := a.Namespace, a.Prefix, a.Local()
		switch {
		case declares(space, prefix, name):
			fallback, has = a.Value, true
		case space != xmlnsAddress || a.Value == xmlAddress || slices.Contains(declared[a.Value], name):
		default:
			declared[a.Value] = append(declared[a.Value], name)
			local[name] = a.Value
		}
	}
	return fallback, has
}

func (w *xmlWriter) element(n *webdom.Node, around string, declared declarations) {
	declared = declared.copy()
	local := map[string]string{}
	fallback, has := record(n, declared, local)
	space, name, ignore := webdom.NamespaceOf(n), webdom.TagName(n), has
	if around == space {
		if space == xmlAddress {
			name = xmlPrefix + ":" + webdom.TagName(n)
		}
		w.out.WriteString("<" + name)
	} else {
		name, around, ignore = w.start(n, around, declared, local, fallback, has)
	}
	w.attributes(n, declared, local, ignore)
	switch {
	case space == webdom.NamespaceHTML && webdom.FirstChild(n) == nil && voidElements[webdom.TagName(n)]:
		w.out.WriteString(" />")
		return
	case space != webdom.NamespaceHTML && webdom.FirstChild(n) == nil:
		w.out.WriteString("/>")
		return
	}
	w.out.WriteString(">")
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		w.node(c, around, declared)
	}
	w.out.WriteString("</" + name + ">")
}

// start writes the start of an element whose namespace is not the one
// around it: its name as it is written, the namespace what it holds is
// in, and whether its own declaration of one is left out.
func (w *xmlWriter) start(n *webdom.Node, around string, declared declarations, local map[string]string,
	fallback string, has bool) (string, string, bool) {
	space, prefix, name, ignore := webdom.NamespaceOf(n), w.prefix(n), webdom.TagName(n), false
	candidate, found := declared.preferred(space, prefix)
	if prefix == xmlnsPrefix {
		candidate, found = xmlnsPrefix, true
	}
	switch {
	case found:
		name = candidate + ":" + webdom.TagName(n)
		if has && fallback != xmlAddress {
			around = fallback
		}
		w.out.WriteString("<" + name)
	case prefix != "":
		if _, taken := local[prefix]; taken {
			prefix = w.generate(declared, space)
		} else {
			declared[space] = append(declared[space], prefix)
		}
		name = prefix + ":" + webdom.TagName(n)
		w.out.WriteString("<" + name + " xmlns:" + prefix + `="` + xmlValue.Replace(space) + `"`)
		if has {
			around = fallback
		}
	case !has || fallback != space:
		around, ignore = space, true
		w.out.WriteString("<" + name + ` xmlns="` + xmlValue.Replace(space) + `"`)
	default:
		around = space
		w.out.WriteString("<" + name)
	}
	return name, around, ignore
}

func (w *xmlWriter) attributes(n *webdom.Node, declared declarations, local map[string]string, ignore bool) {
	for a := range webdom.AttributesOf(n) {
		space, prefix, name := a.Namespace, a.Prefix, a.Local()
		candidate := ""
		switch {
		case declares(space, prefix, name):
			if ignore || a.Value == xmlAddress {
				continue
			}
		case space == xmlnsAddress:
			if kept, here := local[name]; a.Value == xmlAddress || (!here || kept != a.Value) &&
				slices.Contains(declared[a.Value], name) {
				continue
			}
			candidate = declared.candidate(space, prefix)
		case space != "":
			var found bool
			if candidate, found = declared.preferred(space, prefix); !found {
				candidate = w.generate(declared, space)
				w.out.WriteString(" xmlns:" + candidate + `="` + xmlValue.Replace(space) + `"`)
			}
		}
		w.out.WriteString(" ")
		if candidate != "" {
			w.out.WriteString(candidate + ":")
		}
		w.out.WriteString(name + `="` + xmlValue.Replace(a.Value) + `"`)
	}
}

// candidate is the prefix a declaration of a prefix is written with.
func (d declarations) candidate(space, prefix string) string {
	if prefix == xmlnsPrefix {
		return prefix
	}
	candidate, _ := d.preferred(space, prefix)
	return candidate
}

//nolint:gochecknoglobals // a constant set
var voidElements = map[string]bool{
	"area": true, "base": true, "basefont": true, "bgsound": true, "br": true, "col": true, "embed": true,
	"frame": true, "hr": true, "img": true, "input": true, "keygen": true, "link": true, "meta": true, "param": true,
	"source": true, "track": true, "wbr": true,
}

// InstructionTarget is the target of a processing instruction.
func InstructionTarget(n *webdom.Node) string {
	return webdom.TagName(n)
}
