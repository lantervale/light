// ---- CSS Typed OM: the style maps
//
// What a declaration block holds, as Typed OM's values: an element's
// style attribute (attributeStyleMap), a rule's declarations
// (styleMap) and an element's computed style (computedStyleMap()). A
// map reads and writes the text of the CSSOM object it stands for;
// what a property takes is what light's parser takes (supports).

// knownProperties are the properties light's parser has, by name.
const knownProperties = new Map();

const isCustomProperty = (name) => name.startsWith("--");

// propertyName is name as a map takes it: a custom property as it is
// written, any other in lower case, or a TypeError for one CSS has not.
const propertyName = (name) => {
  const text = String(name);
  if (isCustomProperty(text)) return text;

  const lower = text.toLowerCase();
  if (!knownProperties.has(lower)) knownProperties.set(lower, host("supports", lower, "inherit"));
  if (!knownProperties.get(lower)) throw new TypeError(`${text} is not a CSS property.`);

  return lower;
};

const takes = (property, text) => isCustomProperty(property) || host("supports", property, text);

// listValued are the properties whose value is a list of values, one
// a comma apart.
const listValued = new Set([
  "animation-composition", "animation-delay", "animation-direction", "animation-duration", "animation-fill-mode",
  "animation-iteration-count", "animation-name", "animation-play-state", "animation-timing-function",
  "transition-behavior", "transition-delay", "transition-duration", "transition-property",
  "transition-timing-function", "background-attachment", "background-blend-mode", "background-clip",
  "background-image", "background-origin", "background-position", "background-position-x",
  "background-position-y", "background-repeat", "background-size", "mask-clip", "mask-composite", "mask-image",
  "mask-mode", "mask-origin", "mask-position", "mask-repeat", "mask-size", "box-shadow", "text-shadow",
  "font-family", "will-change", "scroll-timeline-name", "view-timeline-name",
]);

const imageProperties = new Set([
  "background-image", "border-image-source", "list-style-image", "mask-image", "shape-outside", "content", "cursor",
]);

// numberless are the properties that take a number, a length or a
// percentage as text alone, as Chrome 158 has them: an object is refused.
const numberless = new Set([
  "grid-row-start", "grid-row-end", "grid-column-start", "grid-column-end", "grid-template-columns",
  "grid-template-rows", "aspect-ratio", "baseline-shift", "hyphenate-limit-chars", "initial-letter", "scale",
  "rotate", "translate", "zoom", "stroke-dasharray", "background-position", "mask-position", "mask-size",
  "transform-origin", "contain-intrinsic-width", "contain-intrinsic-height", "contain-intrinsic-size",
  "overflow-clip-margin", "view-timeline-inset", "animation-range-start", "animation-range-end",
  "-webkit-line-clamp", "-webkit-text-stroke-width",
]);

// plainlyRead are those that take the object and give back none: what a map
// reads of them is a CSSStyleValue of the property's own.
const plainlyRead = new Set([
  ...numberless, "border-image-outset", "border-image-slice", "border-image-width", "column-rule-width",
  "row-rule-width", "text-decoration-inset",
]);

// shorthands are the properties that stand for several: their value
// is no object but a CSSStyleValue of their own.
const shorthands = new Set([
  "all", "animation", "background", "background-position", "border", "border-block", "border-block-color",
  "border-block-end", "border-block-start", "border-block-style", "border-block-width", "border-bottom",
  "border-color", "border-image", "border-inline", "border-inline-color", "border-inline-end",
  "border-inline-start", "border-inline-style", "border-inline-width", "border-left", "border-radius",
  "border-right", "border-style", "border-top", "border-width", "column-rule", "columns", "container",
  "contain-intrinsic-size", "flex", "flex-flow", "font", "font-synthesis", "font-variant", "gap", "grid",
  "grid-area", "grid-column", "grid-row", "grid-template", "inset", "inset-block", "inset-inline", "list-style",
  "margin", "margin-block", "margin-inline", "mask", "mask-border", "offset", "outline", "overflow",
  "overscroll-behavior", "padding", "padding-block", "padding-inline", "place-content", "place-items",
  "place-self", "scroll-margin", "scroll-margin-block", "scroll-margin-inline", "scroll-padding",
  "scroll-padding-block", "scroll-padding-inline", "scroll-timeline", "text-decoration", "text-emphasis",
  "text-wrap", "transition", "view-timeline", "white-space",
]);

const cssWideKeywords = new Set(["initial", "inherit", "unset", "revert", "revert-layer"]);

// topLevelSplit is text cut at each separator outside parentheses and
// quotes.
const topLevelSplit = (text, separator) => {
  const parts = [];
  let depth = 0;
  let quote = "";
  let start = 0;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quote) {
      if (c === quote) quote = "";
      continue;
    }
    if (c === '"' || c === "'") quote = c;
    else if (c === "(") depth++;
    else if (c === ")") depth--;
    else if (c === separator && depth === 0) {
      parts.push(text.slice(start, i));
      start = i + 1;
    }
  }
  parts.push(text.slice(start));

  return parts;
};

// ---- reifying: a property's text as Typed OM's values

// unparsedOf is text that holds var() as a CSSUnparsedValue: its
// strings and its references.
const unparsedOf = (text) => {
  const members = [];
  let at = 0;
  const pattern = /var\(\s*(--[^,)\s]+)\s*(,)?/gi;
  for (;;) {
    pattern.lastIndex = at;
    const match = pattern.exec(text);
    if (match === null) break;

    if (match.index > at) members.push(text.slice(at, match.index));
    let end = pattern.lastIndex;
    let fallback = null;
    if (match[2]) {
      let depth = 1;
      let i = end;
      while (i < text.length && depth > 0) {
        if (text[i] === "(") depth++;
        else if (text[i] === ")") depth--;
        i++;
      }
      fallback = unparsedOf(text.slice(end, i - 1));
      end = i;
    } else {
      const close = text.indexOf(")", end);
      end = close < 0 ? text.length : close + 1;
    }
    members.push(new CSSVariableReferenceValue(match[1], fallback));
    at = end;
  }
  if (at < text.length) members.push(text.slice(at));

  return new CSSUnparsedValue(members);
};

const singleIdentifier = /^-?(?:[a-z_]|[^\x00-\x7f]|\\.)(?:[a-z0-9_-]|[^\x00-\x7f]|\\.)*$/i;

// numericOrNull is text as a CSSNumericValue, null when it is not one.
const numericOrNull = (text) => {
  try {
    return parsedNumeric(text);
  } catch {
    return null;
  }
};

// transformArgument reads one argument of a transform function: a
// bare 0 is a length or an angle as the function takes.
const transformArgument = (text, zero) => {
  const trimmed = text.trim();
  if (trimmed === "0" && zero !== "number") return new CSSUnitValue(0, zero);

  const value = numericOrNull(trimmed);
  if (value === null) throw new TypeError("A transform function's argument is not a number.");

  return value;
};

const transformMakers = {
  translate: (args) => new CSSTranslate(args[0], args[1] ?? new CSSUnitValue(0, "px")),
  translatex: (args) => new CSSTranslate(args[0], new CSSUnitValue(0, "px")),
  translatey: (args) => new CSSTranslate(new CSSUnitValue(0, "px"), args[0]),
  translatez: (args) => new CSSTranslate(new CSSUnitValue(0, "px"), new CSSUnitValue(0, "px"), args[0]),
  translate3d: (args) => new CSSTranslate(args[0], args[1], args[2]),
  scale: (args) => new CSSScale(args[0], args[1] ?? args[0]),
  scalex: (args) => new CSSScale(args[0], 1),
  scaley: (args) => new CSSScale(1, args[0]),
  scalez: (args) => new CSSScale(1, 1, args[0]),
  scale3d: (args) => new CSSScale(args[0], args[1], args[2]),
  rotate: (args) => new CSSRotate(args[0]),
  rotatex: (args) => new CSSRotate(1, 0, 0, args[0]),
  rotatey: (args) => new CSSRotate(0, 1, 0, args[0]),
  rotatez: (args) => new CSSRotate(0, 0, 1, args[0]),
  rotate3d: (args) => new CSSRotate(args[0], args[1], args[2], args[3]),
  skew: (args) => new CSSSkew(args[0], args[1] ?? new CSSUnitValue(0, "deg")),
  skewx: (args) => new CSSSkewX(args[0]),
  skewy: (args) => new CSSSkewY(args[0]),
  perspective: (args) => new CSSPerspective(args[0]),
  matrix: (args) => new CSSMatrixComponent(new DOMMatrixReadOnly(args.map((arg) => arg.value))),
  matrix3d: (args) => new CSSMatrixComponent(new DOMMatrixReadOnly(args.map((arg) => arg.value))),
};

// zeroUnits are what a bare 0 is in each transform function.
const zeroUnitOf = (name) => {
  if (name.startsWith("translate") || name === "perspective") return "px";
  if (name.startsWith("rotate") || name.startsWith("skew")) return "deg";

  return "number";
};

// transformOf is text as a CSSTransformValue, null when it is not a
// list of transform functions.
const transformOf = (text) => {
  const components = [];
  const pattern = /\s*([a-z0-9]+)\(([^()]*(?:\([^()]*\)[^()]*)*)\)\s*/giy;
  let at = 0;
  while (at < text.length) {
    pattern.lastIndex = at;
    const match = pattern.exec(text);
    if (match === null) return null;
    at = pattern.lastIndex;

    const name = match[1].toLowerCase();
    const make = transformMakers[name];
    if (!make) return null;
    try {
      const zero = zeroUnitOf(name);
      const parts = topLevelSplit(match[2], ",");
      const args = name === "rotate3d"
        ? [...parts.slice(0, 3).map((part) => transformArgument(part, "number")), transformArgument(parts[3] ?? "", "deg")]
        : name === "perspective" && parts[0].trim().toLowerCase() === "none"
          ? [new CSSKeywordValue("none")]
          : parts.map((part) => transformArgument(part, zero));
      components.push(make(args));
    } catch {
      return null;
    }
  }
  if (components.length === 0) return null;

  return new CSSTransformValue(components);
};

// imageOf is an image a property holds, opaque but for its text.
const imageOf = (text) => {
  const image = Object.create(CSSImageValue.prototype);
  styleTexts.set(image, text);

  return image;
};

// isUnitlessLength is whether numeric is a bare 0 that property takes
// as a length and not as a number.
const isUnitlessLength = (property, numeric) => {
  const bareZero = numeric instanceof CSSUnitValue && numeric.unit === "number" && numeric.value === 0;

  return bareZero && !takes(property, "1") && takes(property, "1px");
};

// colourName reports an identifier a property that takes colours reads
// as a colour (red, transparent, canvas): Typed OM has no object for a
// colour yet, so it stays a CSSStyleValue. currentcolor and the
// CSS-wide keywords are keywords.
const colourName = (property, identifier) => {
  const lower = identifier.toLowerCase();
  if (lower === "currentcolor" || cssWideKeywords.has(lower)) return false;

  return takes(property, "#000") && host("supports", "color", lower);
};

// reified is one value of property, written as text, as Typed OM has
// it.
const reified = (property, text) => {
  const trimmed = text.trim();
  if (isCustomProperty(property) || /var\(/i.test(trimmed)) return unparsedOf(text);
  const wide = cssWideKeywords.has(trimmed.toLowerCase());
  if (shorthands.has(property) && !wide) return opaqueValue(trimmed, property);
  if (singleIdentifier.test(trimmed) && !colourName(property, trimmed)) return new CSSKeywordValue(trimmed.toLowerCase());

  const numeric = plainlyRead.has(property) ? null : numericOrNull(trimmed);
  if (numeric !== null && isUnitlessLength(property, numeric)) return new CSSUnitValue(0, "px");
  if (numeric !== null) return numeric;
  if (property === "transform") {
    const transform = transformOf(trimmed);
    if (transform !== null) return transform;
  }
  if (imageProperties.has(property) && /^url\(/i.test(trimmed)) return imageOf(trimmed);

  return opaqueValue(trimmed, property);
};

// reifiedList is the values of property, written as text.
const reifiedList = (property, text) => {
  const hasVariable = /var\(/i.test(text);
  if (!listValued.has(property) || hasVariable || cssWideKeywords.has(text.trim().toLowerCase())) {
    return [reified(property, text)];
  }

  return topLevelSplit(text, ",").map((part) => reified(property, part));
};

// ---- writing: Typed OM's values as a property's text

// probeText is value with each number made 1: the text of a value of
// its type that no range of the property refuses.
const probeText = (value) => {
  if (value instanceof CSSUnitValue) return new CSSUnitValue(1, value.unit).toString();

  return value.toString().replace(/-?(?:\d+\.?\d*|\.\d+)(?:e[+-]?\d+)?/gi, "1");
};

// valueText is value as the text property is written with, or a
// TypeError when the property does not take it.
const valueText = (property, value) => {
  if (typeof value === "string") {
    if (!takes(property, value)) throw new TypeError(`${property} does not take ${value}.`);
    return value;
  }
  if (!(value instanceof CSSStyleValue)) throw new TypeError("The value is neither a CSSStyleValue nor a string.");

  if (styleProperties.has(value) && styleProperties.get(value) !== property) {
    throw new TypeError(`The value is one of ${styleProperties.get(value)}, not of ${property}.`);
  }

  const text = value.toString();
  if (value instanceof CSSUnparsedValue || isCustomProperty(property)) return text;

  if (value instanceof CSSNumericValue) {
    if (numberless.has(property) || !takes(property, probeText(value))) {
      throw new TypeError(`${property} does not take ${text}.`);
    }
    if (takes(property, text)) return text;
    if (value instanceof CSSUnitValue && takes(property, `calc(${text})`)) return `calc(${text})`;
    if (value instanceof CSSMathValue) return text;
    throw new TypeError(`${property} does not take ${text}.`);
  }
  if (value instanceof CSSKeywordValue && cssWideKeywords.has(value.value.toLowerCase())) return text;
  if (!takes(property, text)) throw new TypeError(`${property} does not take ${text}.`);

  return text;
};

// pastRange is whether value, one valueText wrote, is a number past its
// property's range, which valueText wrapped in calc(): the text ember holds
// to 0, where Chrome keeps the value a script set (decision 0309 of ember).
const pastRange = (property, value) => value instanceof CSSUnitValue && !takes(property, value.toString());

// standsAlone is whether value can only be the whole of a property:
// a CSS-wide keyword, or one that holds var().
const standsAlone = (value) => {
  if (value instanceof CSSUnparsedValue) return true;
  const text = String(value).trim();
  if (cssWideKeywords.has(text.toLowerCase())) return true;

  return /var\(/i.test(text);
};

// ---- the maps

const MAP = Symbol("map");

class StylePropertyMapReadOnly {
  constructor() {
    throw new TypeError("Illegal constructor");
  }

  get(property) {
    const name = propertyName(property);
    const text = this[MAP].read(name);
    if (text === "") return undefined;

    return reifiedList(name, text)[0];
  }

  getAll(property) {
    const name = propertyName(property);
    const text = this[MAP].read(name);
    if (text === "") return [];

    return reifiedList(name, text);
  }

  has(property) {
    const name = propertyName(property);
    return this[MAP].read(name) !== "";
  }

  get size() { return this[MAP].names().length; }

  entries() {
    const source = this[MAP];
    const pairs = source.names().map((name) => [name, reifiedList(name, source.read(name))]);
    return pairs[Symbol.iterator]();
  }

  keys() {
    return this[MAP].names()[Symbol.iterator]();
  }

  values() {
    const source = this[MAP];
    return source.names().map((name) => reifiedList(name, source.read(name)))[Symbol.iterator]();
  }

  forEach(callback, thisArg = undefined) {
    for (const [name, values] of this.entries()) callback.call(thisArg, values, name, this);
  }

  [Symbol.iterator]() { return this.entries(); }
}

class StylePropertyMap extends StylePropertyMapReadOnly {
  set(property, ...values) {
    const name = propertyName(property);
    if (values.length !== 1 && !listValued.has(name)) {
      throw new TypeError(`${name} takes one value, not ${values.length}.`);
    }
    if (values.length > 1 && values.some(standsAlone)) {
      throw new TypeError("A CSS-wide keyword or a var() is the whole of a property.");
    }
    const texts = values.map((value) => valueText(name, value));
    const text = texts.join(", ");

    this[MAP].write(name, text);
    if (this[MAP].script && values.some((value) => pastRange(name, value))) this[MAP].script(name, text);
  }

  append(property, ...values) {
    const name = propertyName(property);
    if (!listValued.has(name)) throw new TypeError(`${name} is not a list of values.`);
    if (values.length === 0) return;
    if (values.some(standsAlone)) throw new TypeError("A CSS-wide keyword or a var() is not appended.");

    const texts = values.map((value) => valueText(name, value));
    const known = this[MAP].read(name);
    if (known !== "" && standsAlone(known)) throw new TypeError(`${name} holds a value nothing is appended to.`);
    const all = known === "" ? texts : [known, ...texts];

    this[MAP].write(name, all.join(", "));
  }

  delete(property) {
    const name = propertyName(property);
    this[MAP].remove(name);
  }

  clear() {
    for (const name of this[MAP].names()) this[MAP].remove(name);
  }
}

// mapOver is a map of Class over the CSSOM style declaration style; over
// an element's own, it also hands ember a value past its property's range.
const mapOver = (Class, style, element = null) => {
  const map = Object.create(Class.prototype);
  const names = () => {
    const list = [];
    for (let i = 0; i < style.length; i++) list.push(style.item(i));
    return list.filter((name) => name !== "");
  };
  Object.defineProperty(map, MAP, {
    value: {
      read: (name) => style.getPropertyValue(name),
      write: (name, text) => style.setProperty(name, text),
      remove: (name) => style.removeProperty(name),
      script: element === null ? null : (name, text) => scriptValue(element, name, text),
      names,
    },
  });

  return map;
};

const attributeMaps = new WeakMap();
const declaredMaps = new WeakMap();

Object.defineProperty(Element.prototype, "attributeStyleMap", {
  get() {
    let map = attributeMaps.get(this);
    if (!map) {
      map = mapOver(StylePropertyMap, styleOf(this), this);
      attributeMaps.set(this, map);
    }
    return map;
  },
  enumerable: true,
  configurable: true,
});

// shortestSizes is a background-size's layers without the auto a single
// length or percentage implies: 3.14% for 3.14% auto, as Chrome's
// computedStyleMap reads it.
const shortestSizes = (value) => {
  const layers = value.split(", ");
  const shortest = layers.map((layer) => layer.replace(/^(\S+) auto$/, "$1"));

  return shortest.join(", ");
};

// unlaidStyle is getComputedStyle(element) read before layout resolves
// its values, as computedStyleMap reads them: what ui computes none of,
// a shorthand or a custom property, is read as getComputedStyle reads it.
const unlaidStyle = (element) => {
  const style = getComputedStyle(element);
  const getPropertyValue = (name) => {
    const unlaid = host("computedUnlaid", element[REF], name);
    if (unlaid === null) return style.getPropertyValue(name);
    if (name === "background-size") return shortestSizes(unlaid);

    return unlaid;
  };

  return {
    get length() {
      return style.length;
    },
    item: (i) => style.item(i),
    getPropertyValue,
  };
};

Object.defineProperty(Element.prototype, "computedStyleMap", {
  value() {
    return mapOver(StylePropertyMapReadOnly, unlaidStyle(this));
  },
  writable: true,
  enumerable: true,
  configurable: true,
});

Object.defineProperty(CSSStyleRule.prototype, "styleMap", {
  get() {
    let map = declaredMaps.get(this);
    if (!map) {
      map = mapOver(StylePropertyMap, this.style);
      declaredMaps.set(this, map);
    }
    return map;
  },
  enumerable: true,
  configurable: true,
});

// CSSStyleValue.parse and parseAll read text as a value of property.
const parsedValues = (property, cssText) => {
  const name = propertyName(property);
  const text = String(cssText);
  const empty = text.trim() === "";
  if (empty || !takes(name, text)) throw new TypeError(`${name} does not take ${text}.`);

  return reifiedList(name, text);
};

CSSStyleValue.parse = (property, cssText) => parsedValues(property, cssText)[0];
CSSStyleValue.parseAll = (property, cssText) => parsedValues(property, cssText);
