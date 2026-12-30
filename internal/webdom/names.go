package webdom

// The elements of HTML that light treats apart, by name.
const (
	A        = "a"
	Audio    = "audio"
	B        = "b"
	Base     = "base"
	Bdi      = "bdi"
	Big      = "big"
	Body     = "body"
	Br       = "br"
	Button   = "button"
	Canvas   = "canvas"
	Code     = "code"
	Em       = "em"
	Embed    = "embed"
	Fieldset = "fieldset"
	Font     = "font"
	Form     = "form"
	Head     = "head"
	I        = "i"
	Iframe   = "iframe"
	Img      = "img"
	Input    = "input"
	Link     = "link"
	Meta     = "meta"
	Nobr     = "nobr"
	Object   = "object"
	Output   = "output"
	Picture  = "picture"
	S        = "s"
	Script   = "script"
	Select   = "select"
	Small    = "small"
	Source   = "source"
	Span     = "span"
	Strike   = "strike"
	Strong   = "strong"
	Style    = "style"
	Summary  = "summary"
	Svg      = "svg"
	Td       = "td"
	Template = "template"
	Textarea = "textarea"
	Th       = "th"
	Title    = "title"
	Tt       = "tt"
	U        = "u"
	Video    = "video"
)

// IsHTML reports whether n is the element of HTML of that name, which is written
// so: a DIV made in capitals is no div.
func IsHTML(n *Node, name string) bool { return TagName(n) == name && NamespaceOf(n) == NamespaceHTML }

// IsSVG reports whether n is the element of SVG of that name.
func IsSVG(n *Node, name string) bool { return TagName(n) == name && NamespaceOf(n) == NamespaceSVG }
