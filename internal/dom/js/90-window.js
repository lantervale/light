// ---- the window: what scripts find as globals

// A document names its forms, pictures and frames by their name, and an
// object, or a picture that has a name, by its id as well.
byName(Document.prototype, (page, name) => {
  if (page[PAGE]) return wrap(host("byName", name));
  if (name === "") return null;
  const value = `="${CSS.escape(name)}"]`;
  const named = ["form", "img", "embed", "object", "iframe"].map((tag) => `${tag}[name${value}`);
  const identified = [`object[id${value}`, `img[name]:not([name=""])[id${value}`];
  return page.querySelector([...named, ...identified].join());
});
// A page of XML that is no page of XHTML is an XMLDocument, as the
// one createDocument makes.
const document = pageInfo[1] && pageInfo[0] !== "application/xhtml+xml" ? new XMLDocument(token) : new Document(token);

// framed is the window of the frame of the page at that index, or of
// that name, undefined for none.
const framed = (name) => {
  const index = indexOf(name);
  const child = index >= 0 ? host("window", "child", 0, index) : host("window", "named", 0, name);
  return child < 0 ? undefined : windowOf(child);
};
const [opaque, noModals] = host("sandbox");
// asks is a function that asks the user something and waits for the
// answer: answered is what it gives of one, and unasked what it gives
// when light shows nothing, which a sandboxed frame without
// allow-modals is refused.
const asks = (name, answered, unasked) => function (message, value) {
  if (noModals) {
    host("log", "error", `Ignored call to '${name}()'. The document is sandboxed, and the 'allow-modals' keyword is not set.`);
    return unasked;
  }
  const answer = host("ask", name, message === undefined ? "" : String(message), value === undefined ? "" : String(value));
  return answer ? answered(answer[0], answer[1]) : unasked;
};
const stored = (area) => {
  const kept = storage(area);
  return {
    get() {
      if (opaque) throw new DOMException(`Failed to read the '${area}Storage' property from 'Window': The document is sandboxed and lacks the 'allow-same-origin' flag.`, "SecurityError");
      return kept;
    },
  };
};

// A window names the frames of its page by their index and their name,
// then its elements by their id, where nothing else has the name.
class Window extends EventTarget {}
// globalNamed is the frame of that name, else the element of that id,
// undefined for none.
const globalNamed = (name) => {
  if (indexOf(name) < 0) {
    // light answers a frame's window w as -1 - w, an element by its number.
    const found = host("global", name);
    return found < 0 ? windowOf(-1 - found) : wrap(found) || undefined;
  }
  const frame = framed(name);
  if (frame !== undefined) return frame;
  return wrap(host("byId", name)) || undefined;
};
// lookedUp is what has last found of a name, and the tree's version
// then: a script's bare name asks has, then get, of the same name with
// nothing run between, and get takes it in place of asking light again.
let lookedUp = null;
Object.setPrototypeOf(Window.prototype, new Proxy(Object.create(EventTarget.prototype), {
  has(target, name) {
    if (name in target || typeof name !== "string") return name in target;
    const found = globalNamed(name);
    lookedUp = { name, found, version: bag.version };
    return found !== undefined;
  },
  get(target, name, receiver) {
    if (name in target || typeof name !== "string") return Reflect.get(target, name, receiver);
    const kept = lookedUp;
    lookedUp = null;
    if (kept !== null && kept.name === name && kept.version === bag.version) return kept.found;
    return globalNamed(name);
  },
}));
Object.setPrototypeOf(window, Window.prototype);
withHandlers(window);

class Image extends HTMLImageElement {
  constructor(width, height) {
    const made = host("create", "img");
    super(token, made, "img");
    wrappers.set(made, this);
    if (width !== undefined) this.width = width;
    if (height !== undefined) this.height = height;
  }
}
// Audio makes an audio element, whose own class it shares its prototype with.
const Audio = function Audio() {
  if (!new.target) throw new TypeError("Please use the 'new' operator, this DOM object constructor cannot be called as a function.");
  const [src] = arguments;
  const audio = document.createElement("audio");
  audio.preload = "auto";
  if (src !== undefined) audio.src = src;
  return audio;
};
Object.defineProperty(Audio, "prototype", { value: HTMLAudioElement.prototype, writable: false });
class Option extends HTMLOptionElement {
  constructor(text = "", value, marked, selected) {
    const made = host("create", "option");
    super(token, made, "option");
    wrappers.set(made, this);
    this.textContent = text;
    if (value !== undefined) this.value = value;
    if (marked) this.setAttribute("selected", "");
    if (Boolean(selected) !== this.hasAttribute("selected")) choosesLater(this, Boolean(selected));
  }
}

define(window, {
  window, self: window, globalThis: window, frames: window, document, console,
  setTimeout, clearTimeout, setInterval, clearInterval: clearTimeout, requestAnimationFrame, cancelAnimationFrame,
  queueMicrotask, requestIdleCallback, cancelIdleCallback: clearTimeout, setImmediate: undefined,
  history, navigator, performance, crypto, customElements, CSS, structuredClone,
  // The screen is the one light's window is on, as device-width has it in
  // a page's styles. What the system keeps of it is not known.
  screen: {
    get width() { return host("around")[4]; }, get height() { return host("around")[5]; },
    get availWidth() { return host("around")[4]; }, get availHeight() { return host("around")[5]; },
    colorDepth: 24, pixelDepth: 24,
    orientation: {
      get type() { const [, , , , width, height] = host("around"); return width >= height ? "landscape-primary" : "portrait-primary"; },
      angle: 0, addEventListener() {}, removeEventListener() {},
    },
  },
  name: "", closed: false, opener: null,
  isSecureContext: secureContext, origin: host("origin"), crossOriginIsolated: false, event: undefined, status: "",
  alert: asks("alert", () => undefined, undefined),
  confirm: asks("confirm", (ok) => ok, false),
  prompt: asks("prompt", (ok, text) => (ok ? text : null), null),
  print() {}, focus() {}, blur() {}, stop() {}, close() {},
  open() { host("log", "warn", "light opens no window for a script"); return null; },
  postMessage,
  matchMedia: (query) => new MediaQueryList(token, query),
  getComputedStyle: (element, pseudo) => computedStyle(element, pseudo),
  getSelection: () => selection,
  scrollTo(...args) { host("viewTo", ...scrollOffset(args, window.scrollX, window.scrollY)); },
  scroll(...args) { window.scrollTo(...args); },
  scrollBy(...args) { host("viewBy", ...scrollOffset(args, 0, 0)); },
  atob(text) {
    const decoded = host("atob", String(text));
    if (decoded === null) throw new DOMException("The string to be decoded is not correctly encoded.", "InvalidCharacterError");
    return decoded;
  },
  btoa(text) {
    text = String(text);
    if (/[^\0-\xff]/.test(text)) throw new DOMException("The string to be encoded contains characters outside of the Latin1 range.", "InvalidCharacterError");
    return host("btoa", text);
  },
  reportError: (error) => report(error),
  fetch, Headers, Request, Response, XMLHttpRequest, XMLHttpRequestUpload, XMLHttpRequestEventTarget, FormData, Blob, FileReader,
  File, URL, URLSearchParams, TextEncoder, TextDecoder, AbortController, AbortSignal, DOMException, DOMParser,
  XMLSerializer, ShadowRoot, CustomElementRegistry, XPathEvaluator, MutationObserver, IntersectionObserver,
  IntersectionObserverEntry, ResizeObserver, ResizeObserverEntry, ResizeObserverSize, PerformanceObserver, MediaQueryList, MediaQueryListEvent,
  VisualViewport,
  Window, EventTarget, Event, CustomEvent, UIEvent, MouseEvent, PointerEvent, KeyboardEvent, InputEvent, FocusEvent,
  SubmitEvent, FormDataEvent, FileList, DataTransfer, DataTransferItem, DataTransferItemList, PopStateEvent, HashChangeEvent, ErrorEvent, PromiseRejectionEvent, ProgressEvent, StorageEvent,
  MessageEvent, ToggleEvent, CommandEvent, MessageChannel, MessagePort, BroadcastChannel, TransitionEvent, AnimationEvent, WheelEvent, TouchEvent, DragEvent, ClipboardEvent,
  CompositionEvent, BeforeUnloadEvent, PageTransitionEvent, AnimationPlaybackEvent,
  Animation, CSSTransition, AnimationEffect, KeyframeEffect, AnimationTimeline, DocumentTimeline,
  ...svgFilterInterfaces,
  Node, Element, HTMLElement, HTMLUnknownElement, SVGElement, SVGStyleElement, Text, Comment, CharacterData, DocumentType, DocumentFragment, Document,
  HTMLDocument: Document, NodeList, HTMLCollection, HTMLAllCollection, HTMLFormControlsCollection, HTMLOptionsCollection, RadioNodeList, DOMTokenList, NamedNodeMap, Attr, DOMRect, DOMRectReadOnly,
  DOMRectList, DOMPoint, DOMPointReadOnly, DOMQuad, DOMMatrix, DOMMatrixReadOnly, WebKitCSSMatrix: DOMMatrix,
  CSSStyleValue, CSSKeywordValue, CSSNumericValue, CSSUnitValue, CSSMathValue, CSSMathSum, CSSMathProduct,
  CSSMathMin, CSSMathMax, CSSMathClamp, CSSMathNegate, CSSMathInvert, CSSNumericArray, CSSUnparsedValue,
  CSSVariableReferenceValue, CSSTransformValue, CSSTransformComponent, CSSTranslate, CSSRotate, CSSScale, CSSSkew,
  CSSSkewX, CSSSkewY, CSSPerspective, CSSMatrixComponent, CSSImageValue, StylePropertyMapReadOnly, StylePropertyMap,
  Range, AbstractRange, NodeRange, StaticRange, Selection, MutationRecord, NodeFilter, TreeWalker, NodeIterator, Image, Option, Audio,
  MediaError, TimeRanges,
  HTMLAnchorElement, HTMLImageElement, HTMLInputElement, HTMLTextAreaElement, HTMLButtonElement, HTMLSelectElement,
  HTMLOptionElement, HTMLFormElement, HTMLLabelElement, HTMLTemplateElement, HTMLScriptElement, HTMLStyleElement,
  HTMLLinkElement, HTMLMetaElement, HTMLTitleElement, HTMLBaseElement, HTMLDetailsElement, HTMLDialogElement,
  HTMLCanvasElement, HTMLIFrameElement, HTMLMediaElement, HTMLVideoElement, HTMLAudioElement, HTMLTableElement,
  HTMLTableRowElement, HTMLTableCellElement, HTMLProgressElement, HTMLDivElement, HTMLSpanElement,
  HTMLParagraphElement, HTMLHeadingElement, HTMLUListElement, HTMLOListElement, HTMLLIElement, HTMLBodyElement,
  HTMLHtmlElement, HTMLHeadElement, HTMLPreElement, HTMLBRElement, HTMLHRElement, HTMLFieldSetElement,
  HTMLLegendElement, HTMLQuoteElement, HTMLTableSectionElement, HTMLMeterElement, HTMLDListElement, HTMLTimeElement,
  HTMLDataElement, HTMLPictureElement, HTMLSourceElement, HTMLObjectElement, HTMLEmbedElement, HTMLSlotElement,
  HTMLOptGroupElement, HTMLOutputElement, HTMLMenuElement, HTMLFontElement,
});
if (secureContext) define(window, { Translator, LanguageDetector, CreateMonitor });
for (const name of ["setImmediate", "event"]) delete window[name];
Object.defineProperty(window, "event", {
  get() { return currentEvent; },
  set(value) { Object.defineProperty(window, "event", { value, writable: true, enumerable: true, configurable: true }); },
  enumerable: true, configurable: true,
});
delete window.SharedArrayBuffer;
accessors(window, {
  location: { get() { return location; }, set(address) { go(address, false); } },
  parent: { get() { return windowOf(host("window", "parent", 0)); }, set(value) { define(window, { parent: value }); } },
  top: { get() { return windowOf(host("window", "top", 0)); } },
  frameElement: { get() { return kinFrame(); } },
  visualViewport: { get() { return visualViewport; }, set(value) { define(window, { visualViewport: value }); } },
  length: { get() { return host("window", "length", 0); }, set(value) { define(window, { length: value }); } },
  localStorage: stored("local"), sessionStorage: stored("session"),
  innerWidth: { get() { return host("viewport")[0]; } },
  innerHeight: { get() { return host("viewport")[1]; } },
  outerWidth: { get() { return host("around")[0]; } },
  outerHeight: { get() { return host("around")[1]; } },
  devicePixelRatio: { get() { return host("pixelRatio"); } },
  scrollX: { get() { return host("viewAt")[0]; } },
  scrollY: { get() { return host("viewAt")[1]; } },
  pageXOffset: { get() { return host("viewAt")[0]; } },
  pageYOffset: { get() { return host("viewAt")[1]; } },
  screenX: { get() { return host("around")[2]; } }, screenY: { get() { return host("around")[3]; } },
  screenLeft: { get() { return host("around")[2]; } }, screenTop: { get() { return host("around")[3]; } },
});

// ---- what light calls

// eventOf is the event of a type light fires, of the class a browser
// gives it.
const eventOf = (type, init) => {
  const full = { bubbles: true, cancelable: true, composed: true, ...init };
  if (full.relatedTarget) full.relatedTarget = wrap(full.relatedTarget);
  let event;
  if (/^(dblclick|mousedown|mouseup|mousemove|mouseover|mouseout|contextmenu)$/.test(type)) event = new MouseEvent(type, full);
  else if (/^(mouse|pointer)(enter|leave)$/.test(type)) {
    const made = type.startsWith("mouse") ? MouseEvent : PointerEvent;
    event = new made(type, { ...full, bubbles: false, cancelable: false, composed: false });
  }
  else if (type.endsWith("pointercapture")) event = new PointerEvent(type, { ...full, cancelable: false });
  else if (type === "click" || type.startsWith("pointer")) event = new PointerEvent(type, full);
  else if (type.startsWith("key")) event = new KeyboardEvent(type, full);
  else if (type === "input" && full.plain) event = new Event(type, { ...full, cancelable: false });
  else if (type === "input") event = new InputEvent(type, { ...full, cancelable: false });
  else if (type === "beforeinput") event = new InputEvent(type, full);
  else if (type === "change" || type === "select") event = new Event(type, { ...full, cancelable: false, composed: false });
  else if (type === "focus" || type === "blur") event = new FocusEvent(type, { ...full, bubbles: false, cancelable: false });
  else if (type === "focusin" || type === "focusout") event = new FocusEvent(type, { ...full, cancelable: false });
  else if (type === "submit") event = new SubmitEvent(type, { ...full, submitter: wrap(full.submitter || 0) });
  else if (/^(scroll|resize|load|error)$/.test(type)) event = new Event(type, { ...full, bubbles: false, cancelable: false });
  else if (type.startsWith("animation")) event = new AnimationEvent(type, { ...full, cancelable: false, composed: false });
  else if (type.startsWith("transition")) event = new TransitionEvent(type, { ...full, cancelable: false, composed: false });
  else event = new Event(type, full);
  return trusted(event);
};
// readerSends tells of a form its reader sends, once its controls are
// satisfied, and reports whether it goes.
const readerSends = (form, init) => {
  if (asking.has(form)) return false;
  asking.add(form);
  try {
    return sendable(form, wrap(init.submitter || 0)) && dispatch(form, eventOf("submit", init));
  } finally {
    asking.delete(form);
  }
};
const targetOf = (ref) => (ref === "window" ? window : ref === "document" ? document : wrap(ref));

// mate has the objects of the nodes of a tree out of the page, by their
// numbers, hold each other (matesOf), and lets go of them. moved is whether a
// node may have moved since the last sweep, at the state of the trees matedAsOf.
let matedAsOf = -1;
const mate = (refs, moved) => {
  const mates = [];
  let fresh = false;
  for (const ref of refs) {
    const kept = wrappers.get(ref);
    const weak = kept instanceof WeakRef;
    const node = weak ? kept.deref() : kept;
    if (!node) continue;
    mates.push(node);
    if (weak) continue;
    wrappers.set(ref, new WeakRef(node));
    fresh = true;
  }
  if (fresh || moved && !matedAlready(mates)) for (const node of mates) tie(node, mates);
};
// matedAlready reports whether mates, in the order of their numbers, are those of a
// tree as the last sweep left it: most are, whatever else of the page moves.
const matedAlready = (mates) => {
  const known = mates.length > 0 ? matesOf(mates[0]) : undefined;
  if (known === undefined || known.length !== mates.length) return false;
  return mates.every((node, at) => known[at] === node && matesOf(node) === known);
};

// sweep lets go of the objects of nodes that left the page: those of a tree
// that no script holds a node of any more are light's to forget.
const sweep = () => {
  const [detached, attached] = host("handles");
  const moved = matedAsOf !== bag.places;
  for (const refs of detached) mate(refs, moved);
  for (const ref of attached) {
    const kept = wrappers.get(ref);
    const node = kept instanceof WeakRef ? kept.deref() : kept;
    if (!node) continue;
    if (node !== kept) wrappers.set(ref, node);
    if (matesOf(node) !== undefined) tie(node, undefined);
  }
  movedAgain.length = 0;
  const dead = [];
  for (const [ref, node] of wrappers) {
    if (node instanceof WeakRef && node.deref() === undefined) dead.push(ref);
  }
  // Light's first: a sweep stopped between the two leaves them to the next one.
  if (dead.length) host("release", dead);
  for (const ref of dead) wrappers.delete(ref);
  matedAsOf = bag.places;
  return wrappers.size;
};

// unheeded are the promises whose rejection the page is still to hear
// of, and heardRejected the reasons of those it heard of.
const unheeded = new Set(), heardRejected = new WeakMap();
const calls = {
  ...kinCalls,
  tick,
  nextDue,
  sweep,
  mediaChanged,
  sighted,
  resized,
  resizedAgain,
  watchersGone,
  fonts: fontsMoved,
  faceCame,
  faceWanted,
  answered,
  sending: (id, sent) => movesOf(id, "sentUp", sent),
  reading: (id, status, statusText, url, headers, size) => movesOf(id, "came", { status, statusText, url, headers }, landed(size)),
  arrived,
  assisted,
  permission: permissionAnswered,
  noteClicked,
  // mediaMet has a media that came with the page's markup choose its source.
  mediaMet(ref) { mediaMet(wrap(ref)); },
  // event fires an event at a node, the window or the document, and
  // says whether ember must leave its default: it was prevented, or
  // acted on here (carries).
  event(ref, type, init) {
    const target = targetOf(ref);
    if (!target) return false;
    if (type === "submit" && target instanceof HTMLFormElement) return !readerSends(target, init || {});
    const event = eventOf(type, init || {});
    const outer = carrying;
    carrying = Boolean(init && init.carries);
    const settles = type === "transitionend" || type === "transitioncancel" ? transitionOver(target, init, type) : null;
    try {
      return !dispatch(target, event) || Boolean(eventStates.get(event).carried);
    } finally {
      carrying = outer;
      if (settles) settles();
    }
  },
  // sendForm sends a form as its reader asked.
  sendForm(form, submitter) { sendForm(wrap(form), submitter ? wrap(submitter) : null, true); },
  // selectionMoved says the reader may have selected something else.
  selectionMoved() { selectedNow(); },
  // viewResized tells the page that its view was.
  viewResized() {
    dispatch(window, trusted(new Event("resize")));
    dispatch(visualViewport, trusted(new Event("resize")));
  },
  // scrolled tells what scrolled of it, or of its end, each as the event
  // and the element, null for the page: its document hears it, then the
  // window, where an element's goes no further.
  scrolled(...told) {
    for (let i = 0; i < told.length; i += 2) {
      const [type, ref] = [told[i], told[i + 1]];
      const target = ref === null ? document : wrap(ref);
      if (target) dispatch(target, trusted(new Event(type, { bubbles: target === document })));
    }
  },
  // message tells the window of what another posted it: what it wrote
  // down, read here, with the origin and the window light knows it by.
  message(origin, source, text, ends, size) {
    const sent = incoming(text, ends, size);
    if (sent) dispatch(window, messageOf({ ...sent, origin, source: windowOf(source) }));
    else dispatch(window, messageOf({ origin, source: windowOf(source) }, "messageerror"));
  },
  // port tells a port of what came through its end from another
  // document, and portClosed that the other end was closed.
  port(end, text, ends, size) {
    const port = remotes.get(end), sent = incoming(text, ends, size);
    if (!port) {
      if (sent) for (const lost of sent.ports) lost.close();
    } else if (!sent) dispatch(port, messageOf({}, "messageerror"));
    else {
      portOf(port).queue.push(sent);
      arrive(port);
    }
  },
  portClosed(end) {
    const port = remotes.get(end);
    if (!port) return;
    remotes.delete(end);
    portOf(port).remote = 0;
    soon(dispatch, 0, port, trusted(new Event("close")));
  },
  // broadcast tells the channels of that name of what one of another
  // document of the page's origin posted.
  broadcast(name, origin, text, ends, size) {
    const bytes = taken(size);
    for (const channel of Array.from(broadcasts.get(name) || [])) {
      let data;
      try {
        ({ data } = read(text, bytes, []));
      } catch (_) {
        continue;
      }
      if (!broadcastOf(channel).closed) dispatch(channel, messageOf({ data, origin }));
    }
  },
  // script names the script element that runs, null between two.
  script(ref) { document.currentScript = wrap(ref); },
  // declareShadows gives the page the shadow roots its markup declares.
  declareShadows() { declareShadows(document); },
  // cameOpen tells of the details the page's markup has open, and uiWrote of an attribute ember
  // wrote.
  cameOpen() { cameOpen([document]); },
  uiWrote,
  // ready moves the document on in its load.
  // parsed says the page was read: what is left of its scripts are those that wait for it.
  parsed() {
    document.readyState = "interactive";
    dispatch(document, trusted(new Event("readystatechange")));
  },
  ready(state) {
    if (state !== "interactive") {
      document.readyState = state;
      dispatch(document, trusted(new Event("readystatechange")));
    }
    if (state === "interactive") dispatch(document, trusted(new Event("DOMContentLoaded", { bubbles: true })));
    if (state === "complete") {
      dispatch(window, trusted(new Event("load")));
      host("refill");
      dispatch(window, trusted(new PageTransitionEvent("pageshow")));
    }
  },
  // failed tells the window of an exception light caught for a script.
  failed(message, filename, lineno, colno) {
    reporting = true;
    try {
      const event = new ErrorEvent("error", { cancelable: true, message, filename, lineno, colno, error: new Error(message) });
      return !dispatch(window, trusted(event));
    } finally {
      reporting = false;
    }
  },
  // stopped is told by the engine of a run that it stopped, which left out
  // every finally: what they would have put back is put back here.
  stopped() {
    bag.acting = 0;
    bag.turning = false;
    carrying = false;
    for (const putBack of stoppers) putBack();
  },
  // rejected is told by the engine of a promise rejected with nobody to
  // handle it, and handled of one that is after all. The page hears of
  // the first in a task to come, unless it is handled by then, and light
  // in its place where no listener took it.
  rejected(promise, reason, message, stack) {
    unheeded.add(promise);
    soon(() => {
      if (!unheeded.delete(promise)) return;
      const event = new PromiseRejectionEvent("unhandledrejection", { promise, reason, cancelable: true });
      if (dispatch(window, trusted(event))) host("unhandled", message, stack);
      heardRejected.set(promise, reason);
    }, 0);
  },
  handled(promise) {
    if (unheeded.delete(promise) || !heardRejected.has(promise)) return;
    const reason = heardRejected.get(promise);
    heardRejected.delete(promise);
    soon(() => dispatch(window, trusted(new PromiseRejectionEvent("rejectionhandled", { promise, reason }))), 0);
  },
  // typed is what the console's line gives: its value as the console prints
  // it, kept as $_.
  typed(value) {
    define(window, { $_: value });
    return quoted(value);
  },
  // inspect names the node the developer tools have selected, for the
  // console: $0, null for none.
  inspect(ref) { define(window, { $0: wrap(ref) }); },
};
finishInterfaces();
// turns are the calls by which light tells the page something, or has it go
// on: each is a turn of its own.
const turns = new Set([
  "tick", "event", "answered", "arrived", "assisted", "broadcast", "failed", "fonts", "idb", "mediaChanged", "message",
  "noteClicked", "permission", "port", "portClosed", "reading", "ready", "resized", "resizedAgain", "scrolled",
  "selectionMoved", "sendForm", "sending", "sighted", "viewResized",
]);
return entered(function light(call, ...args) {
  return turns.has(call) ? turn(() => calls[call](...args)) : calls[call](...args);
});
