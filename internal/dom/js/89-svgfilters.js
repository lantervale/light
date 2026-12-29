// ---- the elements of an SVG filter

// An SVG filter's elements (filter, feBlend… and feFuncR…) have
// classes of their own, read from the Filter Effects IDL (88-idl.js):
// each inherits its parent's, and each of its attributes is an animated
// value of the element's attribute of that name. light draws no SVG
// filter; a script reads and writes them.

// SVGAnimatedValue is an animated value of an element's attribute: its
// base value read from the attribute as its kind says, written back to
// it; animVal, which no animation moves in light, is the same.
class SVGAnimatedValue {
  constructor(element, attribute, kind, constants) {
    Object.defineProperty(this, "element", { value: element });
    Object.defineProperty(this, "attribute", { value: attribute });
    Object.defineProperty(this, "kind", { value: kind });
    Object.defineProperty(this, "constants", { value: constants });
  }
  get baseVal() {
    const written = this.element.getAttribute(this.attribute);
    return svgValueOf(this.kind, written, this.constants);
  }
  set baseVal(value) {
    this.element.setAttribute(this.attribute, svgTextOf(this.kind, value, this.constants));
  }
  get animVal() { return this.baseVal; }
}

// svgValueOf is an attribute's text as a value of kind: a number, a
// whole number, a boolean, a keyword's constant, a list of numbers, a
// length's number, or the text itself.
const svgValueOf = (kind, written, constants) => {
  const text = written === null ? "" : written.trim();
  switch (kind) {
    case "Number":
    case "Length":
      return Number.parseFloat(text) || 0;
    case "Integer":
      return Number.parseInt(text, 10) || 0;
    case "Boolean":
      return text === "true";
    case "NumberList":
      return text === "" ? [] : text.split(/[\s,]+/).map(Number);
    case "Enumeration":
      return svgKeywordConstant(text, constants);
    default:
      return written === null ? "" : written;
  }
};

const svgTextOf = (kind, value, constants) => {
  if (kind !== "Enumeration") return String(value);
  for (const [name, constant] of Object.entries(constants)) {
    if (constant === Number(value) && constant !== 0) return svgKeywordOf(name, constants);
  }
  return "";
};

// svgKeywordConstant is the constant whose name ends with the keyword
// (SVG_FEBLEND_MODE_COLOR_DODGE for color-dodge), 0 for none.
const svgKeywordConstant = (keyword, constants) => {
  if (keyword === "") return 0;
  const suffix = "_" + keyword.toUpperCase().replaceAll("-", "_");
  for (const [name, constant] of Object.entries(constants)) {
    if (name.endsWith(suffix) && constant !== 0) return constant;
  }
  return 0;
};

// svgKeywordOf is the keyword of a constant: its name past its group's,
// the name of the group's UNKNOWN constant (SVG_FEBLEND_MODE_COLOR_DODGE
// is color-dodge).
const svgKeywordOf = (name, constants) => {
  for (const unknown of Object.keys(constants)) {
    if (!unknown.endsWith("_UNKNOWN")) continue;
    const group = unknown.slice(0, -"UNKNOWN".length);
    if (name.startsWith(group)) return name.slice(group.length).replaceAll("_", "-").toLowerCase();
  }
  return "";
};

// svgFilterTags are the tags of a filter's elements by their class's
// name.
const svgFilterTags = {
  SVGFilterElement: "filter",
  SVGFEBlendElement: "feBlend",
  SVGFEColorMatrixElement: "feColorMatrix",
  SVGFEComponentTransferElement: "feComponentTransfer",
  SVGFEFuncRElement: "feFuncR",
  SVGFEFuncGElement: "feFuncG",
  SVGFEFuncBElement: "feFuncB",
  SVGFEFuncAElement: "feFuncA",
  SVGFECompositeElement: "feComposite",
  SVGFEConvolveMatrixElement: "feConvolveMatrix",
  SVGFEDiffuseLightingElement: "feDiffuseLighting",
  SVGFEDistantLightElement: "feDistantLight",
  SVGFEPointLightElement: "fePointLight",
  SVGFESpotLightElement: "feSpotLight",
  SVGFEDisplacementMapElement: "feDisplacementMap",
  SVGFEDropShadowElement: "feDropShadow",
  SVGFEFloodElement: "feFlood",
  SVGFEGaussianBlurElement: "feGaussianBlur",
  SVGFEImageElement: "feImage",
  SVGFEMergeElement: "feMerge",
  SVGFEMergeNodeElement: "feMergeNode",
  SVGFEMorphologyElement: "feMorphology",
  SVGFEOffsetElement: "feOffset",
  SVGFESpecularLightingElement: "feSpecularLighting",
  SVGFETileElement: "feTile",
  SVGFETurbulenceElement: "feTurbulence",
};

// svgReflected are the attributes an animated value reflects where its
// name is not the attribute's.
const svgReflected = { in1: "in" };

// svgFilterClass is the class of name, made once its parent is.
const svgFilterClass = (name, made) => {
  if (made[name]) return made[name];
  const row = IDL[name];
  const Parent = row.parent === "SVGElement" ? SVGElement : svgFilterClass(row.parent, made);
  const Class = { [name]: class extends Parent {} }[name];
  const constants = { ...(IDL[row.parent]?.consts || {}), ...(row.consts || {}) };
  for (const [attribute, kind] of Object.entries(row.animated || {})) {
    const values = new WeakMap();
    Object.defineProperty(Class.prototype, attribute, {
      get() {
        const reflected = svgReflected[attribute] || attribute;
        if (!values.has(this)) values.set(this, new SVGAnimatedValue(this, reflected, kind, constants));
        return values.get(this);
      },
      enumerable: true,
      configurable: true,
    });
  }
  made[name] = Class;
  return Class;
};

const svgFilterInterfaces = {};
for (const name of Object.keys(svgFilterTags)) {
  if (IDL[name]) svgFilterClass(name, svgFilterInterfaces);
}
if (IDL.SVGComponentTransferFunctionElement) {
  svgFilterClass("SVGComponentTransferFunctionElement", svgFilterInterfaces);
}

// svgClassOf is the class of an SVG element by its tag: a filter's own, a
// style's, SVGElement for the others.
const svgClassOf = (tag) => {
  if (tag === "style") return SVGStyleElement;
  for (const [name, filterTag] of Object.entries(svgFilterTags)) {
    if (filterTag === tag && svgFilterInterfaces[name]) return svgFilterInterfaces[name];
  }
  return SVGElement;
};
