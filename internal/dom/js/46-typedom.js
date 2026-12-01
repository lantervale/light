// ---- CSS Typed OM: the values
//
// As CSS Typed OM Level 1 has them: a value of CSS as an object, a
// number with its unit (CSSUnitValue), a math expression of them
// (CSSMathValue), a keyword, a transform, a value still to be parsed
// (CSSUnparsedValue) or one Typed OM has no object for (CSSStyleValue).
// What a value of a property becomes and what a property takes are
// the style maps' (47-typedom-maps.js).

// ---- units and types

const baseTypes = ["length", "angle", "time", "frequency", "resolution", "flex", "percent"];

// unitTypes is the base type of each unit.
const unitTypes = {};
const lengthUnits = ["em", "rem", "ex", "rex", "cap", "rcap", "ch", "rch", "ic", "ric", "lh", "rlh",
  "vw", "svw", "lvw", "dvw", "vh", "svh", "lvh", "dvh", "vi", "svi", "lvi", "dvi", "vb", "svb", "lvb", "dvb",
  "vmin", "svmin", "lvmin", "dvmin", "vmax", "svmax", "lvmax", "dvmax",
  "cqw", "cqh", "cqi", "cqb", "cqmin", "cqmax", "cm", "mm", "q", "in", "pt", "pc", "px"];
for (const unit of lengthUnits) unitTypes[unit] = "length";
for (const unit of ["deg", "grad", "rad", "turn"]) unitTypes[unit] = "angle";
for (const unit of ["s", "ms"]) unitTypes[unit] = "time";
for (const unit of ["hz", "khz"]) unitTypes[unit] = "frequency";
for (const unit of ["dpi", "dpcm", "dppx", "x"]) unitTypes[unit] = "resolution";
unitTypes.fr = "flex";

// canonicalUnits are how many of its kind's canonical unit (px, deg,
// s, hz, dppx) each unit of fixed size is.
const canonicalUnits = {
  px: ["px", 1], cm: ["px", 96 / 2.54], mm: ["px", 96 / 25.4], q: ["px", 96 / 101.6], in: ["px", 96],
  pc: ["px", 16], pt: ["px", 4 / 3],
  deg: ["deg", 1], grad: ["deg", 0.9], rad: ["deg", 180 / Math.PI], turn: ["deg", 360],
  s: ["s", 1], ms: ["s", 0.001],
  hz: ["hz", 1], khz: ["hz", 1000],
  dppx: ["dppx", 1], x: ["dppx", 1], dpi: ["dppx", 1 / 96], dpcm: ["dppx", 2.54 / 96],
};

// unitNamed is unit as a CSSUnitValue keeps it, or null when it is
// none of CSS's.
const unitNamed = (unit) => {
  const lower = String(unit).toLowerCase();
  if (lower === "number" || lower === "percent") return lower;
  if (Object.hasOwn(unitTypes, lower)) return lower;

  return null;
};

// A type is the exponent of each base type, and its percent hint.
const typeOfUnit = (unit) => {
  const type = { exponents: {}, hint: null };
  if (unit === "percent") type.exponents.percent = 1;
  else if (unit !== "number") type.exponents[unitTypes[unit]] = 1;

  return type;
};

const typeCopy = (type) => ({ exponents: { ...type.exponents }, hint: type.hint });

const withHint = (type, hint) => {
  const hinted = typeCopy(type);
  const percent = hinted.exponents.percent || 0;
  hinted.exponents[hint] = (hinted.exponents[hint] || 0) + percent;
  delete hinted.exponents.percent;
  hinted.hint = hint;

  return hinted;
};

const nonZero = (type) => Object.entries(type.exponents).filter(([, exponent]) => exponent !== 0);

const sameExponents = (a, b) => {
  const left = nonZero(a);
  const right = nonZero(b);
  if (left.length !== right.length) return false;

  return left.every(([key, exponent]) => (b.exponents[key] || 0) === exponent);
};

// addedTypes is the type of a sum of values of the two types, null
// when they cannot be added.
const addedTypes = (one, two) => {
  let a = typeCopy(one);
  let b = typeCopy(two);
  if (a.hint && b.hint && a.hint !== b.hint) return null;
  if (a.hint && !b.hint) b = withHint(b, a.hint);
  if (b.hint && !a.hint) a = withHint(a, b.hint);

  if (sameExponents(a, b)) return a;

  const percentIn = (type) => (type.exponents.percent || 0) !== 0;
  const otherIn = (type) => nonZero(type).some(([key]) => key !== "percent");
  if ((percentIn(a) || percentIn(b)) && (otherIn(a) || otherIn(b))) {
    for (const hint of baseTypes) {
      if (hint === "percent") continue;
      const hintedA = withHint(a, hint);
      const hintedB = withHint(b, hint);
      if (sameExponents(hintedA, hintedB)) return hintedA;
    }
  }

  return null;
};

// multipliedTypes is the type of a product of values of the two
// types, null when the two have different percent hints.
const multipliedTypes = (one, two) => {
  let a = typeCopy(one);
  let b = typeCopy(two);
  if (a.hint && b.hint && a.hint !== b.hint) return null;
  if (a.hint && !b.hint) b = withHint(b, a.hint);
  if (b.hint && !a.hint) a = withHint(a, b.hint);

  for (const [key, exponent] of Object.entries(b.exponents)) {
    a.exponents[key] = (a.exponents[key] || 0) + exponent;
  }

  return a;
};

const invertedType = (type) => {
  const inverted = typeCopy(type);
  for (const key of Object.keys(inverted.exponents)) inverted.exponents[key] = -inverted.exponents[key];

  return inverted;
};

// typeMatches says whether type is that of one base type, or of a
// number for null; a percentage is taken where percent is.
const typeMatches = (type, base, percent = false) => {
  const entries = nonZero(type);
  if (base === null) return entries.length === 0 && type.hint === null;
  if (entries.length !== 1 || entries[0][1] !== 1) return false;
  if (entries[0][0] === base) return type.hint === null || (percent && type.hint === base);

  return percent && entries[0][0] === "percent" && type.hint === null;
};

// ---- sum values: a numeric value as a sum of terms, each a number
// and a unit map (the exponent of each unit), for to() and toSum().

const unitMapKey = (units) => Object.keys(units).sort().map((unit) => `${unit}^${units[unit]}`).join(" ");

const canonicalTerm = (value, unit) => {
  if (unit === "number") return { value, units: {} };
  if (Object.hasOwn(canonicalUnits, unit)) {
    const [canonical, ratio] = canonicalUnits[unit];
    return { value: value * ratio, units: { [canonical]: 1 } };
  }

  return { value, units: { [unit]: 1 } };
};

const mergedTerms = (terms) => {
  const merged = new Map();
  for (const term of terms) {
    const key = unitMapKey(term.units);
    const known = merged.get(key);
    if (known) known.value += term.value;
    else merged.set(key, { value: term.value, units: { ...term.units } });
  }

  return [...merged.values()];
};

// sumValueOf is value as a sum value, null when it has none.
const sumValueOf = (value) => {
  if (value instanceof CSSUnitValue) return [canonicalTerm(value.value, value.unit)];

  const parts = numericValuesOf(value);
  if (value instanceof CSSMathSum) {
    const terms = [];
    for (const part of parts) {
      const sum = sumValueOf(part);
      if (sum === null) return null;
      terms.push(...sum);
    }
    return mergedTerms(terms);
  }
  if (value instanceof CSSMathNegate) {
    const sum = sumValueOf(value.value);
    return sum && sum.map((term) => ({ value: -term.value, units: term.units }));
  }
  if (value instanceof CSSMathProduct) {
    let terms = [{ value: 1, units: {} }];
    for (const part of parts) {
      const sum = sumValueOf(part);
      if (sum === null) return null;
      const products = [];
      for (const left of terms) {
        for (const right of sum) {
          const units = { ...left.units };
          for (const [unit, exponent] of Object.entries(right.units)) {
            units[unit] = (units[unit] || 0) + exponent;
            if (units[unit] === 0) delete units[unit];
          }
          products.push({ value: left.value * right.value, units });
        }
      }
      terms = mergedTerms(products);
    }
    return terms;
  }
  if (value instanceof CSSMathInvert) {
    const sum = sumValueOf(value.value);
    if (sum === null || sum.length !== 1) return null;
    const units = {};
    for (const [unit, exponent] of Object.entries(sum[0].units)) units[unit] = -exponent;
    return [{ value: 1 / sum[0].value, units }];
  }
  if (value instanceof CSSMathMin || value instanceof CSSMathMax) {
    const sums = parts.map(sumValueOf);
    if (sums.some((sum) => sum === null || sum.length !== 1)) return null;
    const key = unitMapKey(sums[0][0].units);
    if (sums.some((sum) => unitMapKey(sum[0].units) !== key)) return null;
    const values = sums.map((sum) => sum[0].value);
    const chosen = value instanceof CSSMathMin ? Math.min(...values) : Math.max(...values);
    return [{ value: chosen, units: sums[0][0].units }];
  }
  if (value instanceof CSSMathClamp) {
    const sums = [value.lower, value.value, value.upper].map(sumValueOf);
    if (sums.some((sum) => sum === null || sum.length !== 1)) return null;
    const key = unitMapKey(sums[0][0].units);
    if (sums.some((sum) => unitMapKey(sum[0].units) !== key)) return null;
    const [lower, middle, upper] = sums.map((sum) => sum[0].value);
    return [{ value: Math.max(lower, Math.min(middle, upper)), units: sums[0][0].units }];
  }

  return null;
};

// unitValueOfTerm is a term of one unit as a CSSUnitValue in unit, or
// in its own unit when unit is left out; null when it cannot be.
const unitValueOfTerm = (term, unit) => {
  const units = Object.entries(term.units);
  if (units.length === 0) {
    if (unit !== undefined && unit !== "number") return null;
    return new CSSUnitValue(term.value, "number");
  }
  if (units.length !== 1 || units[0][1] !== 1) return null;

  const [own] = units[0];
  if (unit === undefined || unit === own) return new CSSUnitValue(term.value, own);
  if (!Object.hasOwn(canonicalUnits, unit) || canonicalUnits[unit][0] !== own) return null;

  return new CSSUnitValue(term.value / canonicalUnits[unit][1], unit);
};

// ---- numbers and their serialization

// cssNumber is a number as CSS writes it.
const cssNumber = (value) => {
  if (Object.is(value, -0)) return "0";
  if (value === Infinity) return "infinity";
  if (value === -Infinity) return "-infinity";
  if (Number.isNaN(value)) return "NaN";

  return String(value);
};

// rectified is a CSSNumberish as a CSSNumericValue.
const rectified = (value) => {
  if (value instanceof CSSNumericValue) return value;
  if (typeof value === "number") return new CSSUnitValue(value, "number");

  throw new TypeError("The value is neither a number nor a CSSNumericValue.");
};

const finiteDouble = (value, name) => {
  const number = +value;
  if (!Number.isFinite(number)) throw new TypeError(`The ${name} is not a finite number.`);

  return number;
};

// ---- style values

const NUMERIC = Symbol("numeric");
const VALUES = Symbol("values");
const TYPE = Symbol("type");

// CSSStyleValue is a value Typed OM has no object for: it keeps the
// text it was read from, and the property it is a value of.
class CSSStyleValue {
  constructor() {
    if (new.target === CSSStyleValue) throw new TypeError("Illegal constructor");
  }

  toString() { return styleTexts.get(this) ?? ""; }
}
const styleTexts = new WeakMap();

const opaqueValue = (text, property) => {
  const value = Object.create(CSSStyleValue.prototype);
  styleTexts.set(value, text);
  styleProperties.set(value, property);

  return value;
};
const styleProperties = new WeakMap();

// identifierText is text as a CSS identifier writes it.
const identifierText = (text) => CSS.escape(text);

class CSSKeywordValue extends CSSStyleValue {
  #value;

  constructor(value) {
    super();
    this.#value = keywordText(value);
  }

  get value() { return this.#value; }
  set value(value) { this.#value = keywordText(value); }

  toString() { return identifierText(this.#value); }
}

const keywordText = (value) => {
  const text = String(value);
  if (text === "") throw new TypeError("A keyword is not empty.");

  return text;
};

// keywordOf is a CSSKeywordish as a CSSKeywordValue.
const keywordOf = (value) => (value instanceof CSSKeywordValue ? value : new CSSKeywordValue(value));

// ---- numeric values

class CSSNumericValue extends CSSStyleValue {
  constructor() {
    super();
    if (new.target === CSSNumericValue) throw new TypeError("Illegal constructor");
  }

  add(...values) { return summed(this, values.map(rectified)); }

  sub(...values) { return summed(this, values.map(rectified).map(negated)); }

  mul(...values) { return producted(this, values.map(rectified)); }

  div(...values) { return producted(this, values.map(rectified).map(invertedValue)); }

  min(...values) { return extremed(this, values.map(rectified), CSSMathMin, Math.min); }

  max(...values) { return extremed(this, values.map(rectified), CSSMathMax, Math.max); }

  equals(...values) {
    return values.map(rectified).every((value) => numericEquals(this, value));
  }

  to(unit) {
    const target = unitNamed(unit);
    if (target === null) throw new DOMException(`${unit} is not a unit.`, "SyntaxError");

    const sum = sumValueOf(this);
    if (sum === null || sum.length !== 1) throw new TypeError("The value cannot be converted to one unit.");
    const converted = unitValueOfTerm(sum[0], target === "percent" ? "percent" : target);
    if (converted === null) throw new TypeError(`The value cannot be converted to ${unit}.`);

    return converted;
  }

  toSum(...units) {
    const targets = units.map((unit) => {
      const target = unitNamed(unit);
      if (target === null) throw new DOMException(`${unit} is not a unit.`, "SyntaxError");
      return target;
    });

    const sum = sumValueOf(this);
    if (sum === null) throw new TypeError("The value cannot be written as a sum.");
    const values = sum.map((term) => {
      const value = unitValueOfTerm(term);
      if (value === null) throw new TypeError("A term of the value has no unit of its own.");
      return value;
    });

    if (targets.length === 0) {
      values.sort((a, b) => (a.unit < b.unit ? -1 : a.unit > b.unit ? 1 : 0));
      return new CSSMathSum(...values);
    }

    const result = [];
    let left = values;
    for (const target of targets) {
      let total = 0;
      const rest = [];
      for (const value of left) {
        const converted = unitValueOfTerm(canonicalTerm(value.value, value.unit), target);
        if (converted === null) rest.push(value);
        else total += converted.value;
      }
      result.push(new CSSUnitValue(total, target));
      left = rest;
    }
    if (left.length > 0) throw new TypeError("A term of the value fits none of the units.");

    return new CSSMathSum(...result);
  }

  type() {
    const { exponents, hint } = this[TYPE]();
    const type = {};
    for (const base of baseTypes) {
      if (exponents[base]) type[base] = exponents[base];
    }
    if (hint) type.percentHint = hint;

    return type;
  }

  static parse(cssText) {
    return parsedNumeric(String(cssText));
  }
}

class CSSUnitValue extends CSSNumericValue {
  #value;
  #unit;

  constructor(value, unit) {
    super();
    const number = finiteDouble(value, "value");
    const named = unitNamed(unit);
    if (named === null) throw new TypeError(`${unit} is not a unit.`);
    this.#value = number;
    this.#unit = named;
  }

  get value() { return this.#value; }
  set value(value) { this.#value = finiteDouble(value, "value"); }
  get unit() { return this.#unit; }

  [TYPE]() { return typeOfUnit(this.#unit); }

  toString() {
    const number = cssNumber(this.#value);
    if (this.#unit === "number") return number;
    if (this.#unit === "percent") return number + "%";

    return number + this.#unit;
  }
}

// CSSNumericArray is the values of a CSSMathSum, a CSSMathProduct, a
// CSSMathMin or a CSSMathMax, by index.
class CSSNumericArray {
  constructor() {
    throw new TypeError("Illegal constructor");
  }

  get length() { return this[VALUES].length; }

  [Symbol.iterator]() { return this[VALUES][Symbol.iterator](); }
}

const numericArray = (values) => {
  const array = Object.create(CSSNumericArray.prototype);
  Object.defineProperty(array, VALUES, { value: values });
  values.forEach((value, i) => {
    Object.defineProperty(array, i, { value, enumerable: true, configurable: true });
  });

  return array;
};

const numericValuesOf = (value) => (value[VALUES] ? value[VALUES][VALUES] : []);

class CSSMathValue extends CSSNumericValue {
  constructor() {
    super();
    if (new.target === CSSMathValue) throw new TypeError("Illegal constructor");
  }

  get operator() { return this[OPERATOR]; }

  toString() { return mathText(this, false, false); }
}
const OPERATOR = Symbol("operator");

// listedMath is the values of a math value of a list, and their type
// by combine, or a TypeError.
const listedMath = (args, combine, name) => {
  if (args.length === 0) throw new DOMException(`A ${name} takes at least one value.`, "SyntaxError");
  const values = args.map(rectified);
  let type = values[0][TYPE]();
  for (const value of values.slice(1)) {
    type = combine(type, value[TYPE]());
    if (type === null) throw new TypeError(`The values of the ${name} have types that do not go together.`);
  }

  return { values, type };
};

class CSSMathSum extends CSSMathValue {
  #type;

  constructor(...args) {
    super();
    const { values, type } = listedMath(args, addedTypes, "CSSMathSum");
    this[VALUES] = numericArray(values);
    this.#type = type;
  }

  get values() { return this[VALUES]; }
  get [OPERATOR]() { return "sum"; }
  [TYPE]() { return typeCopy(this.#type); }
}

class CSSMathProduct extends CSSMathValue {
  #type;

  constructor(...args) {
    super();
    const { values, type } = listedMath(args, multipliedTypes, "CSSMathProduct");
    this[VALUES] = numericArray(values);
    this.#type = type;
  }

  get values() { return this[VALUES]; }
  get [OPERATOR]() { return "product"; }
  [TYPE]() { return typeCopy(this.#type); }
}

class CSSMathMin extends CSSMathValue {
  #type;

  constructor(...args) {
    super();
    const { values, type } = listedMath(args, addedTypes, "CSSMathMin");
    this[VALUES] = numericArray(values);
    this.#type = type;
  }

  get values() { return this[VALUES]; }
  get [OPERATOR]() { return "min"; }
  [TYPE]() { return typeCopy(this.#type); }
}

class CSSMathMax extends CSSMathValue {
  #type;

  constructor(...args) {
    super();
    const { values, type } = listedMath(args, addedTypes, "CSSMathMax");
    this[VALUES] = numericArray(values);
    this.#type = type;
  }

  get values() { return this[VALUES]; }
  get [OPERATOR]() { return "max"; }
  [TYPE]() { return typeCopy(this.#type); }
}

class CSSMathClamp extends CSSMathValue {
  #lower;
  #value;
  #upper;
  #type;

  constructor(lower, value, upper) {
    super();
    const listed = listedMath([lower, value, upper], addedTypes, "CSSMathClamp");
    [this.#lower, this.#value, this.#upper] = listed.values;
    this.#type = listed.type;
  }

  get lower() { return this.#lower; }
  get value() { return this.#value; }
  get upper() { return this.#upper; }
  get [OPERATOR]() { return "clamp"; }
  [TYPE]() { return typeCopy(this.#type); }
}

class CSSMathNegate extends CSSMathValue {
  #value;

  constructor(arg) {
    super();
    this.#value = rectified(arg);
  }

  get value() { return this.#value; }
  get [OPERATOR]() { return "negate"; }
  [TYPE]() { return this.#value[TYPE](); }
}

class CSSMathInvert extends CSSMathValue {
  #value;

  constructor(arg) {
    super();
    this.#value = rectified(arg);
  }

  get value() { return this.#value; }
  get [OPERATOR]() { return "invert"; }
  [TYPE]() { return invertedType(this.#value[TYPE]()); }
}

// mathText serializes a math value: calc() around it unless it is
// nested in another, in parentheses when nested unless they go
// without saying.
const mathText = (value, nested, parenless) => {
  if (!(value instanceof CSSMathValue)) return value.toString();

  if (value instanceof CSSMathMin || value instanceof CSSMathMax) {
    const args = [...value.values].map((arg) => mathText(arg, true, true));
    return `${value[OPERATOR]}(${args.join(", ")})`;
  }
  if (value instanceof CSSMathClamp) {
    const args = [value.lower, value.value, value.upper].map((arg) => mathText(arg, true, true));
    return `clamp(${args.join(", ")})`;
  }

  let inner = "";
  if (value instanceof CSSMathSum) {
    const [first, ...rest] = value.values;
    inner = mathText(first, true, false);
    for (const arg of rest) {
      if (arg instanceof CSSMathNegate) inner += " - " + mathText(arg.value, true, false);
      else inner += " + " + mathText(arg, true, false);
    }
  } else if (value instanceof CSSMathProduct) {
    const [first, ...rest] = value.values;
    inner = mathText(first, true, false);
    for (const arg of rest) {
      if (arg instanceof CSSMathInvert) inner += " / " + mathText(arg.value, true, false);
      else inner += " * " + mathText(arg, true, false);
    }
  } else if (value instanceof CSSMathNegate) {
    inner = "-" + mathText(value.value, true, false);
  } else if (value instanceof CSSMathInvert) {
    inner = "1 / " + mathText(value.value, true, false);
  }

  if (!nested) return `calc(${inner})`;
  if (!parenless) return `(${inner})`;

  return inner;
};

// ---- arithmetic

const negated = (value) => {
  if (value instanceof CSSUnitValue) return new CSSUnitValue(-value.value, value.unit);
  if (value instanceof CSSMathNegate) return value.value;

  return new CSSMathNegate(value);
};

const invertedValue = (value) => {
  if (value instanceof CSSUnitValue && value.unit === "number") {
    if (value.value === 0) throw new RangeError("A number is not divided by 0.");
    return new CSSUnitValue(1 / value.value, "number");
  }
  if (value instanceof CSSMathInvert) return value.value;

  return new CSSMathInvert(value);
};

const allUnitValues = (values) => values.every((value) => value instanceof CSSUnitValue);

const summed = (self, values) => {
  if (values.length === 0) return self;
  const all = self instanceof CSSMathSum ? [...self.values, ...values] : [self, ...values];

  if (allUnitValues(all) && all.every((value) => value.unit === all[0].unit)) {
    const total = all.reduce((sum, value) => sum + value.value, 0);
    return new CSSUnitValue(total, all[0].unit);
  }

  return new CSSMathSum(...all);
};

const producted = (self, values) => {
  if (values.length === 0) return self;
  const all = self instanceof CSSMathProduct ? [...self.values, ...values] : [self, ...values];

  if (allUnitValues(all)) {
    const units = all.filter((value) => value.unit !== "number");
    if (units.length <= 1) {
      const total = all.reduce((product, value) => product * value.value, 1);
      return new CSSUnitValue(total, units.length ? units[0].unit : "number");
    }
  }

  return new CSSMathProduct(...all);
};

const extremed = (self, values, Class, pick) => {
  if (values.length === 0) return self;
  const all = self instanceof Class ? [...self.values, ...values] : [self, ...values];

  if (allUnitValues(all) && all.every((value) => value.unit === all[0].unit)) {
    return new CSSUnitValue(pick(...all.map((value) => value.value)), all[0].unit);
  }

  return new Class(...all);
};

const numericEquals = (a, b) => {
  if (a.constructor !== b.constructor) return false;
  if (a instanceof CSSUnitValue) return a.value === b.value && a.unit === b.unit;
  if (a instanceof CSSMathNegate || a instanceof CSSMathInvert) return numericEquals(a.value, b.value);
  if (a instanceof CSSMathClamp) {
    return numericEquals(a.lower, b.lower) && numericEquals(a.value, b.value) && numericEquals(a.upper, b.upper);
  }

  const left = [...a.values];
  const right = [...b.values];
  if (left.length !== right.length) return false;

  return left.every((value, i) => numericEquals(value, right[i]));
};

// ---- reading a numeric value

// numericTokens are the tokens of a math expression: numbers with
// their unit, functions, parentheses, commas and operators.
const numericTokens = (text) => {
  const tokens = [];
  const pattern = /\s+|([+-]?(?:\d+\.?\d*|\.\d+)(?:e[+-]?\d+)?)(%|[a-z_-][a-z0-9_-]*)?|([a-z-][a-z0-9-]*)\(|([()*/,+-])|([a-z_-][a-z0-9_-]*)/giy;
  let at = 0;
  while (at < text.length) {
    pattern.lastIndex = at;
    const match = pattern.exec(text);
    if (match === null) return null;
    at = pattern.lastIndex;
    if (match[1] !== undefined) {
      const unit = match[2] === undefined ? "number" : match[2] === "%" ? "percent" : unitNamed(match[2]);
      if (unit === null || unit === "number" && match[2] !== undefined) return null;
      tokens.push({ kind: "number", value: Number(match[1]), unit });
    } else if (match[3] !== undefined) {
      tokens.push({ kind: "function", name: match[3].toLowerCase() });
    } else if (match[4] !== undefined) {
      tokens.push({ kind: match[4] });
    } else if (match[5] !== undefined) {
      tokens.push({ kind: "word", name: match[5].toLowerCase() });
    } else {
      const last = tokens[tokens.length - 1];
      if (last) last.spaceAfter = true;
    }
  }

  return tokens;
};

// parsedNumeric is CSSNumericValue.parse(text): one number or one math
// function, as Typed OM reifies it.
const parsedNumeric = (text) => {
  const tokens = numericTokens(text.trim());
  if (tokens === null || tokens.length === 0) throw new DOMException("The text is not a numeric value.", "SyntaxError");

  const reader = { tokens, at: 0 };
  const value = numericComponent(reader);
  if (value === null || reader.at !== tokens.length) throw new DOMException("The text is not a numeric value.", "SyntaxError");

  return value;
};

const peekToken = (reader) => reader.tokens[reader.at];

const takeToken = (reader, kind) => {
  const token = reader.tokens[reader.at];
  if (!token || token.kind !== kind) return null;
  reader.at++;

  return token;
};

// numericComponent reads a number or a math function.
const numericComponent = (reader) => {
  const token = peekToken(reader);
  if (!token) return null;
  if (token.kind === "number") {
    reader.at++;
    return new CSSUnitValue(token.value, token.unit);
  }
  if (token.kind !== "function") return null;
  reader.at++;

  try {
    if (token.name === "calc") {
      const sum = calcSum(reader);
      if (sum === null || !takeToken(reader, ")")) return null;
      return sum instanceof CSSMathValue ? sum : new CSSMathSum(sum);
    }
    if (token.name === "min" || token.name === "max" || token.name === "clamp") {
      const args = [];
      do {
        const arg = calcSum(reader);
        if (arg === null) return null;
        args.push(arg);
      } while (takeToken(reader, ","));
      if (!takeToken(reader, ")")) return null;
      if (token.name === "min") return new CSSMathMin(...args);
      if (token.name === "max") return new CSSMathMax(...args);
      if (args.length !== 3) return null;
      return new CSSMathClamp(...args);
    }
  } catch (error) {
    if (error instanceof TypeError) return null;
    throw error;
  }

  return null;
};

// calcSum reads a sum of products, as calc() has them.
const calcSum = (reader) => {
  const first = calcProduct(reader);
  if (first === null) return null;

  const terms = [first];
  for (;;) {
    const token = peekToken(reader);
    if (!token || (token.kind !== "+" && token.kind !== "-")) break;
    reader.at++;
    const next = calcProduct(reader);
    if (next === null) return null;
    terms.push(token.kind === "-" ? new CSSMathNegate(next) : next);
  }
  if (terms.length === 1) return first;

  const simplified = simplifiedTerms(terms);
  if (simplified.length === 1) return simplified[0];

  return new CSSMathSum(...simplified);
};

// simplifiedTerms are the terms of a sum with those of one canonical
// unit added up, in that unit, where the first of them was.
const simplifiedTerms = (terms) => {
  const termOf = (term) => {
    if (term instanceof CSSUnitValue) return canonicalTerm(term.value, term.unit);
    if (term instanceof CSSMathNegate && term.value instanceof CSSUnitValue) {
      const inner = canonicalTerm(term.value.value, term.value.unit);
      return { value: -inner.value, units: inner.units };
    }
    return null;
  };
  const keyOf = (term) => {
    const units = Object.keys(term.units);
    return units.length === 0 ? "number" : units[0];
  };

  const groups = new Map();
  for (const term of terms) {
    const canonical = termOf(term);
    if (canonical === null) continue;
    const key = keyOf(canonical);
    groups.set(key, (groups.get(key) || 0) + 1);
  }

  const out = [];
  const placed = new Map();
  for (const term of terms) {
    const canonical = termOf(term);
    const key = canonical && keyOf(canonical);
    if (canonical === null || groups.get(key) === 1) {
      out.push(term);
      continue;
    }
    if (placed.has(key)) {
      out[placed.get(key)].value += canonical.value;
      continue;
    }
    placed.set(key, out.length);
    out.push(new CSSUnitValue(canonical.value, key));
  }

  return out;
};

const calcProduct = (reader) => {
  const first = calcValue(reader);
  if (first === null) return null;

  const factors = [first];
  for (;;) {
    const token = peekToken(reader);
    if (!token || (token.kind !== "*" && token.kind !== "/")) break;
    reader.at++;
    const next = calcValue(reader);
    if (next === null) return null;
    factors.push(token.kind === "/" ? new CSSMathInvert(next) : next);
  }

  return factors.length === 1 ? first : new CSSMathProduct(...factors);
};

const calcValue = (reader) => {
  if (takeToken(reader, "(")) {
    const inner = calcSum(reader);
    if (inner === null || !takeToken(reader, ")")) return null;
    return inner;
  }

  return numericComponent(reader);
};

// ---- the factories: CSS.px(1) and the like

const numericFactories = {};
const factoryNames = { q: "Q", hz: "Hz", khz: "kHz" };
for (const unit of ["number", "percent", ...Object.keys(unitTypes)]) {
  numericFactories[factoryNames[unit] ?? unit] = (value) => new CSSUnitValue(+value, unit);
}

// ---- values still to be parsed

const unparsedMembers = (members) => {
  const list = [];
  for (const member of members) {
    list.push(member instanceof CSSVariableReferenceValue ? member : String(member));
  }

  return list;
};

class CSSUnparsedValue extends CSSStyleValue {
  constructor(members) {
    super();
    if (members === null || typeof members !== "object" || !(Symbol.iterator in members)) {
      throw new TypeError("A CSSUnparsedValue is made of a sequence.");
    }
    unparsedLists.set(this, unparsedMembers(members));
    return unparsedProxy(this);
  }

  get length() { return unparsedLists.get(unparsedTargets.get(this) ?? this).length; }

  [Symbol.iterator]() { return unparsedLists.get(unparsedTargets.get(this) ?? this)[Symbol.iterator](); }

  toString() {
    const members = unparsedLists.get(unparsedTargets.get(this) ?? this);
    let text = "";
    members.forEach((member, i) => {
      const previous = members[i - 1];
      const bothText = typeof member === "string" && typeof previous === "string";
      const touching = bothText && previous !== "" && member !== "" && !/\s$/.test(previous) && !/^\s/.test(member);
      if (touching) text += "/**/";
      text += String(member);
    });

    return text;
  }
}
const unparsedLists = new WeakMap();
const unparsedTargets = new WeakMap();

const indexOfKey = (key) => {
  if (typeof key !== "string") return -1;
  const index = Number(key);
  if (!Number.isInteger(index) || index < 0 || String(index) !== key) return -1;

  return index;
};

// unparsedProxy is value read and written by index, as a
// CSSUnparsedValue is.
const unparsedProxy = (value) => {
  const list = unparsedLists.get(value);
  const proxy = new Proxy(value, {
    get(target, key, receiver) {
      const index = indexOfKey(key);
      if (index >= 0) return list[index];
      return Reflect.get(target, key, receiver);
    },
    set(target, key, member, receiver) {
      const index = indexOfKey(key);
      if (index < 0) return Reflect.set(target, key, member, receiver);
      if (index > list.length) throw new RangeError("A CSSUnparsedValue is written at most one past its end.");
      list[index] = unparsedMembers([member])[0];
      return true;
    },
    has(target, key) {
      const index = indexOfKey(key);
      if (index >= 0) return index < list.length;
      return Reflect.has(target, key);
    },
    ownKeys(target) {
      return [...list.keys()].map(String).concat(Reflect.ownKeys(target));
    },
    getOwnPropertyDescriptor(target, key) {
      const index = indexOfKey(key);
      if (index >= 0 && index < list.length) {
        return { value: list[index], writable: true, enumerable: true, configurable: true };
      }
      return Reflect.getOwnPropertyDescriptor(target, key);
    },
  });
  unparsedTargets.set(proxy, value);

  return proxy;
};

const variableName = (name) => {
  const text = String(name);
  if (!text.startsWith("--")) throw new TypeError(`${text} is not the name of a custom property.`);

  return text;
};

class CSSVariableReferenceValue {
  #variable;
  #fallback;

  constructor(variable, fallback = null) {
    this.#variable = variableName(variable);
    if (fallback !== null && !(fallback instanceof CSSUnparsedValue)) {
      throw new TypeError("The fallback of a variable is a CSSUnparsedValue.");
    }
    this.#fallback = fallback;
  }

  get variable() { return this.#variable; }
  set variable(name) { this.#variable = variableName(name); }
  get fallback() { return this.#fallback; }

  toString() {
    if (this.#fallback === null) return `var(${this.#variable})`;

    return `var(${this.#variable},${this.#fallback})`;
  }
}

// ---- transforms

const lengthOrPercentage = (value, name) => {
  const numeric = rectified(value);
  if (!typeMatches(numeric[TYPE](), "length", true)) {
    throw new TypeError(`The ${name} is not a length or a percentage.`);
  }

  return numeric;
};

const lengthOnly = (value, name) => {
  const numeric = rectified(value);
  if (!typeMatches(numeric[TYPE](), "length")) throw new TypeError(`The ${name} is not a length.`);

  return numeric;
};

const angleOnly = (value, name) => {
  const numeric = rectified(value);
  if (!typeMatches(numeric[TYPE](), "angle")) throw new TypeError(`The ${name} is not an angle.`);

  return numeric;
};

const numberOnly = (value, name) => {
  const numeric = rectified(value);
  if (!typeMatches(numeric[TYPE](), null)) throw new TypeError(`The ${name} is not a number.`);

  return numeric;
};

// pxOf, degOf and numberOf are a value of a transform as a matrix
// needs it, or a TypeError for one of a relative unit.
const fixedIn = (value, unit) => {
  try {
    return value.to(unit).value;
  } catch {
    throw new TypeError(`A transform with a value that is not in absolute ${unit} has no matrix.`);
  }
};

class CSSTransformComponent {
  #flat = true;

  constructor() {
    if (new.target === CSSTransformComponent) throw new TypeError("Illegal constructor");
  }

  get is2D() { return this.#flat; }
  set is2D(flat) { this.#flat = Boolean(flat); }

  toMatrix() {
    const matrix = new DOMMatrix();
    this[MATRIX](matrix);
    if (this.is2D) {
      const held = matrixOf(matrix);
      return DOMMatrix.fromMatrix({
        a: held.values[0], b: held.values[1], c: held.values[4], d: held.values[5], e: held.values[12], f: held.values[13],
      });
    }

    return matrix;
  }
}
const MATRIX = Symbol("matrix");

class CSSTranslate extends CSSTransformComponent {
  #x;
  #y;
  #z;

  constructor(x, y, z = undefined) {
    super();
    this.#x = lengthOrPercentage(x, "x");
    this.#y = lengthOrPercentage(y, "y");
    this.#z = z === undefined ? new CSSUnitValue(0, "px") : lengthOnly(z, "z");
    this.is2D = z === undefined;
  }

  get x() { return this.#x; }
  set x(value) { this.#x = lengthOrPercentage(value, "x"); }
  get y() { return this.#y; }
  set y(value) { this.#y = lengthOrPercentage(value, "y"); }
  get z() { return this.#z; }
  set z(value) { this.#z = lengthOnly(value, "z"); }

  [MATRIX](matrix) {
    matrix.translateSelf(fixedIn(this.#x, "px"), fixedIn(this.#y, "px"), this.is2D ? 0 : fixedIn(this.#z, "px"));
  }

  toString() {
    if (this.is2D) return `translate(${this.#x}, ${this.#y})`;

    return `translate3d(${this.#x}, ${this.#y}, ${this.#z})`;
  }
}

class CSSRotate extends CSSTransformComponent {
  #x;
  #y;
  #z;
  #angle;

  constructor(...args) {
    super();
    if (args.length === 1) {
      this.#x = new CSSUnitValue(0, "number");
      this.#y = new CSSUnitValue(0, "number");
      this.#z = new CSSUnitValue(1, "number");
      this.#angle = angleOnly(args[0], "angle");
      return;
    }
    if (args.length !== 4) throw new TypeError("A rotation takes an angle, or a vector and an angle.");

    this.#x = numberOnly(args[0], "x");
    this.#y = numberOnly(args[1], "y");
    this.#z = numberOnly(args[2], "z");
    this.#angle = angleOnly(args[3], "angle");
    this.is2D = false;
  }

  get x() { return this.#x; }
  set x(value) { this.#x = numberOnly(value, "x"); }
  get y() { return this.#y; }
  set y(value) { this.#y = numberOnly(value, "y"); }
  get z() { return this.#z; }
  set z(value) { this.#z = numberOnly(value, "z"); }
  get angle() { return this.#angle; }
  set angle(value) { this.#angle = angleOnly(value, "angle"); }

  [MATRIX](matrix) {
    const angle = fixedIn(this.#angle, "deg");
    if (this.is2D) {
      matrix.rotateAxisAngleSelf(0, 0, 1, angle);
      return;
    }
    matrix.rotateAxisAngleSelf(fixedIn(this.#x, "number"), fixedIn(this.#y, "number"), fixedIn(this.#z, "number"), angle);
  }

  toString() {
    if (this.is2D) return `rotate(${this.#angle})`;

    return `rotate3d(${this.#x}, ${this.#y}, ${this.#z}, ${this.#angle})`;
  }
}

class CSSScale extends CSSTransformComponent {
  #x;
  #y;
  #z;

  constructor(x, y, z = undefined) {
    super();
    this.#x = numberOnly(x, "x");
    this.#y = numberOnly(y, "y");
    this.#z = z === undefined ? new CSSUnitValue(1, "number") : numberOnly(z, "z");
    this.is2D = z === undefined;
  }

  get x() { return this.#x; }
  set x(value) { this.#x = numberOnly(value, "x"); }
  get y() { return this.#y; }
  set y(value) { this.#y = numberOnly(value, "y"); }
  get z() { return this.#z; }
  set z(value) { this.#z = numberOnly(value, "z"); }

  [MATRIX](matrix) {
    const z = this.is2D ? 1 : fixedIn(this.#z, "number");
    matrix.scaleSelf(fixedIn(this.#x, "number"), fixedIn(this.#y, "number"), z);
  }

  toString() {
    if (this.is2D) return `scale(${this.#x}, ${this.#y})`;

    return `scale3d(${this.#x}, ${this.#y}, ${this.#z})`;
  }
}

// isZero is whether value is a CSSUnitValue of 0.
const isZero = (value) => value instanceof CSSUnitValue && value.value === 0;

class CSSSkew extends CSSTransformComponent {
  #ax;
  #ay;

  constructor(ax, ay) {
    super();
    this.#ax = angleOnly(ax, "ax");
    this.#ay = angleOnly(ay, "ay");
  }

  get ax() { return this.#ax; }
  set ax(value) { this.#ax = angleOnly(value, "ax"); }
  get ay() { return this.#ay; }
  set ay(value) { this.#ay = angleOnly(value, "ay"); }
  get is2D() { return true; }
  set is2D(_) {}

  [MATRIX](matrix) {
    const tanX = Math.tan(degreesToRadians(fixedIn(this.#ax, "deg")));
    const tanY = Math.tan(degreesToRadians(fixedIn(this.#ay, "deg")));
    matrix.multiplySelf({ a: 1, b: tanY, c: tanX, d: 1, e: 0, f: 0 });
  }

  toString() {
    if (isZero(this.#ay)) return `skew(${this.#ax})`;

    return `skew(${this.#ax}, ${this.#ay})`;
  }
}

class CSSSkewX extends CSSTransformComponent {
  #ax;

  constructor(ax) {
    super();
    this.#ax = angleOnly(ax, "ax");
  }

  get ax() { return this.#ax; }
  set ax(value) { this.#ax = angleOnly(value, "ax"); }
  get is2D() { return true; }
  set is2D(_) {}

  [MATRIX](matrix) { matrix.skewXSelf(fixedIn(this.#ax, "deg")); }

  toString() { return `skewX(${this.#ax})`; }
}

class CSSSkewY extends CSSTransformComponent {
  #ay;

  constructor(ay) {
    super();
    this.#ay = angleOnly(ay, "ay");
  }

  get ay() { return this.#ay; }
  set ay(value) { this.#ay = angleOnly(value, "ay"); }
  get is2D() { return true; }
  set is2D(_) {}

  [MATRIX](matrix) { matrix.skewYSelf(fixedIn(this.#ay, "deg")); }

  toString() { return `skewY(${this.#ay})`; }
}

// perspectiveLength is a CSSPerspectiveValue: a length, or the keyword
// none.
const perspectiveLength = (value) => {
  if (typeof value === "string" || value instanceof CSSKeywordValue) {
    const keyword = keywordOf(value);
    if (keyword.value.toLowerCase() !== "none") throw new TypeError("A perspective's keyword is none.");
    return keyword;
  }

  return lengthOnly(value, "length");
};

class CSSPerspective extends CSSTransformComponent {
  #length;

  constructor(length) {
    super();
    this.#length = perspectiveLength(length);
  }

  get length() { return this.#length; }
  set length(value) { this.#length = perspectiveLength(value); }
  get is2D() { return false; }
  set is2D(_) {}

  [MATRIX](matrix) {
    if (this.#length instanceof CSSKeywordValue) return;
    const distance = Math.max(fixedIn(this.#length, "px"), 1);
    matrix.multiplySelf({ m34: -1 / distance });
  }

  toString() {
    const length = this.#length;
    if (length instanceof CSSUnitValue && length.value < 0) return `perspective(calc(${length}))`;

    return `perspective(${length})`;
  }
}

class CSSMatrixComponent extends CSSTransformComponent {
  #matrix;

  constructor(matrix, options = undefined) {
    super();
    if (!(matrix instanceof DOMMatrixReadOnly)) throw new TypeError("A CSSMatrixComponent is made of a DOMMatrixReadOnly.");
    this.#matrix = DOMMatrix.fromMatrix(matrix);
    const dictionary = dictionaryOf(options, "CSSMatrixComponentOptions");
    this.is2D = dictionary.is2D === undefined ? matrix.is2D : Boolean(dictionary.is2D);
  }

  get matrix() { return this.#matrix; }
  set matrix(value) {
    if (!(value instanceof DOMMatrixReadOnly)) throw new TypeError("A CSSMatrixComponent's matrix is a DOMMatrixReadOnly.");
    this.#matrix = value;
  }

  [MATRIX](matrix) { matrix.multiplySelf(this.#matrix); }

  toString() {
    const m = this.#matrix;
    if (this.is2D) return `matrix(${[m.a, m.b, m.c, m.d, m.e, m.f].map(cssNumber).join(", ")})`;

    const values = [m.m11, m.m12, m.m13, m.m14, m.m21, m.m22, m.m23, m.m24,
      m.m31, m.m32, m.m33, m.m34, m.m41, m.m42, m.m43, m.m44];
    return `matrix3d(${values.map(cssNumber).join(", ")})`;
  }
}

const transformComponents = (transforms) => {
  const list = [...transforms];
  for (const component of list) {
    if (!(component instanceof CSSTransformComponent)) throw new TypeError("A transform is made of CSSTransformComponents.");
  }

  return list;
};

class CSSTransformValue extends CSSStyleValue {
  constructor(transforms) {
    super();
    if (transforms === null || typeof transforms !== "object" || !(Symbol.iterator in transforms)) {
      throw new TypeError("A CSSTransformValue is made of a sequence.");
    }
    const list = transformComponents(transforms);
    if (list.length === 0) throw new TypeError("A CSSTransformValue has at least one component.");
    transformLists.set(this, list);

    return transformProxy(this);
  }

  get length() { return transformListOf(this).length; }
  get is2D() { return transformListOf(this).every((component) => component.is2D); }

  toMatrix() {
    const matrix = new DOMMatrix();
    for (const component of transformListOf(this)) matrix.multiplySelf(component.toMatrix());

    return matrix;
  }

  [Symbol.iterator]() { return transformListOf(this)[Symbol.iterator](); }

  toString() { return transformListOf(this).map(String).join(" "); }
}
const transformLists = new WeakMap();
const transformTargets = new WeakMap();
const transformListOf = (value) => transformLists.get(transformTargets.get(value) ?? value);

const transformProxy = (value) => {
  const list = transformLists.get(value);
  const proxy = new Proxy(value, {
    get(target, key, receiver) {
      const index = indexOfKey(key);
      if (index >= 0) return list[index];
      return Reflect.get(target, key, receiver);
    },
    set(target, key, component, receiver) {
      const index = indexOfKey(key);
      if (index < 0) return Reflect.set(target, key, component, receiver);
      if (index > list.length) throw new RangeError("A CSSTransformValue is written at most one past its end.");
      list[index] = transformComponents([component])[0];
      return true;
    },
    has(target, key) {
      const index = indexOfKey(key);
      if (index >= 0) return index < list.length;
      return Reflect.has(target, key);
    },
    ownKeys(target) {
      return [...list.keys()].map(String).concat(Reflect.ownKeys(target));
    },
    getOwnPropertyDescriptor(target, key) {
      const index = indexOfKey(key);
      if (index >= 0 && index < list.length) {
        return { value: list[index], writable: true, enumerable: true, configurable: true };
      }
      return Reflect.getOwnPropertyDescriptor(target, key);
    },
  });
  transformTargets.set(proxy, value);

  return proxy;
};

// CSSImageValue is an image of a property, opaque to scripts.
class CSSImageValue extends CSSStyleValue {
  constructor() {
    super();
    throw new TypeError("Illegal constructor");
  }
}

for (const [name, factory] of Object.entries(numericFactories)) CSS[name] = factory;
