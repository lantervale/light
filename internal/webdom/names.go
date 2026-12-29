package webdom

// The elements of HTML that light treats apart, by name.
const (
	Bdi      = "bdi"
	Body     = "body"
	Button   = "button"
	Canvas   = "canvas"
	Embed    = "embed"
	Head     = "head"
	Iframe   = "iframe"
	Img      = "img"
	Input    = "input"
	Link     = "link"
	Object   = "object"
	Picture  = "picture"
	Script   = "script"
	Select   = "select"
	Source   = "source"
	Style    = "style"
	Svg      = "svg"
	Template = "template"
	Textarea = "textarea"
	Title    = "title"
	Video    = "video"
)

// IsHTML reports whether n is the element of HTML of that name, which is written
// so: a DIV made in capitals is no div.
func IsHTML(n *Node, name string) bool { return TagName(n) == name && NamespaceOf(n) == NamespaceHTML }

// IsSVG reports whether n is the element of SVG of that name.
func IsSVG(n *Node, name string) bool { return TagName(n) == name && NamespaceOf(n) == NamespaceSVG }
