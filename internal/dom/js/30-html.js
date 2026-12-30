// ---- HTML elements

class HTMLElement extends Element {
  // A class a page defined reaches this by super(), without light's
  // token: it gets the element being built (takeBuilt).
  constructor(key, ref, tag) {
    if (key !== token) return takeBuilt(new.target);
    super(key, ref, tag);
  }
  get style() { return styleOf(this); }
  set style(text) { this.setAttribute("style", text); }
  get dataset() { return datasetOf(this); }
  get innerText() { return this.textContent; }
  set innerText(text) { this.textContent = text; }
  get outerText() { return this.textContent; }
  get offsetWidth() { return Math.round(host("box", this[REF])[2]); }
  get offsetHeight() { return Math.round(host("box", this[REF])[3]); }
  get offsetLeft() { return offsetFrom(this, 0); }
  get offsetTop() { return offsetFrom(this, 1); }
  get offsetParent() { return offsetParentOf(this); }
  get isContentEditable() { return false; }
  focus(options) {
    if (!takesFocus(this)) return;
    const still = Boolean(dictionary(options).preventScroll);
    host("focus", this[REF], still, true);
  }
  blur() { host("blur", this[REF]); }
  click() {
    if (this.matches(":disabled")) return;
    const init = { bubbles: true, cancelable: true, composed: true, view: window, pointerId: -1 };
    dispatch(this, new PointerEvent("click", init));
  }
}
withHandlers(HTMLElement.prototype);

// containsAbsolute reports whether an element is the containing block
// of the absolutely positioned boxes in it: positioned, or transformed,
// filtered or given a perspective.
const containsAbsolute = (element) => {
  const style = computedStyle(element);
  if ((style.position || "static") !== "static") return true;
  return ["transform", "filter", "perspective"].some((name) => {
    const value = style.getPropertyValue(name);
    return value !== "" && value !== "none";
  });
};
// offsetParentOf is an element's offset parent (CSSOM View): the
// nearest ancestor holding its absolutely positioned boxes, a table or
// cell round a box that is not positioned, else the body; none for the
// root, any body, an element not shown and a fixed one.
const offsetParentOf = (element) => {
  if (!element.isConnected || element.localName === "body" || element === document.documentElement) return null;
  if (!host("laid", element[REF])) return null;
  const position = computedStyle(element).position || "static";
  if (position === "fixed") return null;
  for (let ancestor = element.parentElement; ancestor; ancestor = ancestor.parentElement) {
    if (ancestor === document.body || containsAbsolute(ancestor)) return ancestor;
    if (position === "static" && ["td", "th", "table"].includes(ancestor.localName)) return ancestor;
  }
  return null;
};
// scrolledAbove is how far the elements from an element's parent up to
// until, that one included, scroll their content along an axis: what
// its box moved by on the page, which its offset does not.
const scrolledAbove = (element, until, axis) => {
  let scrolled = 0;
  for (let ancestor = element.parentElement; ancestor && !scrolls(ancestor); ancestor = ancestor.parentElement) {
    scrolled += host("scrolled", ancestor[REF])[axis];
    if (ancestor === until) break;
  }

  return scrolled;
};
// offsetFrom is an element's offsetLeft (axis 0) or offsetTop (axis 1):
// from its offset parent's padding edge, or the border edge of its first
// box where that parent is an inline, or from the page where that parent
// is the body or there is none, whatever the elements between them
// scrolled.
const offsetFrom = (element, axis) => {
  const parent = offsetParentOf(element);
  const at = host("box", element[REF])[axis] + scrolledAbove(element, parent, axis);
  if (parent === null || parent === document.body) return Math.round(at + (axis ? window.scrollY : window.scrollX));
  if (computedStyle(parent).getPropertyValue("display") === "inline") {
    const first = parent.getClientRects()[0] ?? parent.getBoundingClientRect();
    const edge = axis ? first.top : first.left;

    return Math.round(at - edge);
  }
  const side = axis ? "border-top-width" : "border-left-width";
  const border = parseFloat(computedStyle(parent).getPropertyValue(side)) || 0;
  return Math.round(at - host("box", parent[REF])[axis] - border);
};

class HTMLUnknownElement extends HTMLElement {}

// absolute is a reference as an address, from the page's.
const absolute = (reference) => {
  if (reference === null || reference === "") return "";
  const parsed = host("url", String(reference), document.baseURI);
  return parsed ? parsed.href : String(reference);
};
// treeOf is the document or the shadow root a connected node is in, where
// the ids that name it are looked up.
const treeOf = (node) => (shadowsMade ? node.getRootNode() : node.ownerDocument);

// strayFields is whether the page's HTML has fields written in a form they
// are not in, as one written straight in a table.
const strayFields = host("strayFields");
// formOwner is the form a listed control belongs to: the one its form
// attribute names while it is in a document, else the one it was written in,
// else the form it is in.
const formOwner = (control) => {
  const id = ownAttr(control, "form");
  if (id !== null && control.isConnected) {
    const named = id === "" ? null : treeOf(control).getElementById(id);
    return named instanceof HTMLFormElement ? named : null;
  }
  const written = strayFields && wrap(host("formOf", control[REF]));
  if (written) return written;
  const parent = control.parentElement;
  return parent ? parent.closest("form") : null;
};
const formOf = { get() { return formOwner(this); }, configurable: true };
// listedControls are the controls a form's elements are.
const listedControls = "button, fieldset, input, object, output, select, textarea";

class HTMLAnchorElement extends HTMLElement {
  toString() { return this.href; }
}
// A link's parts read its href and, but its origin, set it: the part
// changed in the URL its href makes, nothing done while it makes none.
for (const part of ["protocol", "host", "hostname", "port", "pathname", "search", "hash", "origin"]) {
  Object.defineProperty(HTMLAnchorElement.prototype, part, {
    get() {
      const parsed = host("url", this.getAttribute("href") || "", document.baseURI);
      return parsed ? parsed[part] : "";
    },
    set(value) {
      const href = this.getAttribute("href");
      if (part === "origin" || href === null) return;
      let url;
      try {
        url = new URL(href, document.baseURI);
      } catch {
        return;
      }
      url[part] = value;
      this.setAttribute("href", url.href);
    },
    configurable: true, enumerable: true,
  });
}
accessors(HTMLAnchorElement.prototype, { text: { get() { return this.textContent; }, set(v) { this.textContent = v; } } });

// imageSide is a side of an img or an image button in px: as it is laid out, else as its
// attribute says, else its picture's own.
const imageSide = (img, name, at) => {
  const sizes = host("imageSizes", img[REF]);
  if (sizes[at] >= 0) return Math.round(sizes[at]);
  return parseInt(ownAttr(img, name), 10) || Math.round(sizes[at + 2]);
};
class HTMLImageElement extends HTMLElement {
  get complete() { return host("imageState", this[REF]) !== "loading"; }
  get naturalWidth() { return Math.round(host("imageSizes", this[REF])[2]); }
  get naturalHeight() { return Math.round(host("imageSizes", this[REF])[3]); }
  get width() { return imageSide(this, "width", 0); }
  set width(value) { this.setAttribute("width", value); }
  get height() { return imageSide(this, "height", 1); }
  set height(value) { this.setAttribute("height", value); }
  get currentSrc() { return absolute(host("shownSrc", this[REF])); }
  decode() {
    const state = host("imageState", this[REF]);
    const undecodable = () => new DOMException("The source image cannot be decoded.", "EncodingError");
    // The picture of a lazy img out of the page is not asked for: it is taken as decoded.
    if (state === "ready" || state === "unseen") return Promise.resolve();
    if (state !== "loading") return Promise.reject(undecodable());

    return new Promise((resolve, reject) => {
      const told = (event) => {
        this.removeEventListener("load", told);
        this.removeEventListener("error", told);
        if (event.type === "load") resolve();
        else reject(undecodable());
      };
      this.addEventListener("load", told);
      this.addEventListener("error", told);
    });
  }
}

// typedIn are the input types whose value is what was typed in them,
// which ui keeps apart from the attributes; another input's value is its
// value attribute, written to it so that :dir(auto) reads it.
const typedIn = new Set(["", "text", "search", "tel", "url", "email", "password", "number", "date", "time",
  "datetime-local", "month", "week", "range", "color"]);

// trimmedAs is a field's value as its type has it: an address is given
// without the spaces round it, and each of several without its own.
const trimmedAs = (field, value) => {
  if (field[TAG] !== "input") return value;
  const type = String(ownAttr(field, "type")).toLowerCase();
  if (type !== "email" && type !== "url") return value;

  const trimmed = (text) => text.replace(/^[ \t\n\f\r]+|[ \t\n\f\r]+$/g, "");
  if (type === "url" || ownAttr(field, "multiple") === null) return trimmed(value);
  return value.split(",").map(trimmed).join(",");
};
// ways are, by field, the selection a script made last and which way it goes: a
// selection the reader made since has none, as ui does not say it.
const ways = new WeakMap();
const wayOf = (field) => {
  const [from, to] = host("selection", field[REF]);
  const kept = ways.get(field);
  return kept && kept.from === from && kept.to === to ? kept.way : "none";
};
const selectionOf = (field) => [...host("selection", field[REF]), wayOf(field)].join();
// tellSelected gives the page a field's selectionchange, in a task of its own for all the
// changes since the last, and a select for each of them with the frame that comes.
const toldMoved = new WeakSet();
const tellSelected = (field) => {
  requestAnimationFrame(() => dispatch(field, trusted(new Event("select", { bubbles: true }))));
  if (toldMoved.has(field)) return;
  toldMoved.add(field);

  setTimeout(() => {
    toldMoved.delete(field);
    dispatch(field, trusted(new Event("selectionchange", { bubbles: true })));
  }, 0);
};
// caretsIn selects the text of a field between two places, each kept within its
// value and the start before the end.
const caretsIn = (field, start, end, way) => {
  const length = field.value.length;
  const to = Math.min(end >>> 0, length);
  const from = Math.min(start >>> 0, to);
  const backward = way === "backward";
  if (backward) host("select", field[REF], to, from);
  else host("select", field[REF], from, to);
  ways.set(field, { from, to, way: backward || way === "forward" ? way : "none" });
};
// selectIn is caretsIn, told to the page where it changes the selection.
const selectIn = (field, start, end, way) => {
  const before = selectionOf(field);
  caretsIn(field, start, end, way);
  if (selectionOf(field) !== before) tellSelected(field);
};
const tellsCaret = (field) => host("tellsCaret", field[REF]);
const mustTellCaret = (field) => {
  if (!tellsCaret(field)) throw new DOMException("A field of this type has no selection.", "InvalidStateError");
};
const RANGE_MODES = ["select", "start", "end", "preserve"];
// movedAlong is where a place in a field's text is once from to to became
// length characters: one after them goes along, and one within goes to within.
const movedAlong = (at, from, to, length, within) => {
  if (at > to) return at + length - (to - from);
  return at > from ? within : at;
};
// writeOver puts text in the place of a part of a field's, what is selected
// where no part is said, and selects as how says.
const writeOver = (field, text, start, end, how) => {
  const value = field.value;
  const from = Math.min(start, value.length);
  const to = Math.min(end, value.length);
  const after = from + text.length;
  const [selectedFrom, selectedTo] = host("selection", field[REF]);
  const selections = {
    select: [from, after],
    start: [from, from],
    end: [after, after],
    preserve: [
      movedAlong(selectedFrom, from, to, text.length, from),
      movedAlong(selectedTo, from, to, text.length, after),
    ],
  };

  const before = selectionOf(field);
  field.value = value.slice(0, from) + text + value.slice(to);
  caretsIn(field, ...selections[how], "none");
  if (selectionOf(field) !== before) tellSelected(field);
};
// valued is the value, the state and the selection of a form control,
// which ui keeps apart from its attributes.
const valued = {
  value: {
    get() {
      if (!isFileField(this)) return trimmedAs(this, host("value", this[REF]));
      const first = filesOf(this)[0];
      return first ? "C:\\fakepath\\" + first.name : "";
    },
    set(value) {
      if (isFileField(this)) {
        if (String(value) !== "") throw new DOMException("A script can only empty a file field.", "InvalidStateError");
        forgetFiles(this);
        return;
      }
      const text = value === null ? "" : String(value);
      if (this.localName === "input" && !typedIn.has(String(this.getAttribute("type") || "").toLowerCase())) {
        this.setAttribute("value", text);
      }
      host("setValue", this[REF], text);
    },
  },
  form: formOf,
  labels: { get() { return this.id ? document.querySelectorAll(`label[for="${CSS.escape(this.id)}"]`) : nodeList([]); } },
  selectionStart: {
    get() { return tellsCaret(this) ? host("selection", this[REF])[0] : null; },
    set(at) {
      mustTellCaret(this);
      selectIn(this, at, Math.max(at >>> 0, this.selectionEnd), wayOf(this));
    },
  },
  selectionEnd: {
    get() { return tellsCaret(this) ? host("selection", this[REF])[1] : null; },
    set(at) {
      mustTellCaret(this);
      selectIn(this, this.selectionStart, at, wayOf(this));
    },
  },
  selectionDirection: {
    get() { return tellsCaret(this) ? wayOf(this) : null; },
    set(way) {
      mustTellCaret(this);
      selectIn(this, this.selectionStart, this.selectionEnd, String(way));
    },
  },
};
const valuedMethods = {
  select() { selectIn(this, 0, this.value.length, "none"); },
  setSelectionRange(from, to, way) {
    mustTellCaret(this);
    selectIn(this, from, to, String(way));
  },
  setRangeText(text, start, end, how = "preserve") {
    if (arguments.length === 0) throw new TypeError("setRangeText needs a text.");
    if (arguments.length === 2) throw new TypeError("setRangeText needs an end with its start.");
    if (!RANGE_MODES.includes(String(how))) throw new TypeError(`"${how}" is no way to select.`);
    mustTellCaret(this);

    const [from, to] = arguments.length === 1 ? host("selection", this[REF]) : [start >>> 0, end >>> 0];
    if (from > to) throw new DOMException("The start is past the end.", "IndexSizeError");
    writeOver(this, String(text), from, to, String(how));
  },
};

class HTMLInputElement extends HTMLElement {
  get checked() { return host("checked", this[REF]); }
  set checked(on) { host("setChecked", this[REF], Boolean(on)); }
  get valueAsNumber() { return this.value === "" ? NaN : Number(this.value); }
  set valueAsNumber(value) { this.value = String(value); }
  get list() { return null; }
  get indeterminate() { return host("indeterminate", this[REF]); }
  set indeterminate(on) { host("setIndeterminate", this[REF], Boolean(on)); }
  stepUp(n = 1) { this.value = String(Number(this.value || 0) + n * (Number(this.step) || 1)); }
  stepDown(n = 1) { this.stepUp(-n); }
  get width() { return this.type === "image" ? imageSide(this, "width", 0) : 0; }
  get height() { return this.type === "image" ? imageSide(this, "height", 1) : 0; }
}
accessors(HTMLInputElement.prototype, valued);
define(HTMLInputElement.prototype, valuedMethods);

class HTMLTextAreaElement extends HTMLElement {
  get type() { return "textarea"; }
  get textLength() { return this.value.length; }
}
accessors(HTMLTextAreaElement.prototype, valued);
define(HTMLTextAreaElement.prototype, valuedMethods);
accessors(HTMLTextAreaElement.prototype, {
  defaultValue: { get() { return this.textContent; }, set(value) { this.textContent = value; } },
});

class HTMLButtonElement extends HTMLElement {}
accessors(HTMLButtonElement.prototype, { form: formOf });

class HTMLSelectElement extends HTMLElement {
  get type() { return this.multiple ? "select-multiple" : "select-one"; }
  get options() {
    return keptList(this, "options", () => liveList(HTMLOptionsCollection, () => optionsIn(this), { select: this }));
  }
  get length() { return this.options.length; }
  get selectedIndex() {
    const [first = -1] = host("chosen", this[REF]);
    return first;
  }
  set selectedIndex(i) {
    const at = Number(i), option = at >= 0 ? this.options[at] : null;
    if (option) host("byHand", option[REF], true);
    host("choose", this[REF], ...(option ? [at] : []));
  }
  get selectedOptions() {
    return keptList(this, "selectedOptions", () => liveList(HTMLCollection, () => {
      const options = itemsOf(this.options);
      return host("chosen", this[REF]).map((at) => options[at]).filter(Boolean);
    }));
  }
  get value() {
    const chosen = this.options[this.selectedIndex];
    return chosen ? chosen.value : "";
  }
  set value(value) {
    this.selectedIndex = itemsOf(this.options).findIndex((o) => o.value === String(value));
  }
  item(i) { return this.options.item(i); }
  add(option, before = null) { this.options.add(option, before); }
  remove(...at) {
    if (at.length === 0) super.remove();
    else this.options.remove(at[0]);
  }
}
accessors(HTMLSelectElement.prototype, { form: formOf });

class HTMLOptionElement extends HTMLElement {
  get value() {
    const value = this.getAttribute("value");
    return value === null ? this.textContent.trim() : value;
  }
  set value(value) { this.setAttribute("value", value); }
  get text() { return this.textContent.trim(); }
  set text(value) { this.textContent = value; }
  get label() { return this.getAttribute("label") || this.text; }
  get index() {
    const select = selectOf(this);
    return select ? itemsOf(select.options).indexOf(this) : 0;
  }
  get selected() {
    if (selectOf(this)) return host("isChosen", this[REF]);
    const marked = this.hasAttribute("selected"), loose = looseChoices.get(this);
    return loose && (loose.marked === marked || host("byHand", this[REF])) ? loose.on : marked;
  }
  set selected(on) {
    if (selectOf(this)) host("turn", this[REF], this.index, Boolean(on));
    else if (this.selected !== Boolean(on)) {
      host("byHand", this[REF], true);
      choosesLater(this, Boolean(on));
    }
  }
}

// selectOf is the select that counts an option among its own, as options.go has it.
const countsNone = new Set(["option", "hr", "datalist"]);
const selectOf = (option) => {
  let grouped = false;
  for (let at = option.parentElement; at; at = at.parentElement) {
    if (!(at instanceof HTMLElement)) continue;
    if (at instanceof HTMLSelectElement) return at;
    if (countsNone.has(at[TAG]) || grouped && at[TAG] === "optgroup") return null;
    grouped = grouped || at[TAG] === "optgroup";
  }
  return null;
};
const optionsIn = (select) => host("options", select[REF]).map(wrap);

// looseChoices are the options in no select that are chosen or not otherwise than their markup
// says, as a script or the select they left has it: on, and what the markup said then. The select
// they come to hears of it. anyLoose is whether there ever was one.
const looseChoices = new WeakMap();
let anyLoose = false;
const choosesLater = (option, on) => {
  looseChoices.set(option, { on, marked: option.hasAttribute("selected") });
  anyLoose = true;
};
const optionsAt = (node) => (node instanceof HTMLOptionElement ? [node]
  : node instanceof HTMLOptGroupElement ? [...node.querySelectorAll("option")] : []);
// choiceLeaves keeps which options are chosen of those that leave their select with child.
choiceLeaves = (child) => {
  for (const option of optionsAt(child)) {
    const on = host("leavesChosen", option[REF]);
    if (on === undefined || on === null) continue;
    if (on !== option.hasAttribute("selected")) choosesLater(option, on);
  }
};
// choiceBefore is what a select had chosen before child comes to it, with the options that come
// and whether each is chosen, null where none that comes has a choice of its own. ember goes by
// their marks, and lets go of what was chosen: choiceAfter has it chosen again.
const choiceBefore = (parent, child) => {
  if (!anyLoose || !(parent instanceof HTMLSelectElement || parent instanceof HTMLOptGroupElement)) return null;
  const select = parent.closest("select");
  const came = optionsAt(child);
  if (!select || !came.some((option) => looseChoices.has(option))) return null;

  const options = itemsOf(select.options);
  const chosen = host("chosen", select[REF]).map((at) => options[at]);
  return { select, chosen, came: came.map((option) => ({ option, on: option.selected })) };
};
const choiceAfter = ({ select, chosen, came }) => {
  for (const { option, on } of came) {
    looseChoices.delete(option);
    if (on) chosen = select.multiple ? [...chosen, option] : [option];
  }

  const options = itemsOf(select.options);
  host("rechoose", select[REF], ...chosen.map((option) => options.indexOf(option)).filter((at) => at >= 0));
};
accessors(HTMLOptionElement.prototype, {
  form: {
    get() {
      let select = this.parentElement;
      if (select instanceof HTMLOptGroupElement) select = select.parentElement;
      return select instanceof HTMLSelectElement ? select.form : null;
    },
    configurable: true,
  },
});

// owned are the controls whose form owner form is, in the order of its
// tree: those it holds, those a form attribute gives it from elsewhere in
// its document, and those written in it. An image button is one of them
// only when images says so.
const fieldsFrom = (form) => {
  if (strayFields) return form.getRootNode();
  const id = ownAttr(form, "id");
  const tree = id && form.isConnected ? treeOf(form) : null;
  return tree && foundIn(tree, `[form="${CSS.escape(id)}"]`).length > 0 ? tree : form;
};
const owned = (form, images = false) =>
  foundIn(fieldsFrom(form), listedControls)
    .filter((n) => formOwner(n) === form && (images || !(n[TAG] === "input" && ownAttr(n, "type") === "image")));

const controlsOf = (form) =>
  keptList(form, "elements", () => liveList(HTMLFormControlsCollection, () => owned(form)));
const picturesOf = (form) => {
  const own = () => foundIn(strayFields ? form.getRootNode() : form, "img").filter((picture) => formOwner(picture) === form);
  return keptList(form, "pictures", () => liveList(HTMLFormControlsCollection, own));
};

// A form answers by the number, the id and the name of its controls and of
// its pictures, before what it has itself, and by the names it was asked for
// one under, as long as that one is its own.
//
// ofAnyNode are the names no field hides, though a browser lets it: those
// of every element, which light itself reads of any node, but the ones
// it never does.
const unread = new Set(["id", "prefix", "before", "after", "slot", "part", "children"]);
const ofAnyNode = (name) => name in Element.prototype && !unread.has(name);
const askedNames = new WeakMap();
const heldNow = (form, name) => {
  const controls = listState(controlsOf(form));
  if (itemNames(controls).has(name)) return itemNamed(controls, name);
  return itemNamed(listState(picturesOf(form)), name);
};
const fieldNamed = (form, name) => {
  const found = heldNow(form, name);
  const asked = askedNames.get(form) || new Map();
  if (!found) {
    const once = asked.get(name);
    return once && formOwner(once) === form ? once : undefined;
  }

  if (found instanceof Element) {
    asked.set(name, found);
    askedNames.set(form, asked);
  }
  return found;
};
const fieldNames = (form) => {
  const names = [controlsOf(form), picturesOf(form)].flatMap((list) => [...itemNames(listState(list)).keys()]);
  return [...new Set(names)].filter((name) => listIndex(name) < 0 && !ofAnyNode(name));
};

// formOfTarget is the form a page has for the object its proxy stands before.
const formOfTarget = new WeakMap();
const shownField = (target, key) => {
  if (typeof key !== "string" || key === "" || Object.hasOwn(target, key) || ofAnyNode(key)) return undefined;
  return fieldNamed(formOfTarget.get(target), key);
};
const fieldsOf = (target) => itemsOf(controlsOf(formOfTarget.get(target)));
const formHandler = {
  get(target, key, receiver) {
    const i = listIndex(key);
    if (i >= 0) return fieldsOf(target)[i];
    const field = shownField(target, key);
    return field === undefined ? Reflect.get(target, key, receiver) : field;
  },
  has(target, key) {
    const i = listIndex(key);
    if (i >= 0) return i < fieldsOf(target).length;
    return key in target || shownField(target, key) !== undefined;
  },
  ownKeys(target) {
    const numbers = fieldsOf(target).map((_, i) => String(i));
    const names = fieldNames(formOfTarget.get(target)).filter((name) => !Object.hasOwn(target, name));
    return [...numbers, ...names, ...Reflect.ownKeys(target)];
  },
  getOwnPropertyDescriptor(target, key) {
    const i = listIndex(key);
    const value = i >= 0 ? fieldsOf(target)[i] : shownField(target, key);
    if (value !== undefined) return { value, writable: false, enumerable: i >= 0, configurable: true };
    return i >= 0 ? undefined : Reflect.getOwnPropertyDescriptor(target, key);
  },
  set(target, key, value, receiver) {
    // A field hides a property from a read alone: writing it still does what
    // it does, and one the form lacks is refused as it is defined.
    return listIndex(key) < 0 && Reflect.set(target, key, value, receiver);
  },
  defineProperty(target, key, descriptor) {
    if (listIndex(key) >= 0 || shownField(target, key) !== undefined) return false;
    return Reflect.defineProperty(target, key, descriptor);
  },
  deleteProperty(target, key) {
    const i = listIndex(key);
    if (i >= 0) return i >= fieldsOf(target).length;
    if (shownField(target, key) !== undefined) return false;
    return Reflect.deleteProperty(target, key);
  },
};

// asking are the forms being checked, or whose submit listeners are
// being told.
const asking = new WeakSet();
const requestSubmit = (form, submitter) => {
  if (asking.has(form) || !form.isConnected) return;
  asking.add(form);
  try {
    if (!sendable(form, submitter)) return;
    const event = new SubmitEvent("submit", { bubbles: true, cancelable: true, submitter });
    if (!dispatch(form, trusted(event))) return;
  } finally {
    asking.delete(form);
  }
  sendForm(form, submitter, false);
};
const resetForm = (form) => {
  if (!dispatch(form, trusted(new Event("reset", { bubbles: true, cancelable: true })))) return;
  for (const field of itemsOf(controlsOf(form))) {
    if (field instanceof HTMLInputElement) host("resetChecked", field[REF]);
    if (checkable(field)) continue;
    if (isFileField(field)) forgetFiles(field);
    else if (field instanceof HTMLSelectElement) host("resetChoice", field[REF]);
    else if (field instanceof HTMLInputElement || field instanceof HTMLTextAreaElement) field.value = field.defaultValue;
  }
};
class HTMLFormElement extends HTMLElement {
  constructor(...made) {
    super(...made);
    const form = new Proxy(this, formHandler);
    formOfTarget.set(this, form);
    return form;
  }
  get elements() { return controlsOf(this); }
  get length() { return itemsOf(controlsOf(this)).length; }
  submit() { sendForm(this, null, false); }
  requestSubmit(submitter = null) {
    if (submitter !== null) checkSubmitter(this, submitter);
    requestSubmit(this, submitter);
  }
  reset() { resetForm(this); }
}

class HTMLLabelElement extends HTMLElement {
  get control() {
    const id = this.getAttribute("for");
    return id ? document.getElementById(id) : this.querySelector("input, select, textarea, button");
  }
}
accessors(HTMLLabelElement.prototype, {
  form: {
    get() {
      const control = this.control;
      return control && control.matches(listedControls) ? formOwner(control) : null;
    },
    configurable: true,
  },
});

class HTMLTemplateElement extends HTMLElement {
  get content() { return wrap(host("content", this[REF])); }
}
class HTMLScriptElement extends HTMLElement {
  get text() { return this.textContent; }
  set text(source) { this.textContent = source; }
  static supports(type) { return type === "classic" || type === "module" || type === "importmap"; }
}
class HTMLStyleElement extends HTMLElement {
  get sheet() { return null; }
}
class HTMLLinkElement extends HTMLElement {
  get sheet() { return null; }
}
class HTMLMetaElement extends HTMLElement {}
class HTMLTitleElement extends HTMLElement {
  get text() { return this.textContent; }
  set text(value) { this.textContent = value; }
}
class HTMLBaseElement extends HTMLElement {}
class HTMLDetailsElement extends HTMLElement {}
// A dialog's methods are 42-dialogs.js's.
class HTMLDialogElement extends HTMLElement {}
class HTMLCanvasElement extends HTMLElement {
  getContext() { return null; }
  toDataURL() { return "data:,"; }
}
// An iframe's window is the facade of 57-windows.js, whatever its
// document's origin: light runs each frame's scripts in an engine of its
// own, so a page reaches no document but its own.
class HTMLIFrameElement extends HTMLElement {
  get contentWindow() { return windowOf(host("window", "of", this[REF])); }
  get contentDocument() { return kinDocument(host("window", "of", this[REF])); }
}
class HTMLMediaElement extends HTMLElement {
  play() { return Promise.reject(new DOMException("light plays no media.", "NotSupportedError")); }
  pause() {}
  load() {}
  canPlayType() { return ""; }
  get paused() { return true; }
}
class HTMLVideoElement extends HTMLMediaElement {}
class HTMLAudioElement extends HTMLMediaElement {}
class HTMLTableElement extends HTMLElement {
  get rows() { return keptList(this, "rows", () => liveList(HTMLCollection, () => foundIn(this, "tr"))); }
  get tBodies() { return keptList(this, "tBodies", () => liveList(HTMLCollection, () => foundIn(this, "tbody"))); }
}
class HTMLTableRowElement extends HTMLElement {
  get cells() {
    return keptList(this, "cells", () => liveList(HTMLCollection, () =>
      itemsOf(this.children).filter((c) => /^t[dh]$/.test(c.localName))));
  }
}
class HTMLTableCellElement extends HTMLElement {}
class HTMLProgressElement extends HTMLElement {}

const named = (...names) => names.map((name) => ({ [name]: class extends HTMLElement {} })[name]);
const [HTMLDivElement, HTMLSpanElement, HTMLParagraphElement, HTMLHeadingElement, HTMLUListElement, HTMLOListElement,
  HTMLLIElement, HTMLBodyElement, HTMLHtmlElement, HTMLHeadElement, HTMLPreElement, HTMLBRElement, HTMLHRElement,
  HTMLFieldSetElement, HTMLLegendElement, HTMLQuoteElement, HTMLTableSectionElement, HTMLMeterElement,
  HTMLDListElement, HTMLTimeElement, HTMLDataElement, HTMLPictureElement, HTMLSourceElement, HTMLObjectElement,
  HTMLEmbedElement, HTMLSlotElement, HTMLOptGroupElement, HTMLOutputElement, HTMLMenuElement, HTMLFontElement] = named(
  "HTMLDivElement", "HTMLSpanElement", "HTMLParagraphElement", "HTMLHeadingElement", "HTMLUListElement",
  "HTMLOListElement", "HTMLLIElement", "HTMLBodyElement", "HTMLHtmlElement", "HTMLHeadElement", "HTMLPreElement",
  "HTMLBRElement", "HTMLHRElement", "HTMLFieldSetElement", "HTMLLegendElement", "HTMLQuoteElement",
  "HTMLTableSectionElement", "HTMLMeterElement", "HTMLDListElement", "HTMLTimeElement", "HTMLDataElement",
  "HTMLPictureElement", "HTMLSourceElement", "HTMLObjectElement", "HTMLEmbedElement", "HTMLSlotElement",
  "HTMLOptGroupElement", "HTMLOutputElement", "HTMLMenuElement", "HTMLFontElement");
withHandlers(HTMLBodyElement.prototype, [...windowHandled]);
for (const Class of [HTMLFieldSetElement, HTMLObjectElement, HTMLOutputElement]) accessors(Class.prototype, { form: formOf });
accessors(HTMLFieldSetElement.prototype, {
  type: { get() { return "fieldset"; } },
  elements: {
    get() { return keptList(this, "elements", () => liveList(HTMLCollection, () => foundIn(this, listedControls))); },
  },
});
accessors(HTMLOutputElement.prototype, { type: { get() { return "output"; } } });
accessors(HTMLLegendElement.prototype, {
  form: { get() { return this.parentElement instanceof HTMLFieldSetElement ? this.parentElement.form : null; } },
});

const classes = {
  a: HTMLAnchorElement, img: HTMLImageElement, input: HTMLInputElement, textarea: HTMLTextAreaElement,
  button: HTMLButtonElement, select: HTMLSelectElement, option: HTMLOptionElement, form: HTMLFormElement,
  label: HTMLLabelElement, template: HTMLTemplateElement, script: HTMLScriptElement, style: HTMLStyleElement,
  link: HTMLLinkElement, meta: HTMLMetaElement, title: HTMLTitleElement, base: HTMLBaseElement,
  details: HTMLDetailsElement, dialog: HTMLDialogElement, canvas: HTMLCanvasElement, iframe: HTMLIFrameElement,
  video: HTMLVideoElement, audio: HTMLAudioElement, table: HTMLTableElement, tr: HTMLTableRowElement,
  td: HTMLTableCellElement, th: HTMLTableCellElement, progress: HTMLProgressElement, div: HTMLDivElement,
  span: HTMLSpanElement, p: HTMLParagraphElement, h1: HTMLHeadingElement, h2: HTMLHeadingElement,
  h3: HTMLHeadingElement, h4: HTMLHeadingElement, h5: HTMLHeadingElement, h6: HTMLHeadingElement,
  ul: HTMLUListElement, ol: HTMLOListElement, li: HTMLLIElement, body: HTMLBodyElement, html: HTMLHtmlElement,
  head: HTMLHeadElement, pre: HTMLPreElement, br: HTMLBRElement, hr: HTMLHRElement, fieldset: HTMLFieldSetElement,
  legend: HTMLLegendElement, blockquote: HTMLQuoteElement, q: HTMLQuoteElement, thead: HTMLTableSectionElement,
  tbody: HTMLTableSectionElement, tfoot: HTMLTableSectionElement, meter: HTMLMeterElement, dl: HTMLDListElement,
  time: HTMLTimeElement, data: HTMLDataElement, picture: HTMLPictureElement, source: HTMLSourceElement,
  object: HTMLObjectElement, embed: HTMLEmbedElement, slot: HTMLSlotElement, optgroup: HTMLOptGroupElement,
  output: HTMLOutputElement, menu: HTMLMenuElement, font: HTMLFontElement,
};
// known are the tags of HTML that have no class of their own.
const known = new Set(["section", "header", "footer", "nav", "main", "aside", "article", "strong", "em", "code",
  "kbd", "samp", "summary", "caption", "dt", "dd", "figure", "figcaption", "address", "center", "hgroup", "search",
  "b", "i", "u", "s", "small", "big", "sub", "sup", "abbr", "cite", "mark", "var", "del", "ins", "dfn", "bdi", "bdo",
  "noscript", "svg", "wbr", "ruby", "rt", "rp", "nobr"]);
const classOf = (tag) => classes[tag] || (known.has(tag) || tag.includes("-") ? HTMLElement : HTMLUnknownElement);

// An SVG element is in the page's tree, where scripts read and build
// it; light draws none.
class SVGElement extends Element {
  get style() { return styleOf(this); }
  set style(text) { this.setAttribute("style", text); }
  get dataset() { return datasetOf(this); }
  get ownerSVGElement() { return this.closest("svg"); }
  get className() { return { baseVal: this.getAttribute("class") || "", animVal: this.getAttribute("class") || "" }; }
  focus() {}
  blur() {}
  getBBox() { return new DOMRect(); }
}
withHandlers(SVGElement.prototype);
class SVGStyleElement extends SVGElement {}

// ---- the document

// The page's document is the one its window shows. A document a script
// makes (35-documents.js) is whole but has no window: nothing of it is
// fetched or shown, and no script of it runs.
const infoOf = (doc) => {
  if (doc[INFO]) return doc[INFO];
  const info = host("document", "info", doc[REF]);
  if (takesMarks(doc)) doc[INFO] = info;
  return info;
};
// The names a script may give what it creates.
const validLocal = (name) => /^[A-Za-z][^\t\n\f\r \0/>]*$/.test(name) || /^[:_\u0080-\uFFFF][-.\w:\u0080-\uFFFF]*$/.test(name);
const validPrefix = (prefix) => prefix !== "" && !/[\t\n\f\r \0/>]/.test(prefix);
const xmlNameStart = ":A-Z_a-z\\u00C0-\\u00D6\\u00D8-\\u00F6\\u00F8-\\u02FF\\u0370-\\u037D\\u037F-\\u1FFF\\u200C\\u200D\\u2070-\\u218F" +
  "\\u2C00-\\u2FEF\\u3001-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFFD\\uD800-\\uDB7F\\uDC00-\\uDFFF";
const loneSurrogate = /[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/;
const xmlName = new RegExp(`^[${xmlNameStart}][-.0-9\\u00B7\\u0300-\\u036F\\u203F\\u2040${xmlNameStart}]*$`);
const invalid = (what, name) => { throw new DOMException(`The ${what} provided ('${name}') is not a valid name.`, "InvalidCharacterError"); };
// namedIn is a qualified name checked against its namespace: the
// namespace, the prefix and the local name. qualified is one as light
// keeps an element's: the namespace as the tree names it, and the
// local name.
const namedIn = (uri, name) => {
  uri = uri === null || uri === undefined || uri === "" ? null : String(uri);
  name = String(name);
  const colon = name.indexOf(":");
  const prefix = colon < 0 ? null : name.slice(0, colon);
  const local = colon < 0 ? name : name.slice(colon + 1);
  if ((prefix !== null && !validPrefix(prefix)) || !validLocal(local)) invalid("qualified name", name);
  if ((prefix !== null && uri === null) || (prefix === "xml" && uri !== XML_NAMESPACE) ||
    ((name === "xmlns" || prefix === "xmlns") !== (uri === XMLNS_NAMESPACE))) {
    throw new DOMException(`The namespace '${uri}' does not go with the name '${name}'.`, "NamespaceError");
  }
  return [uri, prefix, local];
};
const qualified = (uri, name) => {
  const [space, prefix, local] = namedIn(uri, name);
  return [spaceOf(space), local, prefix];
};

// titleElementOf is the element that names a document: the first title of
// HTML in it, or, where it is an svg, that svg's own. Those of the
// pictures in it name the pictures.
const titleElementOf = (doc) => {
  const top = doc.documentElement;
  if (top && top[NS] === "svg" && top[TAG] === "svg") {
    return kidsOf(top).find((kid) => kid instanceof Element && kid[NS] === "svg" && kid[TAG] === "title") || null;
  }
  return foundIn(doc, "title").find((title) => title instanceof HTMLElement) || null;
};

// legacyEvents are the kinds of event createEvent knows, by the names
// it knew them by.
const legacyEvents = {
  beforeunloadevent: BeforeUnloadEvent, compositionevent: CompositionEvent, customevent: CustomEvent,
  dragevent: DragEvent, event: Event, events: Event, focusevent: FocusEvent, hashchangeevent: HashChangeEvent,
  htmlevents: Event, keyboardevent: KeyboardEvent, messageevent: MessageEvent, mouseevent: MouseEvent,
  mouseevents: MouseEvent, storageevent: StorageEvent, svgevents: Event, touchevent: TouchEvent, uievent: UIEvent,
  uievents: UIEvent,
};
// basesKnown is each page document's base URL as last read: the tree's
// version and the address it was read at, and the URL. A read in a tree
// that has not changed since answers it again, where looking for the
// base element searched the whole document each time (light#180).
const basesKnown = new WeakMap();

// partsOf are the numbers of a document's element, head and body, asked
// again once a node changed its place.
const DOC_PARTS = Symbol("parts"), DOC_PARTS_AS_OF = Symbol("parts as of");
const partsOf = (doc) => {
  if (bag.mixed) return host("document", "parts", doc[REF]);
  if (doc[DOC_PARTS_AS_OF] !== bag.places) {
    const parts = host("document", "parts", doc[REF]);
    treeRead();
    if (!takesMarks(doc)) return parts;
    doc[DOC_PARTS] = parts;
    doc[DOC_PARTS_AS_OF] = bag.places;
  }
  return doc[DOC_PARTS];
};

class Document extends Node {
  constructor(key, ref) {
    if (key !== token) {
      const made = host("document", "new", "application/xml");
      super(token, made);
      wrappers.set(made, this);
    } else if (ref === undefined) {
      super(token, pageRef);
      wrappers.set(pageRef, this);
      this[PAGE] = true;
      this[INFO] = pageInfo;
    } else {
      super(token, ref);
    }
    if (!this[PAGE]) {
      strangers = true;
      xmlAbout = xmlAbout || infoOf(this)[1];
    }
    this.readyState = this[PAGE] ? "loading" : "complete";
    this.currentScript = null;
  }
  get nodeType() { return DOCUMENT_NODE; }
  get nodeName() { return "#document"; }
  get ownerDocument() { return null; }
  get isConnected() { return true; }
  get parentNode() { return null; }
  get children() {
    return keptList(this, "children", () => liveList(HTMLCollection, () => kidsOf(this).filter((n) => n instanceof Element)));
  }
  get firstElementChild() { return this.documentElement; }
  get lastElementChild() { return this.documentElement; }
  get childElementCount() { return this.children.length; }
  get nextSibling() { return null; }
  get previousSibling() { return null; }
  get textContent() { return null; }
  set textContent(_) {}
  get documentElement() { return wrap(partsOf(this)[0]); }
  get head() { return wrap(partsOf(this)[1]); }
  get body() { return wrap(partsOf(this)[2]); }
  set body(given) {
    if (given !== null && !(given instanceof HTMLElement)) throw new TypeError("The value given is not an HTMLElement.");

    const taken = given instanceof HTMLBodyElement || given instanceof HTMLFrameSetElement;
    const current = this.body, top = this.documentElement;
    if (!taken || !top) throw new DOMException("A document's body is a body or a frameset, in its html.", "HierarchyRequestError");
    if (given === current) return;

    if (current) current.replaceWith(given);
    else top.append(given);
  }
  get scrollingElement() { return this[PAGE] ? viewRoot() : null; }
  get defaultView() { return this[PAGE] ? kinView() : null; }
  get location() { return this[PAGE] ? window.location : null; }
  set location(address) { if (this[PAGE]) window.location.href = address; }
  get URL() { return this[PAGE] ? window.location.href : infoOf(this)[2] || "about:blank"; }
  get documentURI() { return this.URL; }
  get baseURI() {
    if (!this[PAGE]) return this.URL;
    const at = window.location.href;
    const known = basesKnown.get(this);
    if (known && known.version === bag.version && known.at === at) return known.href;
    const written = host("base");
    const href = written === null ? null : host("url", written, at);
    const read = { version: bag.version, at, href: href ? href.href : at };
    basesKnown.set(this, read);
    treeRead();
    return read.href;
  }
  get domain() { return this[PAGE] ? window.location.hostname : ""; }
  get referrer() { return ""; }
  get characterSet() { return infoOf(this)[3] || "UTF-8"; }
  get charset() { return this.characterSet; }
  get inputEncoding() { return this.characterSet; }
  get compatMode() { return infoOf(this)[4] ? "BackCompat" : "CSS1Compat"; }
  get contentType() { return infoOf(this)[0]; }
  get doctype() { return kidsOf(this).find((n) => n instanceof DocumentType) || null; }
  get hidden() { return !this[PAGE]; }
  get visibilityState() { return this[PAGE] ? "visible" : "hidden"; }
  get fullscreenElement() { return null; }
  get styleSheets() { return []; }
  get timeline() { return documentTimeline; }
  getAnimations() { return animationsOf(null); }
  get fonts() {
    const ready = Promise.resolve();
    return { ready, status: "loaded", load: () => Promise.resolve([]), check: () => true, addEventListener() {}, forEach() {} };
  }
  get title() {
    if (this[PAGE]) return host("title");
    const title = titleElementOf(this);
    return title ? title.textContent.replace(/[\t\n\f\r ]+/g, " ").trim() : "";
  }
  set title(text) {
    if (this[PAGE]) {
      host("setTitle", String(text));
      return;
    }
    let title = titleElementOf(this);
    if (!title && this.head) title = this.head.appendChild(this.createElement("title"));
    if (title) title.textContent = String(text);
  }
  get cookie() { return this[PAGE] ? host("cookie") : ""; }
  set cookie(text) { if (this[PAGE]) host("setCookie", String(text)); }
  get activeElement() { return (this[PAGE] && wrap(host("active"))) || this.body; }
  hasFocus() { return Boolean(this[PAGE]); }
  get scripts() { return selected(this, "scripts", "script"); }
  get forms() { return selected(this, "forms", "form"); }
  get images() { return selected(this, "images", "img"); }
  get embeds() { return selected(this, "embeds", "embed"); }
  get plugins() { return selected(this, "embeds", "embed"); }
  get links() { return selected(this, "links", "a[href], area[href]"); }
  get anchors() { return selected(this, "anchors", "a[name]"); }
  get all() { return selected(this, "all", "*", HTMLAllCollection); }
  get applets() { return keptList(this, "applets", () => liveList(HTMLCollection, () => [])); }
  get implementation() { return keptList(this, "implementation", () => new DOMImplementation(token, this)); }

  getElementById(id) { return wrap(host("document", "byId", this[REF], String(id))); }
  querySelector(selector) { return wrap(host("query", this[PAGE] ? 0 : this[REF], String(selector), false)); }
  querySelectorAll(selector) { return wrapAll(host("query", this[PAGE] ? 0 : this[REF], String(selector), true)); }
  getElementsByTagName(tag) { return tagged(this, tag); }
  getElementsByTagNameNS(uri, tag) { return tagged(this, tag, uri === "*" ? "*" : spaceOf(uri)); }
  getElementsByClassName(names) {
    return classed(this, names);
  }
  getElementsByName(name) {
    const selector = `[name="${CSS.escape(String(name))}"]`;
    return liveList(NodeList, () => foundIn(this, selector).filter((n) => n instanceof HTMLElement));
  }
  // An element a document of HTML makes is named in lower case, and one
  // a document of XML makes as it is written: in HTML's namespace for
  // XHTML, in none for another type.
  createElement(tag) {
    tag = String(tag);
    if (!validLocal(tag)) invalid("tag name", tag);
    const [media, xml] = infoOf(this);
    const local = xml ? tag : asciiLower(tag);
    const namespace = !xml || media === "application/xhtml+xml" ? "" : NO_NS;
    const element = madeElement(host("createNamed", local, namespace, this[REF]));
    const definition = this[REF] === pageRef ? definitionOf(local, namespace) : undefined;
    return definition ? built(definition, element) : element;
  }
  createElementNS(uri, name) {
    const [space, local, prefix] = qualified(uri, name);
    prefixed = prefixed || prefix !== null;
    return madeElement(host("createNamed", local, space, this[REF], prefix));
  }
  createTextNode(text) { return wrap(host("createText", String(text), this[REF])); }
  createComment(text) { return wrap(host("createComment", text === undefined ? "" : String(text), this[REF])); }
  createDocumentFragment() { return wrap(host("create", FRAGMENT, "", this[REF])); }
  createCDATASection(text) {
    if (!infoOf(this)[1]) throw new DOMException("This operation is not supported for HTML documents.", "NotSupportedError");
    text = String(text);
    if (text.includes("]]>")) throw new DOMException("A CDATA section cannot hold ']]>'.", "InvalidCharacterError");
    return wrap(host("document", "cdata", text, this[REF]));
  }
  createProcessingInstruction(target, text) {
    target = String(target);
    text = String(text);
    if (!xmlName.test(target) || loneSurrogate.test(target)) invalid("target", target);
    if (text.includes("?>")) throw new DOMException("A processing instruction cannot hold '?>'.", "InvalidCharacterError");
    return wrap(host("document", "pi", target, text, this[REF]));
  }
  createEvent(kind) {
    if (!arguments.length) throw new TypeError("createEvent takes the kind of event.");
    const made = legacyEvents[asciiLower(String(kind))];
    if (!made) throw new DOMException("There is no such kind of event.", "NotSupportedError");
    const event = new made("");
    eventStates.get(event).made = false;
    return event;
  }
  // A node of another document comes into this one as a copy
  // (importNode) or itself (adoptNode); a document does neither.
  importNode(node, deep) {
    if (node instanceof Document) throw new DOMException("The node provided is a document, which may not be imported.", "NotSupportedError");
    // The copy of a node a kin keeps is made by the document it is for.
    if (bag.mixed && !(node instanceof Attr) && keptBy(node) !== keptBy(this)) {
      return wrap(host("document", "import", this[REF], refOf(node), Boolean(deep)));
    }
    return this.adoptNode(node instanceof Attr ? node.cloneNode() : nodeCopy(node, Boolean(deep)));
  }
  adoptNode(node) {
    if (node instanceof Document) throw new DOMException("The node provided is of type '#document', which may not be adopted.", "NotSupportedError");
    if (node instanceof Attr) return attrAdopted(this, node);
    if (node instanceof ShadowRoot) {
      throw new DOMException("The node provided is a shadow root, which may not be adopted.", "HierarchyRequestError");
    }
    const ref = refOf(node);
    const owner = ownerRef(node);
    detach(node);
    host("document", "adopt", this[REF], ref);
    ownerLeft(owner);
    return node;
  }
  cloneNode(deep) { return wrap(host("document", "clone", this[REF], Boolean(deep))); }
  evaluate(...args) { return new XPathEvaluator().evaluate(...args); }
  elementFromPoint(...at) {
    const [x, y] = placeNamed(at);
    return this[PAGE] ? wrap(host("at", x, y)) || rootAt(x, y) : null;
  }
  elementsFromPoint(...at) {
    const [x, y] = placeNamed(at);
    if (!this[PAGE]) return [];
    const found = host("allAt", x, y).map(wrap);
    const root = rootAt(x, y);
    return root === null || found.includes(root) ? found : [...found, root];
  }
  getSelection() { return this[PAGE] ? window.getSelection() : null; }
  execCommand() { return false; }
  queryCommandSupported() { return false; }
  write() { host("log", "warn", "document.write does nothing in light: the page is already built"); }
  writeln() { this.write(); }
  open() { return this; }
  close() {}
  exitFullscreen() { return Promise.resolve(); }
  append(...items) {
    if (this[PAGE] && this.documentElement) this.documentElement.append(...items);
    else if (items.length) insert(this, nodesOf(items), null);
  }
  contains(other) {
    return other === this || (other instanceof Node && other[REF] !== undefined && isAbove(this, other));
  }
}
withHandlers(Document.prototype);
define(Document.prototype, {
  prepend: parentMethods.prepend, replaceChildren: parentMethods.replaceChildren, moveBefore: parentMethods.moveBefore,
});

