// The page's side of light's bindings. Every file of this folder is one
// part of a single function, run once per page before its scripts: what
// it declares is local to it, and only what it sets on globalThis shows.
// host is the one way into light: host(op, ...args), plain values only.
const light = globalThis.__light;
delete globalThis.__light;
const window = globalThis;
// The engine's own, for a timer given a text: a page may put another in its place.
const ownEval = eval;
// treeReads are the questions to light that leave the tree as it is:
// any other makes the live lists of nodes read it again
// (15-collections.js).
const treeReads = new Set(["doc", "top", "handles", "tag", "parent", "children", "child", "sibling", "connected", "contains", "above", "placing",
  "holdsAny", "elementCount", "unnumber",
  "compare", "text", "html", "query", "matches", "closest", "drawn", "formOf", "strayFields", "byId", "byName", "base", "global", "attr", "attrs", "value", "chosen", "isChosen", "options", "leavesChosen", "byHand", "selectedText",
  "selectedEnds", "selectText", "selectNoText",
  "checked", "selection", "active", "validity", "box", "laid", "at", "allAt", "caretAt", "hasCapture", "viewport", "viewAt", "viewKept", "viewExtent", "heed",
  "watchSight", "watchSize", "unwatch", "media", "watchMedia", "unwatchMedia", "now", "where", "log", "url", "urlWith", "document", "attribute", "list", "own",
  "owner", "xml", "tagged", "markup", "computed", "computedStyle", "styleChanges",
  "keepObject", "revokeObject", "handlerMade", "timerRuns"]);
// placeless are the operations that change the tree and leave every node
// where it is: what is above a node, its parent, the parts of a document
// stand after them.
const placeless = new Set(["setAttr", "removeAttr", "attribute", "createNamed"]);
// windowReads are the questions about windows that change nothing.
const windowReads = new Set(["table", "parent", "top", "length", "child", "named", "closed", "of", "kin", "entered",
  "element", "aims"]);
const treeChanged = (op) => {
  bag.version++;
  if (!placeless.has(op)) bag.places++;
};
// What light refuses under a DOM name ("SyntaxError: …") is thrown as
// the DOMException of that name.
const host = (...args) => {
  const op = args[0];
  if ((op === "query" || op === "matches" || op === "closest") && validityAsked.test(args[2])) tellValidity(args[1]);
  const reads = (treeReads.has(op) || (op === "window" && windowReads.has(args[1]))) &&
    (op !== "document" || treeReads.has(args[1])) && (op !== "attribute" || treeReads.has(args[2]));
  if (!reads) treeChanged(op);
  try {
    return light(...args);
  } catch (error) {
    const named = /^(SyntaxError|QuotaExceededError|HierarchyRequestError|NotFoundError|SecurityError|DataCloneError|NotSupportedError|InvalidCharacterError|InvalidModificationError): (.*)$/s.exec(error.message);
    if (named) throw new DOMException(named[2], named[1]);
    throw error;
  } finally {
    // What a script read while light was at it is read again.
    if (!reads) treeChanged(op);
  }
};

// errorCodes are the numbers the exceptions of the DOM had before they
// had names, which scripts still read.
const errorCodes = {
  INDEX_SIZE_ERR: 1, DOMSTRING_SIZE_ERR: 2, HIERARCHY_REQUEST_ERR: 3, WRONG_DOCUMENT_ERR: 4, INVALID_CHARACTER_ERR: 5,
  NO_DATA_ALLOWED_ERR: 6, NO_MODIFICATION_ALLOWED_ERR: 7, NOT_FOUND_ERR: 8, NOT_SUPPORTED_ERR: 9,
  INUSE_ATTRIBUTE_ERR: 10, INVALID_STATE_ERR: 11, SYNTAX_ERR: 12, INVALID_MODIFICATION_ERR: 13, NAMESPACE_ERR: 14,
  INVALID_ACCESS_ERR: 15, VALIDATION_ERR: 16, TYPE_MISMATCH_ERR: 17, SECURITY_ERR: 18, NETWORK_ERR: 19, ABORT_ERR: 20,
  URL_MISMATCH_ERR: 21, QUOTA_EXCEEDED_ERR: 22, TIMEOUT_ERR: 23, INVALID_NODE_TYPE_ERR: 24, DATA_CLONE_ERR: 25,
};
const codeOf = {
  IndexSizeError: 1, HierarchyRequestError: 3, WrongDocumentError: 4, InvalidCharacterError: 5,
  NoModificationAllowedError: 7, NotFoundError: 8, NotSupportedError: 9, InUseAttributeError: 10,
  InvalidStateError: 11, SyntaxError: 12, InvalidModificationError: 13, NamespaceError: 14, InvalidAccessError: 15,
  TypeMismatchError: 17, SecurityError: 18, NetworkError: 19, AbortError: 20, URLMismatchError: 21,
  QuotaExceededError: 22, TimeoutError: 23, InvalidNodeTypeError: 24, DataCloneError: 25,
};
class DOMException extends Error {
  constructor(message = "", name = "Error") {
    super(message);
    this.name = name;
  }
  get code() { return Object.hasOwn(codeOf, this.name) ? codeOf[this.name] : 0; }
}

const define = (target, properties) => {
  for (const name of Object.keys(properties)) {
    Object.defineProperty(target, name, {
      value: properties[name], writable: true, configurable: true, enumerable: false,
    });
  }
};
const accessors = (prototype, properties) => {
  for (const name of Object.keys(properties)) {
    const { get, set } = properties[name];
    Object.defineProperty(prototype, name, { get, set, configurable: true, enumerable: true });
  }
};
const illegal = () => { throw new TypeError("Illegal constructor"); };
for (const [name, value] of Object.entries(errorCodes)) {
  for (const target of [DOMException, DOMException.prototype]) {
    Object.defineProperty(target, name, { value, enumerable: true });
  }
}


// report tells of an exception nothing caught: the window's error
// listeners first, then light, unless one of them took it.
let reporting = false;
const report = (error) => {
  const message = error instanceof Error ? `${error.name}: ${error.message}` : String(error);
  const stack = error && error.stack ? String(error.stack) : "";
  try {
    if (!reporting) {
      reporting = true;
      const [filename, lineno, colno] = host("where", stack);
      const event = new ErrorEvent("error", { cancelable: true, message: "Uncaught " + message, filename, lineno, colno, error });
      if (!dispatch(window, trusted(event))) return;
    }
    host("uncaught", message, stack);
  } catch (_) { /* nothing more to tell */ } finally {
    reporting = false;
  }
};
// stoppers put back what a script of the page's may be stopped in the midst of: the engine runs no
// finally of a run that it stops. Each is called once such a run has ended, with nothing of the page's
// below it, so what counts or marks something under way begins anew.
const stoppers = [];
const afterStop = (putBack) => { stoppers.push(putBack); };
afterStop(() => { reporting = false; });
// runPromises runs what promises left to do, unless a script of the page waits
// below: turning is set while light called for a turn of its own, and
// acting counts the callbacks that are running.
const runPromises = () => {
  if (bag.turning && bag.acting === 0) host("promises");
};
// kept calls fn, a task of light's own, and reports what it throws in
// place of throwing it.
const kept = (fn, self, args) => {
  try {
    return fn.apply(self, args);
  } catch (error) {
    report(error);
    return undefined;
  } finally {
    runPromises();
  }
};
// guarded calls fn, a page's, in the same way. What its promises left runs
// once it ends, before the next callback.
const guarded = (fn, self, args) => {
  bag.acting++;
  try {
    return fn.apply(self, args);
  } catch (error) {
    report(error);
    return undefined;
  } finally {
    bag.acting--;
    runPromises();
  }
};
// turn runs act, of light's own, as a turn of the page.
const turn = (act) => {
  const outer = bag.turning;
  bag.turning = true;
  try {
    return act();
  } finally {
    bag.turning = outer;
  }
};

// ---- events

const NONE = 0, CAPTURING = 1, AT_TARGET = 2, BUBBLING = 3;
const now = () => host("now");

// What an event is stays off it, in a map no script of a page reaches:
// a page sees it through the attributes of Event alone, and writes
// none of it, whether light made the event least of all. The map is
// one the windows of kin share (05-kin.js), so an event made in one is
// sent in another.
const eventStates = bag.events || (bag.events = new WeakMap());
const eventState = (event) => {
  const state = eventStates.get(event);
  if (!state) throw new TypeError("Illegal invocation");
  return state;
};
// dictionary is what a script gave where a dictionary is taken:
// nothing is an empty one, and a value that is no object is refused.
const dictionary = (given) => {
  if (given === undefined || given === null) return {};
  if (typeof given !== "object" && typeof given !== "function") throw new TypeError("A dictionary is an object.");
  return given;
};
// eventInit is the dictionary an event is made with, of all that its class
// was given: with nothing at all, not even undefined, it has no type.
const eventInit = (given, all) => {
  if (all.length === 0) throw new TypeError("An event needs a type.");
  return dictionary(given);
};
const trustedOf = Object.getOwnPropertyDescriptor({ get isTrusted() { return eventState(this).trusted; } }, "isTrusted");
trustedOf.configurable = false;
// trusted marks an event as light's own, not a script's.
const trusted = (event) => {
  eventStates.get(event).trusted = true;
  return event;
};
// currentEvent is the event whose listener is running, window.event.
let currentEvent;
afterStop(() => { currentEvent = undefined; });

class Event {
  constructor(type, init) {
    if (arguments.length === 0) throw new TypeError("Event needs a type");
    init = dictionary(init);
    eventStates.set(this, {
      type: String(type), bubbles: Boolean(init.bubbles), cancelable: Boolean(init.cancelable),
      composed: Boolean(init.composed), target: null, currentTarget: null, phase: NONE, prevented: false,
      trusted: false, time: now(), stopped: false, halted: false, path: [], sent: false, went: false, passive: false, made: true,
    });
    Object.defineProperty(this, "isTrusted", trustedOf);
  }
  get type() { return eventState(this).type; }
  get target() { return eventState(this).target; }
  get srcElement() { return eventState(this).target; }
  get currentTarget() { return eventState(this).currentTarget; }
  get eventPhase() { return eventState(this).phase; }
  get bubbles() { return eventState(this).bubbles; }
  get cancelable() { return eventState(this).cancelable; }
  get composed() { return eventState(this).composed; }
  get defaultPrevented() { return eventState(this).prevented; }
  get timeStamp() { return eventState(this).time; }
  preventDefault() {
    const state = eventState(this);
    if (state.cancelable && !state.passive) state.prevented = true;
  }
  stopPropagation() { eventState(this).stopped = true; }
  stopImmediatePropagation() {
    const state = eventState(this);
    state.stopped = state.halted = true;
  }
  composedPath() {
    const state = eventState(this);
    return state.steps ? openPath(state.steps, state.currentTarget) : state.path.slice();
  }
  get returnValue() { return !eventState(this).prevented; }
  set returnValue(value) { if (!value) this.preventDefault(); }
  get cancelBubble() { return eventState(this).stopped; }
  set cancelBubble(value) { if (value) eventState(this).stopped = true; }
  initEvent(type, bubbles = false, cancelable = false) {
    const state = eventState(this);
    if (!arguments.length) throw new TypeError("An event is set up with its type.");
    if (state.sent) return;
    Object.assign(state, {
      made: true, stopped: false, halted: false, prevented: false, trusted: false, target: null,
      type: String(type), bubbles: Boolean(bubbles), cancelable: Boolean(cancelable),
    });
  }
}
define(Event, { NONE, CAPTURING_PHASE: CAPTURING, AT_TARGET, BUBBLING_PHASE: BUBBLING });
define(Event.prototype, { NONE, CAPTURING_PHASE: CAPTURING, AT_TARGET, BUBBLING_PHASE: BUBBLING });

class CustomEvent extends Event {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    eventStates.get(this).detail = dictionary(init).detail === undefined ? null : init.detail;
  }
  get detail() { return eventState(this).detail; }
  initCustomEvent(type, bubbles = false, cancelable = false, detail = null) {
    if (!arguments.length) throw new TypeError("An event is set up with its type.");
    if (eventState(this).sent) return;
    this.initEvent(type, bubbles, cancelable);
    eventStates.get(this).detail = detail;
  }
}
// aView is the window an event is of: null, or a Window.
const aView = (view) => {
  if (view === null || view === undefined) return null;
  if (typeof view !== "object" || view.window !== view) throw new TypeError("The view of an event is a Window.");
  return view;
};
class UIEvent extends Event {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    this.view = aView(init.view);
    this.detail = init.detail || 0;
  }
  initUIEvent(type, bubbles = false, cancelable = false, view = null, detail = 0) {
    if (!arguments.length) throw new TypeError("An event is set up with its type.");
    if (eventState(this).sent) return;
    this.initEvent(type, bubbles, cancelable);
    this.view = aView(view);
    this.detail = detail | 0;
  }
}
const modifierOf = { Control: "ctrlKey", Shift: "shiftKey", Alt: "altKey", Meta: "metaKey" };
const modifiers = (event, init) => {
  for (const key of ["ctrlKey", "shiftKey", "altKey", "metaKey"]) event[key] = Boolean(init[key]);
  event.getModifierState = (key) => Boolean(event[modifierOf[key]]);
};
// scrolledAt is how far the page was scrolled when a mouse event was
// sent, or is, for one that never was.
const scrolledAt = (event) => eventState(event).scrolled || host("viewAt");
// paddingEdge is where the padding box of an event's target begins in the
// page, which is where the page does for a target that is no element.
const paddingEdge = (target) => {
  if (!(target instanceof Element)) return [0, 0];
  const [x, y] = host("box", target[REF]);
  const [left, top] = host("clientBox", target[REF]);
  const [scrollX, scrollY] = host("viewAt");
  return [x + left + scrollX, y + top + scrollY];
};
class MouseEvent extends UIEvent {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    modifiers(this, init);
    for (const key of ["clientX", "clientY", "screenX", "screenY", "button", "buttons", "movementX", "movementY"]) {
      this[key] = Number(init[key]) || 0;
    }
    this.relatedTarget = init.relatedTarget || null;
  }
  get x() { return this.clientX; }
  get y() { return this.clientY; }
  get pageX() { return this.clientX + scrolledAt(this)[0]; }
  get pageY() { return this.clientY + scrolledAt(this)[1]; }
  get offsetX() { return this.pageX - paddingEdge(this.target)[0]; }
  get offsetY() { return this.pageY - paddingEdge(this.target)[1]; }
  initMouseEvent(type, bubbles, cancelable, view, detail, screenX = 0, screenY = 0, clientX = 0, clientY = 0,
    ctrlKey = false, altKey = false, shiftKey = false, metaKey = false, button = 0, relatedTarget = null) {
    if (!arguments.length) throw new TypeError("An event is set up with its type.");
    if (eventState(this).sent) return;
    this.initUIEvent(type, bubbles, cancelable, view, detail);
    modifiers(this, { ctrlKey, altKey, shiftKey, metaKey });
    Object.assign(this, {
      screenX: Number(screenX) || 0, screenY: Number(screenY) || 0, clientX: Number(clientX) || 0,
      clientY: Number(clientY) || 0, button: Number(button) || 0, relatedTarget,
    });
  }
}
class PointerEvent extends MouseEvent {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    this.pointerId = Number(init.pointerId) || 0;
    this.pointerType = String(init.pointerType ?? "");
    this.isPrimary = Boolean(init.isPrimary);
    this.width = Number(init.width ?? 1);
    this.height = Number(init.height ?? 1);
    this.pressure = Number(init.pressure) || 0;
  }
}
// keyCodeOf is the number older scripts know a key by.
const keyCodes = {
  Backspace: 8, Tab: 9, Enter: 13, Shift: 16, Control: 17, Alt: 18, Escape: 27, " ": 32, PageUp: 33, PageDown: 34,
  End: 35, Home: 36, ArrowLeft: 37, ArrowUp: 38, ArrowRight: 39, ArrowDown: 40, Delete: 46,
};
const keyCodeOf = (key) => {
  if (key in keyCodes) return keyCodes[key];
  return /^[a-z0-9]$/i.test(key) ? key.toUpperCase().charCodeAt(0) : 0;
};
class KeyboardEvent extends UIEvent {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    modifiers(this, init);
    this.key = init.key || "";
    this.code = init.code || "";
    this.repeat = Boolean(init.repeat);
    this.location = init.location >>> 0;
    this.isComposing = Boolean(init.isComposing);
    this.keyCode = this.which = init.keyCode || init.which || keyCodeOf(this.key);
    this.charCode = init.charCode >>> 0;
  }
  initKeyboardEvent(type, bubbles, cancelable, view, key = "", location = 0, ctrlKey = false, altKey = false,
    shiftKey = false, metaKey = false) {
    if (!arguments.length) throw new TypeError("An event is set up with its type.");
    if (eventState(this).sent) return;
    this.initUIEvent(type, bubbles, cancelable, view, 0);
    modifiers(this, { ctrlKey, altKey, shiftKey, metaKey });
    Object.assign(this, { key: String(key), location: location >>> 0 });
  }
}
class InputEvent extends UIEvent {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    this.data = init.data === undefined ? null : init.data;
    this.inputType = init.inputType || "";
    this.isComposing = false;
  }
}
class FocusEvent extends UIEvent {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    this.relatedTarget = init.relatedTarget || null;
  }
}
class SubmitEvent extends Event {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    const { submitter = null } = init;
    if (submitter !== null && !(submitter instanceof HTMLElement)) {
      throw new TypeError("The submitter of a SubmitEvent is an HTMLElement.");
    }
    this.submitter = submitter;
  }
}
class PopStateEvent extends Event {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    this.state = init.state === undefined ? null : init.state;
  }
}
class HashChangeEvent extends Event {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    this.oldURL = init.oldURL || "";
    this.newURL = init.newURL || "";
  }
}
class ErrorEvent extends Event {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    this.message = init.message || "";
    this.filename = init.filename || "";
    this.lineno = init.lineno || 0;
    this.colno = init.colno || 0;
    this.error = init.error === undefined ? null : init.error;
  }
}
class PromiseRejectionEvent extends Event {
  constructor(type, init) {
    if (arguments.length < 2 || init === null || typeof init !== "object" || !("promise" in init)) {
      throw new TypeError("A PromiseRejectionEvent needs a type and a promise.");
    }
    super(type, init);
    this.promise = Promise.resolve(init.promise);
    this.reason = init.reason;
  }
}
class ProgressEvent extends Event {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    this.lengthComputable = Boolean(init.lengthComputable);
    this.loaded = init.loaded || 0;
    this.total = init.total || 0;
  }
}
class MediaQueryListEvent extends Event {
  #media;
  #matches;

  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    this.#media = init.media === undefined ? "" : String(init.media);
    this.#matches = Boolean(init.matches);
  }
  get media() { return this.#media; }
  get matches() { return this.#matches; }
}
class StorageEvent extends Event {}
class MessageEvent extends Event {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    this.data = init.data === undefined ? null : init.data;
    this.origin = init.origin === undefined ? "" : String(init.origin);
    this.lastEventId = init.lastEventId === undefined ? "" : String(init.lastEventId);
    this.source = init.source || null;
    this.ports = Object.freeze(Array.from(init.ports || []));
  }
  initMessageEvent(type, bubbles, cancelable, data = null, origin = "", lastEventId = "", source = null, ports = []) {
    this.initEvent(type, bubbles, cancelable);
    this.data = data;
    this.origin = String(origin);
    this.lastEventId = String(lastEventId);
    this.source = source;
    this.ports = Object.freeze(Array.from(ports));
  }
}
// timedEvent is what an event of an animation or a transition is made
// with: the name it is of under nameKey, its elapsed time and its
// pseudo-element, each with its default.
const timedEvent = (init, nameKey) => {
  const given = dictionary(init);
  const name = given[nameKey] === undefined ? "" : String(given[nameKey]);
  const elapsed = given.elapsedTime === undefined ? 0 : finite(given.elapsedTime);
  const pseudo = given.pseudoElement === undefined ? "" : String(given.pseudoElement);

  const animation = given.animation ?? null;
  if (animation !== null && !(animation instanceof Animation)) throw new TypeError("An event's animation is an Animation.");

  return { [nameKey]: name, elapsedTime: elapsed, pseudoElement: pseudo, animation };
};
class TransitionEvent extends Event {
  constructor(...args) {
    super(...args);
    Object.assign(eventStates.get(this), timedEvent(args[1], "propertyName"));
  }
  get propertyName() { return eventState(this).propertyName; }
  get animation() { return eventState(this).animation; }
  get elapsedTime() { return eventState(this).elapsedTime; }
  get pseudoElement() { return eventState(this).pseudoElement; }
}
class AnimationEvent extends Event {
  constructor(...args) {
    super(...args);
    Object.assign(eventStates.get(this), timedEvent(args[1], "animationName"));
  }
  get animationName() { return eventState(this).animationName; }
  get animation() { return eventState(this).animation; }
  get elapsedTime() { return eventState(this).elapsedTime; }
  get pseudoElement() { return eventState(this).pseudoElement; }
}
class WheelEvent extends MouseEvent {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    for (const key of ["deltaX", "deltaY", "deltaZ"]) this[key] = Number(init[key]) || 0;
    this.deltaMode = init.deltaMode >>> 0;
  }
}
define(WheelEvent, { DOM_DELTA_PIXEL: 0, DOM_DELTA_LINE: 1, DOM_DELTA_PAGE: 2 });
class TouchEvent extends UIEvent {}
class DragEvent extends MouseEvent {}
class ClipboardEvent extends Event {}
class CompositionEvent extends UIEvent {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    this.data = init.data === undefined ? "" : String(init.data);
  }
}
class BeforeUnloadEvent extends Event {}
class PageTransitionEvent extends Event {}

// listenersOf is the listeners of a target by type, kept apart from the
// target so nothing of them shows on it.
const registry = bag.listeners;
const listenersOf = (target, create) => {
  let lists = registry.get(target);
  if (!lists && create) {
    lists = new Map();
    registry.set(target, lists);
  }
  return lists;
};
const capturing = (options) => (options !== null && (typeof options === "object" || typeof options === "function")
  ? Boolean(options.capture) : Boolean(options));
// A listener of scrolling by touch or by the wheel that does not say is
// passive on the window, the document, its element and its body.
const scrollTypes = new Set(["touchstart", "touchmove", "wheel", "mousewheel"]);
const passiveByDefault = (target, type) => scrollTypes.has(type) && (target === window || target === document ||
  target === document.documentElement || target === document.body);
// activation is what a click does besides its listeners (41-activation.js).
let activation = () => null;

// heardBy are the listeners of a target for a type in the order they came, its on… handler among
// them where it was first set. That hears nothing by capturing.
const heardBy = (target, type, capture) => {
  const lists = listenersOf(target);
  const list = lists ? (lists.get(type) || []).slice() : [];
  if (capture || handsToWindow(target, type) || !handlerOf(target, type)) return list;

  const place = placesOf(target)[type] || 0;
  const later = list.findIndex((listener) => listener.place > place);
  list.splice(later < 0 ? list.length : later, 0, inlineOf(target, type));
  return list;
};
// inlineOf is the on… handler of a target as one of its listeners: what it is when its turn comes, as
// one before may change it, and removed once it lost the place it has now.
const inlineOf = (target, type) => {
  const place = placesOf(target)[type];
  return {
    capture: false,
    inline: true,
    get callback() { return handlerOf(target, type); },
    get removed() { return placesOf(target)[type] !== place || !handlerOf(target, type); },
  };
};

// invoke runs the listeners of one target for one phase.
const invoke = (target, event, phase, capture = phase === CAPTURING) => {
  const state = eventStates.get(event);
  state.currentTarget = target;
  state.phase = phase;
  for (const listener of heardBy(target, event.type, capture)) {
    if (listener.removed) continue;
    if (Boolean(listener.capture) !== capture) continue;
    if (listener.once) target.removeEventListener(event.type, listener.callback, listener.capture);
    state.passive = Boolean(listener.passive);
    const callback = listener.callback;
    const outer = currentEvent;
    currentEvent = event;
    let result;
    if (listener.inline && target === window && event instanceof ErrorEvent) {
      result = guarded(callback, target, [event.message, event.filename, event.lineno, event.colno, event.error]) === true ? false : undefined;
    } else if (typeof callback === "function") result = guarded(callback, target, [event]);
    else result = guarded(handleEventOf, callback, [event]);
    currentEvent = outer;
    state.passive = false;
    if (listener.inline && result === false) event.preventDefault();
    if (state.halted) break;
  }
};

// handleEventOf calls the handleEvent of a listener that is an object,
// asked for each time an event reaches it.
function handleEventOf(event) {
  const handle = this.handleEvent;
  if (typeof handle !== "function") throw new TypeError("The listener's handleEvent is not a function.");
  return handle.call(this, event);
}

// handlerOf is the on… handler of a target for a type: the property a
// script set, else the attribute the page wrote, compiled when first
// needed.
const handlers = bag.handlers;
// The handlers of these events that a body or a frameset is given are
// the window's.
const windowHandled = new Set(["blur", "error", "focus", "load", "resize", "scroll", "afterprint", "beforeprint",
  "beforeunload", "hashchange", "languagechange", "message", "messageerror", "offline", "online", "pagehide",
  "pageshow", "popstate", "rejectionhandled", "storage", "unhandledrejection", "unload"]);
// heedView has light tell the page of its view's moves, and of the
// pointer's, from the first listener that can hear them: a page with none is told nothing.
const viewEvents = new Set(["resize", "scroll", "scrollend"]);
// boxEvents are those of an element that scrolls. One does not bubble:
// a listener on another element hears it only by capturing it.
const boxEvents = new Set(["scroll", "scrollend"]);
// moveEvents are those of the pointer moving over the page.
const moveEvents = new Set(["pointermove", "pointerover", "pointerenter", "pointerout", "pointerleave", "mousemove",
  "mouseover", "mouseenter", "mouseout", "mouseleave"]);
const heedView = (target, type, capture = false) => {
  if (moveEvents.delete(type)) host("heed", type);
  if (type === "change" && target instanceof MediaQueryList) heedMedia(target);
  const ofView = target === window || target === document || target === visualViewport;
  if (ofView && viewEvents.delete(type)) host("heed", type);
  if ((capture || !ofView) && boxEvents.delete(type)) host("heed", type, true);
};
const handsToWindow = (target, type) => windowHandled.has(type) && target instanceof HTMLElement &&
  (target[TAG] === "body" || target[TAG] === "frameset");
const compiledHandler = (code) => {
  try {
    return host("handlerMade", code);
  } catch (error) {
    report(error);
    return null;
  }
};
const handlerOf = (target, type) => {
  if (handsToWindow(target, type)) target = window;
  const set = handlers.get(target);
  if (set && type in set) return set[type];
  const written = writesHandler(target, type);
  if (!written) return null;
  const code = written.getAttribute("on" + type);
  if (code === null) return null;
  // No script of a document a script made runs: it has no window.
  if (strangers && written.ownerDocument !== document) return null;
  const compiled = compiledHandler(code);
  keepHandler(target, type, compiled);
  return compiled;
};
// writesHandler is the element whose attribute is the handler of a target, null for none.
const writesHandler = (target, type) => {
  const written = target === window && windowHandled.has(type) ? document.body : target;
  return written instanceof Element ? written : null;
};

// placesOf is where the handlers of a target stand among its listeners, by type: the count of
// listeners when it was first set, null for one taken away, and nothing for one that came with the
// markup, before all of them.
const placesOf = (target) => {
  let places = bag.handlerPlaces.get(target);
  if (!places) {
    places = {};
    bag.handlerPlaces.set(target, places);
  }
  return places;
};
// placeHandler gives a handler its place unless it has one: written says that it came with the markup.
const placeHandler = (target, type, written) => {
  const places = placesOf(target);
  if (places[type] === null || places[type] === undefined && !written) places[type] = ++bag.listened;
};
// placeBodys puts the handler that the body may still be written with after listener, which the window
// has before it.
const placeBodys = (type, listener) => {
  const places = placesOf(window), set = handlers.get(window);
  if (places[type] === null || set && set[type]) return;

  const body = writesHandler(window, type);
  const written = body !== null && body.getAttribute("on" + type) !== null;
  if (!written || runsBefore(body)) places[type] = listener.place;
};
// runsBefore says whether the script that runs stands before element in the page: a browser has not
// read element yet, where light has the whole page.
const runsBefore = (element) => {
  const script = document.currentScript;
  if (!script || document.readyState !== "loading") return false;

  return Boolean(script.compareDocumentPosition(element) & Node.DOCUMENT_POSITION_FOLLOWING);
};

const setHandler = (target, type, fn) => {
  if (handsToWindow(target, type)) target = window;
  if (typeof fn === "function") {
    const written = writesHandler(target, type);
    placeHandler(target, type, written !== null && written.getAttribute("on" + type) !== null);
  } else {
    placesOf(target)[type] = null;
  }
  keepHandler(target, type, fn);
};
const keepHandler = (target, type, fn) => {
  heedView(target, type);
  let set = handlers.get(target);
  if (!set) {
    set = {};
    handlers.set(target, set);
  }
  set[type] = typeof fn === "function" ? fn : null;
};
// forgetHandler drops what was compiled of an attribute that changed. had says that the attribute was
// there before.
const forgetHandler = (target, type, had) => {
  const code = target.getAttribute("on" + type);
  const heard = handsToWindow(target, type) ? window : target;
  if (code === null) placesOf(heard)[type] = null;
  else placeHandler(heard, type, had);

  if (heard === window && code !== null && !(strangers && target.ownerDocument !== document)) {
    keepHandler(window, type, compiledHandler(code));
    return;
  }
  const set = handlers.get(heard);
  if (set) delete set[type];
};
const handled = ["abort", "blur", "change", "click", "close", "command", "contextmenu", "dblclick", "error", "focus",
  "focusin", "focusout", "formdata", "input", "invalid", "keydown", "keypress", "keyup", "load", "mousedown", "mouseenter",
  "mouseleave", "mousemove", "mouseout", "mouseover", "mouseup", "pointerdown", "pointerup", "pointermove",
  "pointerover", "pointerenter", "pointerout", "pointerleave", "gotpointercapture", "lostpointercapture", "reset", "resize", "scroll", "scrollend", "select", "selectionchange", "submit", "toggle", "touchstart", "touchend", "touchmove", "wheel",
  "transitionend", "animationend", "DOMContentLoaded", "readystatechange", "hashchange", "popstate", "message",
  "beforeunload", "unload", "pageshow", "pagehide", "storage", "online", "offline", "rejectionhandled",
  "unhandledrejection", "visibilitychange", "loadstart", "progress", "loadend", "timeout", "animationstart", "animationiteration",
  "animationcancel", "transitionrun", "transitionstart", "transitioncancel", "webkitAnimationEnd",
  "webkitAnimationIteration", "webkitAnimationStart", "webkitTransitionEnd"];
const withHandlers = (prototype, types = handled) => {
  for (const type of types) {
    Object.defineProperty(prototype, "on" + type.toLowerCase(), {
      get() { return handlerOf(this, type); },
      set(fn) { setHandler(this, type, fn); },
      configurable: true, enumerable: true,
    });
  }
};

// called is the target of a method of EventTarget: the window for one
// called bare, as a page's addEventListener("load", …).
const called = (target) => (target === undefined || target === null ? window : target);

class EventTarget {
  addEventListener(type, callback, options) {
    const target = called(this);
    const capture = capturing(options);
    const given = options !== null && (typeof options === "object" || typeof options === "function") ? options : {};
    const once = Boolean(given.once);
    const said = given.passive;
    const passive = said === undefined ? passiveByDefault(target, String(type)) : Boolean(said);
    const signal = signalIn(given);
    if (callback === null || callback === undefined) return;
    if (typeof callback !== "object" && typeof callback !== "function") {
      throw new TypeError("A listener is a function or an object with a handleEvent.");
    }
    if (signal && signal.aborted) return;
    const lists = listenersOf(target, true);
    type = String(type);
    const list = lists.get(type) || [];
    if (list.some((l) => l.callback === callback && l.capture === capture)) return;
    heedView(target, type, capture);
    const listener = { callback, capture, once, passive, place: ++bag.listened };
    lists.set(type, list.concat(listener));
    if (target === window && windowHandled.has(type)) placeBodys(type, listener);
    if (signal) onAbort(signal, () => target.removeEventListener(type, callback, capture));
  }
  removeEventListener(type, callback, options) {
    const lists = listenersOf(called(this));
    const capture = capturing(options);
    type = String(type);
    if (!lists || !lists.has(type)) return;
    lists.set(type, lists.get(type).filter((l) => {
      const same = l.callback === callback && l.capture === capture;
      if (same) l.removed = true;
      return !same;
    }));
  }
  dispatchEvent(event) {
    const state = event === null || typeof event !== "object" ? undefined : eventStates.get(event);
    if (!state) throw new TypeError("dispatchEvent needs an Event");
    if (state.sent || !state.made) throw new DOMException("The event is being sent, or was not set up.", "InvalidStateError");
    state.trusted = false;
    return dispatch(called(this), event);
  }
}

// shadowsMade says that a script made a shadow root: until then an event
// takes the short way, up its target's ancestors.
let shadowsMade = false;
// clonableShadows says that one of them is copied with its host: until then a copy of a node
// has none to look for.
let clonableShadows = false;

// viewAbove is the window an event goes on to from top, the last node of
// its path, null for none: a load does not reach the window.
const viewAbove = (top, event) => {
  if (event.type === "load") return null;
  if (top === document) return window;
  const keeps = bag.mixed && keptBy(top);
  return (keeps && keeps.viewOf(top)) || null;
};

// pathOf is where an event on target goes: the target, its ancestors,
// the document and the window.
const pathOf = (target, event) => {
  const path = [target];
  if (target instanceof Node) {
    for (let n = target.parentNode; n; n = n.parentNode) path.push(n);
    const view = viewAbove(path[path.length - 1], event);
    if (view) path.push(view);
  }
  return path;
};

// sendUp tells the nodes of path of event: down to its target, at it, then
// back up when it bubbles.
const sendUp = (path, event) => {
  const state = eventStates.get(event);
  for (let i = path.length - 1; i > 0 && !state.stopped; i--) invoke(path[i], event, CAPTURING);
  if (!state.stopped) invoke(path[0], event, AT_TARGET, true);
  if (!state.stopped) invoke(path[0], event, AT_TARGET, false);
  if (!state.bubbles) return;
  for (let i = 1; i < path.length && !state.stopped; i++) invoke(path[i], event, BUBBLING);
};

// dispatch sends event to target as a browser does: down to it, at it,
// then back up when it bubbles. It reports whether its default stands.
const dispatch = (target, event) => {
  const state = eventStates.get(event);
  state.sent = state.went = true;
  if (event instanceof MouseEvent) state.scrolled = host("viewKept");
  const steps = state.steps = shadowsMade && target instanceof Node ? shadowPath(target, event) : null;
  state.target = steps && steps.length === 0 ? null : target;
  const path = state.path = steps ? steps.map((step) => step.at) : pathOf(target, event);
  const acts = path.length > 0 ? activation(event, path) : null;
  if (steps && steps.length > 0) sendThrough(steps, event);
  if (!steps) sendUp(path, event);
  Object.assign(state, {
    currentTarget: null, phase: NONE, sent: false, stopped: false, halted: false, path: [], steps: null,
  });
  if (acts) acts(!state.prevented);
  return !state.prevented;
};

