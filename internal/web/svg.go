package web

import "github.com/lantervale/light/internal/webdom"

// svgNamespace is what the page's scripts call the namespace of an svg element
// and of what is in it (Tree.Element).
const svgNamespace = "svg"

// hrefAttr is the attribute that names what an element refers to.
const hrefAttr = "href"

// inSVG reports whether n is an element of SVG.
func inSVG(n *webdom.Node) bool { return webdom.NamespaceOf(n) == webdom.NamespaceSVG }
