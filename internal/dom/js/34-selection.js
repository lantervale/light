// ---- the selection of the page's text

// picked is the selection as scripts see it: its range, which moves with
// the tree, whether it goes from the range's end to its start, and told,
// what light said it has selected when the two last agreed.
const picked = { range: null, backward: false, told: "" };

// unitsIn is how many UTF-16 units the first characters of text take.
const unitsIn = (text, characters) => Array.from(text).slice(0, characters).join("").length;

const rangeBetween = (anchor, anchorAt, focus, focusAt) => {
  const backward = pointsCompared(focus, focusAt, anchor, anchorAt) < 0;
  const state = backward
    ? { sn: focus, so: focusAt, en: anchor, eo: anchorAt }
    : { sn: anchor, so: anchorAt, en: focus, eo: focusAt };

  return { backward, range: liveRange(state, Object.create(Range.prototype)) };
};

// textEnds are the first and the last place a range holds in text that is
// drawn, null when it holds none: a script's text is not.
const textEnds = ({ sn, so, en, eo }) => {
  const texts = sn instanceof Text ? [sn] : [];
  const stop = kidAt(en, eo) || followingIn(en, null, true);
  const within = sn === en && sn instanceof Text;
  let node = within ? null : kidAt(sn, so) || followingIn(sn, null, true);
  for (; node && node !== stop; node = followingIn(node, null)) {
    if (node instanceof Text) texts.push(node);
  }

  const drawn = (text) => host("drawn", text[REF]);
  const first = texts.find(drawn);
  if (!first) return null;
  const last = texts.findLast(drawn);
  return [[first, first === sn ? so : 0], [last, last === en ? eo : last.length]];
};

// tellSelection has light select what the picked range holds.
const tellSelection = () => {
  const ends = picked.range && textEnds(rangeState(picked.range));
  if (ends) {
    const [anchor, focus] = picked.backward ? ends.reverse() : ends;
    host("selectText", anchor[0][REF], anchor[1], focus[0][REF], focus[1]);
  } else {
    host("selectNoText");
  }

  picked.told = host("selectedEnds").join();
};

// tellSelectionMoved gives the page one selectionchange, in a task of
// its own, for the changes since the last.
let selectionToTell = false;
const tellSelectionMoved = () => {
  if (selectionToTell) return;
  selectionToTell = true;

  setTimeout(() => {
    selectionToTell = false;
    dispatch(document, trusted(new Event("selectionchange")));
  }, 0);
};

const sameSelection = (range, backward) => {
  const before = picked.range;
  if (!range || !before) return range === before;

  const was = rangeState(before), is = rangeState(range);
  const sameStart = was.sn === is.sn && was.so === is.so;
  const sameEnd = was.en === is.en && was.eo === is.eo;
  return sameStart && sameEnd && picked.backward === backward;
};

const choose = (range, backward) => {
  if (!sameSelection(range, backward)) tellSelectionMoved();

  picked.range = range;
  picked.backward = backward;
  tellSelection();
};

// selectedNow is picked, after what the reader has selected since.
const selectedNow = () => {
  const ends = host("selectedEnds");
  const told = ends.join();
  if (told === picked.told) return picked;

  picked.told = told;
  tellSelectionMoved();
  if (ends.length > 0) {
    const anchor = wrap(ends[0]), focus = wrap(ends[2]);
    const made = rangeBetween(anchor, unitsIn(anchor.data, ends[1]), focus, unitsIn(focus.data, ends[3]));
    Object.assign(picked, made);
  } else if (picked.range && !collapsedAt(rangeState(picked.range))) {
    // Text that left the page took light's selection along, but only
    // collapsed the range.
    picked.range = null;
  }

  return picked;
};

const inThisDocument = (node) => rooted(node) === document;
const selectionEnd = (focus) => {
  const { range, backward } = selectedNow();
  if (!range) return [null, 0];

  const { sn, so, en, eo } = rangeState(range);
  return focus === backward ? [sn, so] : [en, eo];
};
const pickedRange = () => {
  const { range } = selectedNow();
  if (!range) throw new DOMException("Nothing is selected.", "InvalidStateError");
  return range;
};

class Selection {
  constructor() { illegal(); }
  get anchorNode() { return selectionEnd(false)[0]; }
  get anchorOffset() { return selectionEnd(false)[1]; }
  get focusNode() { return selectionEnd(true)[0]; }
  get focusOffset() { return selectionEnd(true)[1]; }
  get rangeCount() { return selectedNow().range ? 1 : 0; }
  get isCollapsed() {
    const { range } = selectedNow();
    return !range || collapsedAt(rangeState(range));
  }
  get type() {
    if (this.rangeCount === 0) return "None";
    return this.isCollapsed ? "Caret" : "Range";
  }
  get direction() {
    if (this.isCollapsed) return "none";
    return picked.backward ? "backward" : "forward";
  }
  getRangeAt(index) {
    if (arguments.length < 1) throw new TypeError("getRangeAt takes the number of a range.");
    const { range } = selectedNow();
    if (!range || index >>> 0 !== 0) throw new DOMException("There is no such range.", "IndexSizeError");
    return range;
  }
  addRange(range) {
    if (!(range instanceof Range)) throw new TypeError("addRange takes a Range.");
    if (this.rangeCount === 0 && inThisDocument(rangeState(range).sn)) choose(range, false);
  }
  removeRange(range) {
    if (!(range instanceof Range)) throw new TypeError("removeRange takes a Range.");
    if (selectedNow().range !== range) throw new DOMException("The range is not selected.", "NotFoundError");
    choose(null, false);
  }
  removeAllRanges() { choose(null, false); }
  empty() { choose(null, false); }
  collapse(node, offset = 0) {
    if (arguments.length < 1) throw new TypeError("collapse takes a node.");
    if (node === null || node === undefined) {
      choose(null, false);
      return;
    }
    this.setBaseAndExtent(node, offset, node, offset);
  }
  setPosition(node, offset = 0) { this.collapse(node, offset); }
  collapseToStart() {
    const { sn, so } = rangeState(pickedRange());
    this.collapse(sn, so);
  }
  collapseToEnd() {
    const { en, eo } = rangeState(pickedRange());
    this.collapse(en, eo);
  }
  extend(node, offset = 0) {
    aNode(node);
    if (!inThisDocument(node)) return;
    pickedRange();
    const [anchor, anchorAt] = selectionEnd(false);
    this.setBaseAndExtent(anchor, anchorAt, node, offset);
  }
  setBaseAndExtent(anchor, anchorAt, focus, focusAt) {
    if (arguments.length < 4) throw new TypeError("setBaseAndExtent takes two nodes, each with an offset.");
    anchorAt = pointGiven(anchor, anchorAt);
    focusAt = pointGiven(focus, focusAt);
    if (!inThisDocument(anchor) || !inThisDocument(focus)) return;
    const { range, backward } = rangeBetween(anchor, anchorAt, focus, focusAt);
    choose(range, backward);
  }
  selectAllChildren(node) {
    if (aNode(node) instanceof DocumentType) throw new DOMException("A doctype holds nothing.", "InvalidNodeTypeError");
    this.setBaseAndExtent(node, 0, node, kidsOf(node).length);
  }
  deleteFromDocument() {
    const { range } = selectedNow();
    if (!range) return;
    range.deleteContents();
    tellSelection();
  }
  containsNode(node, partly = false) {
    aNode(node);
    const { range } = selectedNow();
    if (!range || !inThisDocument(node)) return false;
    const state = rangeState(range);
    return containedIn(state, node) || (Boolean(partly) && range.intersectsNode(node));
  }
  toString() {
    if (selectedNow().range) tellSelection();
    return host("selectedText");
  }
}
Object.defineProperty(Selection.prototype, Symbol.toStringTag, { value: "Selection", configurable: true });
const selection = Object.create(Selection.prototype);
