// ---- what is at a point of the view

// placeNamed are the two numbers a script names a point by, both needed and finite.
const placeNamed = (at) => {
  if (at.length < 2) throw new TypeError(`2 arguments required, but only ${at.length} present.`);
  return at.slice(0, 2).map(finite);
};

// rootAt is the root of the page for a point of the view, where nothing else may be; null past
// the view's edges.
const rootAt = (x, y) => {
  const inside = x >= 0 && y >= 0 && x < window.innerWidth && y < window.innerHeight;
  return inside ? document.documentElement : null;
};

// caretAt is the place of a caret at a point, as a node and an offset in it, null past the
// view's edges: in a text or in a field, else beside what is drawn whole, a picture, or at the
// start of an element that holds no text.
const drawnWhole = /^(img|canvas|video|audio|iframe|embed|object|input|select|meter|progress|svg)$/;
const caretAt = (x, y) => {
  const element = document.elementFromPoint(x, y);
  if (element === null) return null;

  const place = host("caretAt", x, y);
  if (place) {
    const node = wrap(place[0]);
    return { node, offset: unitsIn(node instanceof Text ? node.data : node.value, place[1]) };
  }
  if (!drawnWhole.test(element.localName) || !element.parentNode) return { node: element, offset: 0 };

  const box = element.getBoundingClientRect();
  const after = x > box.x + box.width / 2 ? 1 : 0;
  return { node: element.parentNode, offset: indexIn(element) + after };
};

const caretKey = Symbol("caret");
class CaretPosition {
  #range;
  constructor(key, node, offset) {
    if (key !== caretKey) illegal();
    this.offsetNode = node;
    this.offset = offset;
    this.#range = node instanceof Text ? caretRange({ node, offset }) : null;
  }
  getClientRect() { return this.#range ? this.#range.getBoundingClientRect() : null; }
}
define(window, { CaretPosition });

const caretRange = ({ node, offset }) => {
  const range = document.createRange();
  range.setStart(node, offset);
  range.collapse(true);
  return range;
};
define(Document.prototype, {
  caretPositionFromPoint(...at) {
    const point = placeNamed(at);
    const caret = this[PAGE] ? caretAt(...point) : null;
    return caret && new CaretPosition(caretKey, caret.node, caret.offset);
  },
  // caretRangeFromPoint stands before a field, as nothing in one can be named.
  caretRangeFromPoint(x = 0, y = 0) {
    const caret = this[PAGE] ? caretAt(...placeNamed([x, y])) : null;
    if (caret === null) return null;
    const field = caret.node instanceof HTMLInputElement || caret.node instanceof HTMLTextAreaElement;
    return caretRange(field ? { node: caret.node.parentNode, offset: indexIn(caret.node) } : caret);
  },
});
