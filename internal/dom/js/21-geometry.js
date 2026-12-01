// ---- geometry: points, rectangles, quadrilaterals and matrices
//
// As the Geometry Interfaces module has them. A matrix keeps its
// sixteen numbers in a Float64Array, column after column (m11, m12,
// m13, m14, m21, …), and whether it is 2D. A string a matrix is made
// of is read by light (transformList), as a transform list; the
// page multiplies its steps here.

// toDouble is value as an unrestricted double: a symbol or a BigInt
// refuses.
const toDouble = (value) => +value;

// dictionaryOf is what a Web IDL dictionary is read from: an object,
// or nothing for undefined and null.
const dictionaryOf = (init, name) => {
  if (init === undefined || init === null) return {};
  if (typeof init !== "object" && typeof init !== "function") {
    throw new TypeError(`The ${name} is not an object.`);
  }
  return init;
};

// memberOf is the member key of a dictionary as a double, undefined
// when it is left out.
const memberOf = (dictionary, key) => {
  const value = dictionary[key];
  if (value === undefined) return undefined;
  return toDouble(value);
};

// ---- points

const pointInit = (init) => {
  const dictionary = dictionaryOf(init, "DOMPointInit");
  const w = memberOf(dictionary, "w");
  const x = memberOf(dictionary, "x");
  const y = memberOf(dictionary, "y");
  const z = memberOf(dictionary, "z");

  return { x: x ?? 0, y: y ?? 0, z: z ?? 0, w: w ?? 1 };
};

let pointOf;

class DOMPointReadOnly {
  #point;

  constructor(x = 0, y = 0, z = 0, w = 1) {
    this.#point = { x: toDouble(x), y: toDouble(y), z: toDouble(z), w: toDouble(w) };
  }

  static {
    pointOf = (point) => point.#point;
  }

  static fromPoint(other) {
    const init = pointInit(other);
    return new DOMPointReadOnly(init.x, init.y, init.z, init.w);
  }

  get x() { return this.#point.x; }
  get y() { return this.#point.y; }
  get z() { return this.#point.z; }
  get w() { return this.#point.w; }

  matrixTransform(matrix) {
    const values = matrixOf(DOMMatrixReadOnly.fromMatrix(matrix)).values;
    return transformed(values, this.#point);
  }

  toJSON() {
    return { x: this.x, y: this.y, z: this.z, w: this.w };
  }
}

class DOMPoint extends DOMPointReadOnly {
  static fromPoint(other) {
    const init = pointInit(other);
    return new DOMPoint(init.x, init.y, init.z, init.w);
  }

  get x() { return pointOf(this).x; }
  set x(value) { pointOf(this).x = toDouble(value); }
  get y() { return pointOf(this).y; }
  set y(value) { pointOf(this).y = toDouble(value); }
  get z() { return pointOf(this).z; }
  set z(value) { pointOf(this).z = toDouble(value); }
  get w() { return pointOf(this).w; }
  set w(value) { pointOf(this).w = toDouble(value); }
}

// transformed is point multiplied by the matrix of values, as a column.
const transformed = (values, point) => {
  const coordinates = [point.x, point.y, point.z, point.w];
  const row = (r) => {
    let sum = 0;
    for (let k = 0; k < 4; k++) sum += values[k * 4 + r] * coordinates[k];
    return sum;
  };

  return new DOMPoint(row(0), row(1), row(2), row(3));
};

// ---- rectangles

const rectInit = (init) => {
  const dictionary = dictionaryOf(init, "DOMRectInit");
  const height = memberOf(dictionary, "height");
  const width = memberOf(dictionary, "width");
  const x = memberOf(dictionary, "x");
  const y = memberOf(dictionary, "y");

  return { x: x ?? 0, y: y ?? 0, width: width ?? 0, height: height ?? 0 };
};

// nanSafeMin and nanSafeMax are NaN when either side is, as the
// sides of a rectangle are.
const nanSafeMin = (a, b) => Math.min(a, b);
const nanSafeMax = (a, b) => Math.max(a, b);

let rectOf;

class DOMRectReadOnly {
  #rect;

  constructor(x = 0, y = 0, width = 0, height = 0) {
    this.#rect = { x: toDouble(x), y: toDouble(y), width: toDouble(width), height: toDouble(height) };
  }

  static {
    rectOf = (rect) => rect.#rect;
  }

  static fromRect(other) {
    const init = rectInit(other);
    return new DOMRectReadOnly(init.x, init.y, init.width, init.height);
  }

  get x() { return this.#rect.x; }
  get y() { return this.#rect.y; }
  get width() { return this.#rect.width; }
  get height() { return this.#rect.height; }
  get top() { return nanSafeMin(this.#rect.y, this.#rect.y + this.#rect.height); }
  get right() { return nanSafeMax(this.#rect.x, this.#rect.x + this.#rect.width); }
  get bottom() { return nanSafeMax(this.#rect.y, this.#rect.y + this.#rect.height); }
  get left() { return nanSafeMin(this.#rect.x, this.#rect.x + this.#rect.width); }

  toJSON() {
    return {
      x: this.x, y: this.y, width: this.width, height: this.height,
      top: this.top, right: this.right, bottom: this.bottom, left: this.left,
    };
  }
}

class DOMRect extends DOMRectReadOnly {
  static fromRect(other) {
    const init = rectInit(other);
    return new DOMRect(init.x, init.y, init.width, init.height);
  }

  get x() { return rectOf(this).x; }
  set x(value) { rectOf(this).x = toDouble(value); }
  get y() { return rectOf(this).y; }
  set y(value) { rectOf(this).y = toDouble(value); }
  get width() { return rectOf(this).width; }
  set width(value) { rectOf(this).width = toDouble(value); }
  get height() { return rectOf(this).height; }
  set height(value) { rectOf(this).height = toDouble(value); }
}

// DOMRectList is what getClientRects answers: the rectangles by index.
class DOMRectList {
  constructor() {
    throw new TypeError("Illegal constructor");
  }

  get length() { return rectsOf.get(this).length; }

  item(index) {
    const rects = rectsOf.get(this);
    const at = index >>> 0;
    return at < rects.length ? rects[at] : null;
  }

  [Symbol.iterator]() {
    return rectsOf.get(this)[Symbol.iterator]();
  }
}
const rectsOf = new WeakMap();

const rectList = (rects) => {
  const list = Object.create(DOMRectList.prototype);
  rectsOf.set(list, rects);
  rects.forEach((rect, i) => {
    Object.defineProperty(list, i, { value: rect, enumerable: true, configurable: true });
  });

  return list;
};

// ---- quadrilaterals

let quadOf;

class DOMQuad {
  #points;

  constructor(p1, p2, p3, p4) {
    this.#points = [p1, p2, p3, p4].map((point) => DOMPoint.fromPoint(point));
  }

  static {
    quadOf = (quad) => quad.#points;
  }

  static fromRect(other) {
    const rect = rectInit(other);
    const right = rect.x + rect.width;
    const bottom = rect.y + rect.height;

    return new DOMQuad(
      { x: rect.x, y: rect.y },
      { x: right, y: rect.y },
      { x: right, y: bottom },
      { x: rect.x, y: bottom },
    );
  }

  static fromQuad(other) {
    const dictionary = dictionaryOf(other, "DOMQuadInit");
    return new DOMQuad(dictionary.p1, dictionary.p2, dictionary.p3, dictionary.p4);
  }

  get p1() { return this.#points[0]; }
  get p2() { return this.#points[1]; }
  get p3() { return this.#points[2]; }
  get p4() { return this.#points[3]; }

  getBounds() {
    const xs = this.#points.map((point) => point.x);
    const ys = this.#points.map((point) => point.y);
    const left = xs.reduce(nanSafeMin);
    const top = ys.reduce(nanSafeMin);
    const right = xs.reduce(nanSafeMax);
    const bottom = ys.reduce(nanSafeMax);

    return new DOMRect(left, top, right - left, bottom - top);
  }

  toJSON() {
    return { p1: this.p1, p2: this.p2, p3: this.p3, p4: this.p4 };
  }
}

// ---- matrices

// The members of a matrix by their place in its Float64Array, and the
// 2D names of six of them.
const matrixMembers = ["m11", "m12", "m13", "m14", "m21", "m22", "m23", "m24",
  "m31", "m32", "m33", "m34", "m41", "m42", "m43", "m44"];
const flatNames = { a: "m11", b: "m12", c: "m21", d: "m22", e: "m41", f: "m42" };
// The members a 2D matrix keeps at 0, or at 1 for m33 and m44.
const depthMembers = ["m13", "m14", "m23", "m24", "m31", "m32", "m33", "m34", "m43", "m44"];

const identityValues = () => new Float64Array([1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1]);

const flatValues = (a, b, c, d, e, f) => new Float64Array([a, b, 0, 0, c, d, 0, 0, 0, 0, 1, 0, e, f, 0, 1]);

// multiplied is left × right.
const multiplied = (left, right) => {
  const out = new Float64Array(16);
  for (let column = 0; column < 4; column++) {
    for (let row = 0; row < 4; row++) {
      let sum = 0;
      for (let k = 0; k < 4; k++) sum += left[k * 4 + row] * right[column * 4 + k];
      out[column * 4 + row] = sum;
    }
  }

  return out;
};

const degreesToRadians = (degrees) => degrees * Math.PI / 180;

// rotation is the matrix of a turn of angle degrees around the vector
// x, y, z, as rotate3d() makes it; none for a vector of no length.
const rotation = (x, y, z, angle) => {
  const length = Math.hypot(x, y, z);
  if (length === 0) return identityValues();

  const nx = x / length;
  const ny = y / length;
  const nz = z / length;
  const half = degreesToRadians(angle) / 2;
  const sc = Math.sin(half) * Math.cos(half);
  const sq = Math.sin(half) ** 2;

  const values = identityValues();
  values[0] = 1 - 2 * (ny * ny + nz * nz) * sq;
  values[1] = 2 * (nx * ny * sq + nz * sc);
  values[2] = 2 * (nx * nz * sq - ny * sc);
  values[4] = 2 * (nx * ny * sq - nz * sc);
  values[5] = 1 - 2 * (nx * nx + nz * nz) * sq;
  values[6] = 2 * (ny * nz * sq + nx * sc);
  values[8] = 2 * (nx * nz * sq + ny * sc);
  values[9] = 2 * (ny * nz * sq - nx * sc);
  values[10] = 1 - 2 * (nx * nx + ny * ny) * sq;

  return values;
};

// inverted is the inverse of values, null when it has none.
const inverted = (m) => {
  const inverse = new Float64Array(16);
  inverse[0] = m[5] * m[10] * m[15] - m[5] * m[11] * m[14] - m[9] * m[6] * m[15]
    + m[9] * m[7] * m[14] + m[13] * m[6] * m[11] - m[13] * m[7] * m[10];
  inverse[4] = -m[4] * m[10] * m[15] + m[4] * m[11] * m[14] + m[8] * m[6] * m[15]
    - m[8] * m[7] * m[14] - m[12] * m[6] * m[11] + m[12] * m[7] * m[10];
  inverse[8] = m[4] * m[9] * m[15] - m[4] * m[11] * m[13] - m[8] * m[5] * m[15]
    + m[8] * m[7] * m[13] + m[12] * m[5] * m[11] - m[12] * m[7] * m[9];
  inverse[12] = -m[4] * m[9] * m[14] + m[4] * m[10] * m[13] + m[8] * m[5] * m[14]
    - m[8] * m[6] * m[13] - m[12] * m[5] * m[10] + m[12] * m[6] * m[9];
  inverse[1] = -m[1] * m[10] * m[15] + m[1] * m[11] * m[14] + m[9] * m[2] * m[15]
    - m[9] * m[3] * m[14] - m[13] * m[2] * m[11] + m[13] * m[3] * m[10];
  inverse[5] = m[0] * m[10] * m[15] - m[0] * m[11] * m[14] - m[8] * m[2] * m[15]
    + m[8] * m[3] * m[14] + m[12] * m[2] * m[11] - m[12] * m[3] * m[10];
  inverse[9] = -m[0] * m[9] * m[15] + m[0] * m[11] * m[13] + m[8] * m[1] * m[15]
    - m[8] * m[3] * m[13] - m[12] * m[1] * m[11] + m[12] * m[3] * m[9];
  inverse[13] = m[0] * m[9] * m[14] - m[0] * m[10] * m[13] - m[8] * m[1] * m[14]
    + m[8] * m[2] * m[13] + m[12] * m[1] * m[10] - m[12] * m[2] * m[9];
  inverse[2] = m[1] * m[6] * m[15] - m[1] * m[7] * m[14] - m[5] * m[2] * m[15]
    + m[5] * m[3] * m[14] + m[13] * m[2] * m[7] - m[13] * m[3] * m[6];
  inverse[6] = -m[0] * m[6] * m[15] + m[0] * m[7] * m[14] + m[4] * m[2] * m[15]
    - m[4] * m[3] * m[14] - m[12] * m[2] * m[7] + m[12] * m[3] * m[6];
  inverse[10] = m[0] * m[5] * m[15] - m[0] * m[7] * m[13] - m[4] * m[1] * m[15]
    + m[4] * m[3] * m[13] + m[12] * m[1] * m[7] - m[12] * m[3] * m[5];
  inverse[14] = -m[0] * m[5] * m[14] + m[0] * m[6] * m[13] + m[4] * m[1] * m[14]
    - m[4] * m[2] * m[13] - m[12] * m[1] * m[6] + m[12] * m[2] * m[5];
  inverse[3] = -m[1] * m[6] * m[11] + m[1] * m[7] * m[10] + m[5] * m[2] * m[11]
    - m[5] * m[3] * m[10] - m[9] * m[2] * m[7] + m[9] * m[3] * m[6];
  inverse[7] = m[0] * m[6] * m[11] - m[0] * m[7] * m[10] - m[4] * m[2] * m[11]
    + m[4] * m[3] * m[10] + m[8] * m[2] * m[7] - m[8] * m[3] * m[6];
  inverse[11] = -m[0] * m[5] * m[11] + m[0] * m[7] * m[9] + m[4] * m[1] * m[11]
    - m[4] * m[3] * m[9] - m[8] * m[1] * m[7] + m[8] * m[3] * m[5];
  inverse[15] = m[0] * m[5] * m[10] - m[0] * m[6] * m[9] - m[4] * m[1] * m[10]
    + m[4] * m[2] * m[9] + m[8] * m[1] * m[6] - m[8] * m[2] * m[5];

  const determinant = m[0] * inverse[0] + m[1] * inverse[4] + m[2] * inverse[8] + m[3] * inverse[12];
  if (determinant === 0 || !Number.isFinite(determinant)) return null;

  return inverse.map((value) => value / determinant);
};

// matrixInit is a DOMMatrixInit validated and fixed up: its sixteen
// values and whether it is 2D, or a TypeError.
const matrixInit = (init, flatOnly = false) => {
  const dictionary = dictionaryOf(init, flatOnly ? "DOMMatrix2DInit" : "DOMMatrixInit");
  const given = {};
  for (const key of ["a", "b", "c", "d", "e", "f", "m11", "m12", "m21", "m22", "m41", "m42"]) {
    given[key] = memberOf(dictionary, key);
  }
  if (!flatOnly) {
    for (const key of depthMembers) given[key] = memberOf(dictionary, key);
    given.is2D = dictionary.is2D === undefined ? undefined : Boolean(dictionary.is2D);
  }

  for (const [flat, member] of Object.entries(flatNames)) {
    const both = given[flat] !== undefined && given[member] !== undefined;
    if (both && !Object.is(given[flat], given[member]) && !(given[flat] === 0 && given[member] === 0)) {
      throw new TypeError(`The ${flat} and ${member} of a matrix differ.`);
    }
    given[member] = given[member] ?? given[flat];
  }

  const values = identityValues();
  matrixMembers.forEach((member, i) => {
    if (given[member] !== undefined) values[i] = given[member];
  });

  const flat = depthMembers.every((member) => values[matrixMembers.indexOf(member)] === (member === "m33" || member === "m44" ? 1 : 0));
  if (given.is2D === true && !flat) {
    throw new TypeError("A 2D matrix has 0 for its 3D members, and 1 for m33 and m44.");
  }

  return { values, flat: given.is2D ?? flat };
};

let matrixOf;

class DOMMatrixReadOnly {
  #matrix = { values: identityValues(), flat: true };

  constructor(init) {
    if (init === undefined) return;

    if (init !== null && typeof init === "object" && Symbol.iterator in init) {
      const numbers = Array.from(init, toDouble);
      this.#matrix = matrixOfSequence(numbers);
      return;
    }
    this.#matrix = matrixOfText(String(init));
  }

  static {
    matrixOf = (matrix) => matrix.#matrix;
  }

  static fromMatrix(other) {
    return matrixMade(DOMMatrixReadOnly, matrixInit(other));
  }

  static fromFloat32Array(array) {
    if (!(array instanceof Float32Array)) throw new TypeError("The array is not a Float32Array.");
    return matrixMade(DOMMatrixReadOnly, matrixOfSequence(Array.from(array)));
  }

  static fromFloat64Array(array) {
    if (!(array instanceof Float64Array)) throw new TypeError("The array is not a Float64Array.");
    return matrixMade(DOMMatrixReadOnly, matrixOfSequence(Array.from(array)));
  }

  get is2D() { return this.#matrix.flat; }

  get isIdentity() {
    const identity = identityValues();
    return this.#matrix.values.every((value, i) => value === identity[i]);
  }

  translate(tx, ty, tz) { return matrixCopy(this).translateSelf(tx, ty, tz); }
  scale(scaleX, scaleY, scaleZ, originX, originY, originZ) {
    return matrixCopy(this).scaleSelf(scaleX, scaleY, scaleZ, originX, originY, originZ);
  }
  scaleNonUniform(scaleX = 1, scaleY = 1) { return matrixCopy(this).scaleSelf(scaleX, scaleY, 1, 0, 0, 0); }
  scale3d(scale, originX, originY, originZ) { return matrixCopy(this).scale3dSelf(scale, originX, originY, originZ); }
  rotate(rotX, rotY, rotZ) { return matrixCopy(this).rotateSelf(rotX, rotY, rotZ); }
  rotateFromVector(x, y) { return matrixCopy(this).rotateFromVectorSelf(x, y); }
  rotateAxisAngle(x, y, z, angle) { return matrixCopy(this).rotateAxisAngleSelf(x, y, z, angle); }
  skewX(sx) { return matrixCopy(this).skewXSelf(sx); }
  skewY(sy) { return matrixCopy(this).skewYSelf(sy); }
  multiply(other) { return matrixCopy(this).multiplySelf(other); }
  flipX() { return matrixCopy(this).multiplySelf({ a: -1, b: 0, c: 0, d: 1, e: 0, f: 0 }); }
  flipY() { return matrixCopy(this).multiplySelf({ a: 1, b: 0, c: 0, d: -1, e: 0, f: 0 }); }
  inverse() { return matrixCopy(this).invertSelf(); }

  transformPoint(point) {
    const init = pointInit(point);
    return transformed(this.#matrix.values, init);
  }

  toFloat32Array() { return new Float32Array(this.#matrix.values); }
  toFloat64Array() { return new Float64Array(this.#matrix.values); }

  toJSON() {
    const json = {};
    for (const name of Object.keys(flatNames)) json[name] = this[name];
    for (const member of matrixMembers) json[member] = this[member];
    json.is2D = this.is2D;
    json.isIdentity = this.isIdentity;

    return json;
  }

  toString() {
    const { values, flat } = this.#matrix;
    if (!values.every(Number.isFinite)) {
      throw new DOMException("A matrix with an infinite or NaN member has no string.", "InvalidStateError");
    }
    if (flat) {
      const six = [values[0], values[1], values[4], values[5], values[12], values[13]];
      return `matrix(${six.join(", ")})`;
    }

    return `matrix3d(${Array.from(values).join(", ")})`;
  }
}

class DOMMatrix extends DOMMatrixReadOnly {
  static fromMatrix(other) {
    return matrixMade(DOMMatrix, matrixInit(other));
  }

  static fromFloat32Array(array) {
    if (!(array instanceof Float32Array)) throw new TypeError("The array is not a Float32Array.");
    return matrixMade(DOMMatrix, matrixOfSequence(Array.from(array)));
  }

  static fromFloat64Array(array) {
    if (!(array instanceof Float64Array)) throw new TypeError("The array is not a Float64Array.");
    return matrixMade(DOMMatrix, matrixOfSequence(Array.from(array)));
  }

  multiplySelf(other) {
    const matrix = matrixOf(this);
    const init = matrixInit(other);
    matrix.values = multiplied(matrix.values, init.values);
    matrix.flat = matrix.flat && init.flat;

    return this;
  }

  preMultiplySelf(other) {
    const matrix = matrixOf(this);
    const init = matrixInit(other);
    matrix.values = multiplied(init.values, matrix.values);
    matrix.flat = matrix.flat && init.flat;

    return this;
  }

  translateSelf(tx = 0, ty = 0, tz = 0) {
    const matrix = matrixOf(this);
    const translation = identityValues();
    translation[12] = toDouble(tx);
    translation[13] = toDouble(ty);
    translation[14] = toDouble(tz);
    matrix.values = multiplied(matrix.values, translation);
    if (translation[14] !== 0) matrix.flat = false;

    return this;
  }

  scaleSelf(scaleX = 1, scaleY = undefined, scaleZ = 1, originX = 0, originY = 0, originZ = 0) {
    const matrix = matrixOf(this);
    const sx = toDouble(scaleX);
    const sy = scaleY === undefined ? sx : toDouble(scaleY);
    const sz = toDouble(scaleZ);
    const ox = toDouble(originX);
    const oy = toDouble(originY);
    const oz = toDouble(originZ);

    this.translateSelf(ox, oy, oz);
    const scaling = identityValues();
    scaling[0] = sx;
    scaling[5] = sy;
    scaling[10] = sz;
    matrix.values = multiplied(matrix.values, scaling);
    this.translateSelf(-ox, -oy, -oz);
    if (sz !== 1 || oz !== 0) matrix.flat = false;

    return this;
  }

  scale3dSelf(scale = 1, originX = 0, originY = 0, originZ = 0) {
    const s = toDouble(scale);
    this.scaleSelf(s, s, s, originX, originY, originZ);

    return this;
  }

  rotateSelf(rotX = 0, rotY = undefined, rotZ = undefined) {
    let x = toDouble(rotX);
    let y = rotY === undefined ? 0 : toDouble(rotY);
    let z = rotZ === undefined ? 0 : toDouble(rotZ);
    if (rotY === undefined && rotZ === undefined) {
      z = x;
      x = 0;
      y = 0;
    }

    const matrix = matrixOf(this);
    matrix.values = multiplied(matrix.values, rotation(0, 0, 1, z));
    matrix.values = multiplied(matrix.values, rotation(0, 1, 0, y));
    matrix.values = multiplied(matrix.values, rotation(1, 0, 0, x));
    if (x !== 0 || y !== 0) matrix.flat = false;

    return this;
  }

  rotateFromVectorSelf(x = 0, y = 0) {
    const angle = Math.atan2(toDouble(y), toDouble(x)) * 180 / Math.PI;
    const matrix = matrixOf(this);
    matrix.values = multiplied(matrix.values, rotation(0, 0, 1, angle));

    return this;
  }

  rotateAxisAngleSelf(x = 0, y = 0, z = 0, angle = 0) {
    const ax = toDouble(x);
    const ay = toDouble(y);
    const az = toDouble(z);
    const matrix = matrixOf(this);
    matrix.values = multiplied(matrix.values, rotation(ax, ay, az, toDouble(angle)));
    if (ax !== 0 || ay !== 0) matrix.flat = false;

    return this;
  }

  skewXSelf(sx = 0) {
    const matrix = matrixOf(this);
    const skew = identityValues();
    skew[4] = Math.tan(degreesToRadians(toDouble(sx)));
    matrix.values = multiplied(matrix.values, skew);

    return this;
  }

  skewYSelf(sy = 0) {
    const matrix = matrixOf(this);
    const skew = identityValues();
    skew[1] = Math.tan(degreesToRadians(toDouble(sy)));
    matrix.values = multiplied(matrix.values, skew);

    return this;
  }

  invertSelf() {
    const matrix = matrixOf(this);
    const inverse = inverted(matrix.values);
    if (inverse === null) {
      matrix.values = new Float64Array(16).fill(NaN);
      matrix.flat = false;
      return this;
    }
    matrix.values = inverse;

    return this;
  }

  setMatrixValue(transformList) {
    const made = matrixOfText(String(transformList));
    const matrix = matrixOf(this);
    matrix.values = made.values;
    matrix.flat = made.flat;

    return this;
  }
}

// Each member of a matrix, by its name and its 2D name, read from both
// interfaces and written to a DOMMatrix: a 3D member written other
// than as a 2D matrix has it makes the matrix 3D.
for (const [i, member] of matrixMembers.entries()) {
  const names = [member, ...Object.keys(flatNames).filter((flat) => flatNames[flat] === member)];
  const resting = member === "m33" || member === "m44" ? 1 : 0;
  const depth = depthMembers.includes(member);
  for (const name of names) {
    Object.defineProperty(DOMMatrixReadOnly.prototype, name, {
      get() { return matrixOf(this).values[i]; },
      configurable: true,
    });
    Object.defineProperty(DOMMatrix.prototype, name, {
      get() { return matrixOf(this).values[i]; },
      set(value) {
        const matrix = matrixOf(this);
        matrix.values[i] = toDouble(value);
        if (depth && matrix.values[i] !== resting) matrix.flat = false;
      },
      configurable: true,
    });
  }
}

// matrixOfSequence is the matrix of six numbers (2D) or sixteen.
const matrixOfSequence = (numbers) => {
  if (numbers.length === 6) return { values: flatValues(...numbers), flat: true };
  if (numbers.length === 16) return { values: new Float64Array(numbers), flat: false };

  throw new TypeError(`A matrix is made of 6 or 16 numbers, not ${numbers.length}.`);
};

// transformSteps are what each function of a transform list does to
// the matrix it multiplies, its arguments in px, deg or numbers.
const transformSteps = {
  matrix: (m, args) => m.multiplySelf(matrixMade(DOMMatrix, matrixOfSequence(args))),
  matrix3d: (m, args) => m.multiplySelf(matrixMade(DOMMatrix, matrixOfSequence(args))),
  translate: (m, [x, y = 0]) => m.translateSelf(x, y, 0),
  translatex: (m, [x]) => m.translateSelf(x, 0, 0),
  translatey: (m, [y]) => m.translateSelf(0, y, 0),
  translatez: (m, [z]) => m.translateSelf(0, 0, z),
  translate3d: (m, [x, y, z]) => m.translateSelf(x, y, z),
  scale: (m, [x, y = x]) => m.scaleSelf(x, y, 1),
  scalex: (m, [x]) => m.scaleSelf(x, 1, 1),
  scaley: (m, [y]) => m.scaleSelf(1, y, 1),
  scalez: (m, [z]) => m.scaleSelf(1, 1, z),
  scale3d: (m, [x, y, z]) => m.scaleSelf(x, y, z),
  rotate: (m, [angle]) => m.rotateAxisAngleSelf(0, 0, 1, angle),
  rotatez: (m, [angle]) => m.rotateAxisAngleSelf(0, 0, 1, angle),
  rotatex: (m, [angle]) => m.rotateAxisAngleSelf(1, 0, 0, angle),
  rotatey: (m, [angle]) => m.rotateAxisAngleSelf(0, 1, 0, angle),
  rotate3d: (m, [x, y, z, angle]) => m.rotateAxisAngleSelf(x, y, z, angle),
  skew: (m, [ax, ay = 0]) => {
    const tanX = Math.tan(degreesToRadians(ax));
    const tanY = Math.tan(degreesToRadians(ay));
    return m.multiplySelf({ a: 1, b: tanY, c: tanX, d: 1, e: 0, f: 0 });
  },
  skewx: (m, [angle]) => m.skewXSelf(angle),
  skewy: (m, [angle]) => m.skewYSelf(angle),
  perspective: (m, [distance]) => {
    if (distance === undefined) return m;
    const depth = Math.max(distance, 1);
    return m.multiplySelf({ m34: -1 / depth });
  },
};

// matrixOfText is the matrix of a transform list, as light reads it;
// the empty string is the identity.
const matrixOfText = (text) => {
  if (text === "") return { values: identityValues(), flat: true };

  const list = host("transformList", text);
  const matrix = new DOMMatrix();
  for (const step of list.steps) transformSteps[step.name](matrix, step.args);

  return { values: matrixOf(matrix).values, flat: list.flat };
};

// matrixMade is a new matrix of Class holding made.
const matrixMade = (Class, made) => {
  const matrix = new Class();
  const held = matrixOf(matrix);
  held.values = made.values;
  held.flat = made.flat;

  return matrix;
};

// matrixCopy is a DOMMatrix holding what matrix does, for the operations
// of a DOMMatrixReadOnly to change.
const matrixCopy = (matrix) => {
  const held = matrixOf(matrix);
  return matrixMade(DOMMatrix, { values: new Float64Array(held.values), flat: held.flat });
};
