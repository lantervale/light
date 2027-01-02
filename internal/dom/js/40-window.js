// ---- the console

// own is a stack without the calls of light's own script.
const own = (stack) => String(stack).split("\n")
  .filter((line) => !/^\s+at .*(light:dom|<anonymous>)/.test(line)).join("\n");
// shown is a value as the console prints it.
const shown = (value, depth = 0, seen = new Set()) => {
  if (typeof value === "string") return depth ? JSON.stringify(value) : value;
  if (Object.is(value, -0)) return "-0";
  if (value === null || value === undefined || typeof value === "number" || typeof value === "boolean") return String(value);
  if (typeof value === "bigint") return `${value}n`;
  if (typeof value === "symbol") return value.toString();
  if (typeof value === "function") {
    if (/^class\b/.test(Function.prototype.toString.call(value))) return `class ${value.name || "anonymous"}`;
    return `ƒ ${value.name || "anonymous"}()`;
  }
  if (value instanceof Error) return value.stack ? own(value.stack) : `${value.name}: ${value.message}`;
  if (value instanceof Element) {
    const classes = [...value.classList].map((name) => "." + name).join("");
    return `<${value.localName}${value.id ? "#" + value.id : ""}${classes}>`;
  }
  if (value instanceof Text) return JSON.stringify(value.data);
  if (value === document) return "#document";
  if (value === window) return "Window";
  if (seen.has(value) || depth > 3) return Array.isArray(value) ? "[…]" : "{…}";
  seen.add(value);
  try {
    if (Array.isArray(value)) {
      const items = value.slice(0, 100).map((item) => shown(item, depth + 1, seen));
      if (value.length > 100) items.push(`… ${value.length - 100} more`);
      return `[${items.join(", ")}]`;
    }
    if (ArrayBuffer.isView(value) && !(value instanceof DataView)) {
      return `${value.constructor.name}(${value.length}) ${shown(Array.from(value), depth, seen)}`;
    }
    if (value instanceof Date) return value.toISOString();
    if (value instanceof RegExp) return String(value);
    if (value instanceof Map) return `Map(${value.size}) ${shown(Object.fromEntries(Array.from(value).slice(0, 50)), depth, seen)}`;
    if (value instanceof Set) return `Set(${value.size}) ${shown(Array.from(value), depth, seen)}`;
    const keys = Object.keys(value);
    const pairs = keys.slice(0, 50).map((key) => `${key}: ${shown(value[key], depth + 1, seen)}`);
    if (keys.length > 50) pairs.push("…");
    const name = value.constructor && value.constructor.name && value.constructor.name !== "Object" ? value.constructor.name + " " : "";
    return `${name}{${pairs.join(", ")}}`;
  } catch (_) {
    return Object.prototype.toString.call(value);
  } finally {
    seen.delete(value);
  }
};
// said is the arguments of a console call as one line, its first
// string's %s, %d, %i, %f, %o, %O and %c filled in.
const said = (args) => {
  args = Array.from(args);
  let text = "";
  if (typeof args[0] === "string" && /%[sdifoOc%]/.test(args[0])) {
    text = args.shift().replace(/%([sdifoOc%])/g, (whole, kind) => {
      if (kind === "%") return "%";
      if (!args.length) return whole;
      const value = args.shift();
      if (kind === "c") return "";
      if (kind === "d" || kind === "i") return String(parseInt(value, 10));
      if (kind === "f") return String(parseFloat(value));
      return shown(value);
    });
    if (args.length) text += " ";
  }
  return text + args.map((value) => shown(value)).join(" ");
};
// quoted is a value as the console's line gives it: a string in its
// quotes.
const quoted = (value) => typeof value === "string" ? JSON.stringify(value) : shown(value);
// tabled is data as console.table lists it, in plain text: a line for
// each of its entries, a column for each of their keys.
const tabled = (data, only) => {
  const entries = Object.entries(data);
  const whole = (value) => value === null || typeof value !== "object";
  const columns = [];
  for (const [, entry] of entries) {
    for (const key of whole(entry) ? ["Value"] : Object.keys(entry)) {
      if (!columns.includes(key) && (!only || key === "Value" || only.includes(key))) columns.push(key);
    }
  }
  const cell = (entry, key) => {
    if (whole(entry)) return key === "Value" ? shown(entry) : "";
    return key in entry ? shown(entry[key]) : "";
  };
  const rows = [["(index)", ...columns], ...entries.map(([index, entry]) => [index, ...columns.map((key) => cell(entry, key))])];
  const widths = rows[0].map((_, at) => Math.max(...rows.map((row) => row[at].length)));
  return rows.map((row) => row.map((text, at) => text.padEnd(widths[at])).join("  ").trimEnd()).join("\n");
};
const counts = new Map(), started = new Map();
// groups is how many groups of the console are open.
let groups = 0;
// tell says one line of the console, from where the page called it,
// with the calls that led there when traced.
const tell = (level, text, traced = false) => { host("log", level, text, new Error().stack || "", groups, traced); };
const print = (level) => function log() { tell(level, said(arguments)); };
const group = function group() {
  tell("log", said(arguments) || "console.group");
  groups++;
};
const console = {
  log: print("log"), info: print("info"), warn: print("warn"), error: print("error"), debug: print("debug"),
  dir(value) { tell("log", shown(value)); }, dirxml: print("log"),
  trace() { tell("log", said(arguments) || "console.trace", true); },
  table(data, columns) { tell("log", data !== null && typeof data === "object" ? tabled(data, columns) : said([data])); },
  group, groupCollapsed: group, groupEnd() { groups = Math.max(0, groups - 1); },
  clear() { groups = 0; host("clear"); },
  assert(ok, ...args) { if (!ok) tell("error", "Assertion failed" + (args.length ? ": " + said(args) : "")); },
  count(label = "default") {
    counts.set(label, (counts.get(label) || 0) + 1);
    tell("log", `${label}: ${counts.get(label)}`);
  },
  countReset(label = "default") { counts.delete(label); },
  time(label = "default") { started.set(label, now()); },
  timeLog(label = "default", ...args) {
    if (!started.has(label)) return tell("warn", `Timer '${label}' does not exist`);
    tell("log", [`${label}: ${(now() - started.get(label)).toFixed(2)} ms`, ...args.map((value) => shown(value))].join(" "));
  },
  timeEnd(label = "default") { console.timeLog(label); started.delete(label); },
  profile() {}, profileEnd() {}, timeStamp() {},
};

// ---- timers and frames

let lastTimer = 0;
const timers = new Map();
let frames = new Map();
// running is the timer whose callback is running, still set at the next
// tick where it was stopped.
let running = 0;
const schedule = (repeat, call = guarded) => (callback, delay, ...args) => {
  if (typeof callback !== "function") {
    const code = String(callback);
    if (!host("timerRuns")) return 0;
    callback = () => ownEval(code);
  }
  // A whole number of 32 bits, as in a browser: Infinity is 0.
  delay = Math.max(Number(delay) | 0, repeat ? 4 : 0);
  timers.set(++lastTimer, { callback, args, at: now() + delay, every: repeat ? delay : -1, order: lastTimer, stopped: 0, call });
  return lastTimer;
};
const setTimeout = schedule(false), setInterval = schedule(true);
// soon has light do something of its own in a task to come.
const soon = schedule(false, kept);
const clearTimeout = (id) => { timers.delete(Number(id)); };
const requestAnimationFrame = (callback) => {
  frames.set(++lastTimer, callback);
  return lastTimer;
};
const cancelAnimationFrame = (id) => { frames.delete(Number(id)); };
const queueMicrotask = (callback) => {
  if (typeof callback !== "function") throw new TypeError("queueMicrotask needs a function");
  Promise.resolve().then(() => guarded(callback, undefined, []));
};
const requestIdleCallback = (callback) => setTimeout(() => callback({ didTimeout: false, timeRemaining: () => 10 }), 1);

// tick runs what is due at time: the timers, oldest first, then the
// frame callbacks asked for before it. It stops once it ran for budget
// milliseconds, the rest left for the next.
const tick = (time, budget) => {
  if (running) {
    const timer = timers.get(running);
    if (timer && host("timerStopped", ++timer.stopped, timer.every)) timers.delete(running);
    running = 0;
  }
  const until = Date.now() + budget;
  stepAnimations(time);
  const due = Array.from(timers).filter(([, t]) => t.at <= time).sort((a, b) => a[1].at - b[1].at || a[1].order - b[1].order);
  for (const [id, timer] of due) {
    if (!timers.has(id)) continue;
    if (timer.every < 0) timers.delete(id);
    else timer.at = time + timer.every;
    running = id;
    timer.call(timer.callback, window, timer.args);
    running = 0;
    timer.stopped = 0;
    if (Date.now() > until) break;
  }
  if (Date.now() <= until) {
    const callbacks = frames;
    frames = new Map();
    for (const callback of callbacks.values()) guarded(callback, window, [time]);
  }
};
// nextDue says when the next of what waits is due: 0 for a frame callback, which is due by now, the
// earliest timer's time otherwise, -1 for nothing. It is asked once a turn is over, promises and
// observers included, as they set timers too.
const nextDue = () => {
  if (frames.size) return 0;

  let next = -1;
  for (const timer of timers.values()) {
    if (next < 0 || timer.at < next) next = timer.at;
  }
  return next;
};

// ---- addresses

const parseURL = (reference, base) => {
  const parsed = host("url", String(reference), base === undefined ? "" : String(base));
  if (!parsed) throw new TypeError(`Failed to construct 'URL': Invalid URL '${reference}'`);
  return parsed;
};
const PARTS = Symbol("parts");
class URLSearchParams {
  constructor(init = "", owner = null) {
    this._list = [];
    this._owner = owner;
    if (typeof init === "string") {
      for (const pair of init.replace(/^\?/, "").split("&")) {
        if (!pair) continue;
        const cut = pair.indexOf("=");
        const decode = (text) => {
          try { return decodeURIComponent(text.replace(/\+/g, " ")); } catch (_) { return text; }
        };
        this._list.push([decode(cut < 0 ? pair : pair.slice(0, cut)), decode(cut < 0 ? "" : pair.slice(cut + 1))]);
      }
    } else if (init && typeof init[Symbol.iterator] === "function") {
      for (const [name, value] of init) this._list.push([String(name), String(value)]);
    } else if (init && typeof init === "object") {
      for (const name of Object.keys(init)) this._list.push([name, String(init[name])]);
    }
  }
  _changed() { if (this._owner) this._owner._set("search", this.toString()); }
  get size() { return this._list.length; }
  append(name, value) { this._list.push([String(name), String(value)]); this._changed(); }
  delete(name) { this._list = this._list.filter(([n]) => n !== String(name)); this._changed(); }
  get(name) { const found = this._list.find(([n]) => n === String(name)); return found ? found[1] : null; }
  getAll(name) { return this._list.filter(([n]) => n === String(name)).map(([, v]) => v); }
  has(name) { return this._list.some(([n]) => n === String(name)); }
  set(name, value) {
    const at = this._list.findIndex(([n]) => n === String(name));
    if (at < 0) this._list.push([String(name), String(value)]);
    else {
      this._list[at][1] = String(value);
      this._list = this._list.filter(([n], i) => i <= at || n !== String(name));
    }
    this._changed();
  }
  sort() { this._list.sort((a, b) => (a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0)); this._changed(); }
  forEach(fn, self) { for (const [name, value] of this._list) fn.call(self, value, name, this); }
  keys() { return this._list.map(([n]) => n)[Symbol.iterator](); }
  values() { return this._list.map(([, v]) => v)[Symbol.iterator](); }
  entries() { return this._list.map((pair) => pair.slice())[Symbol.iterator](); }
  [Symbol.iterator]() { return this.entries(); }
  toString() {
    const encode = (text) => encodeURIComponent(text).replace(/%20/g, "+").replace(/[!'()~]/g, (c) => "%" + c.charCodeAt(0).toString(16).toUpperCase());
    return this._list.map(([name, value]) => `${encode(name)}=${encode(value)}`).join("&");
  }
}
class URL {
  constructor(reference, base) {
    this[PARTS] = parseURL(reference, base);
  }
  static canParse(reference, base) { return host("url", String(reference), base === undefined ? "" : String(base)) !== null; }
  static parse(reference, base) { return URL.canParse(reference, base) ? new URL(reference, base) : null; }
  static createObjectURL(blob) {
    if (!(blob instanceof Blob)) throw new TypeError("Only a Blob is given an address.");
    return host("keepObject", blob.type, shared(blob._bytes));
  }
  static revokeObjectURL(address) { host("revokeObject", String(address)); }
  _set(part, value) {
    const changed = host("urlWith", this[PARTS].href, part, String(value));
    if (changed) this[PARTS] = changed;
  }
  get searchParams() {
    if (!this._params) define(this, { _params: new URLSearchParams(this[PARTS].search, this) });
    return this._params;
  }
  toString() { return this[PARTS].href; }
  toJSON() { return this[PARTS].href; }
}
for (const part of ["href", "protocol", "username", "password", "host", "hostname", "port", "pathname", "search", "hash"]) {
  Object.defineProperty(URL.prototype, part, {
    get() { return this[PARTS][part]; },
    set(value) {
      if (part === "href") this[PARTS] = parseURL(value);
      else this._set(part, value);
      if (part === "search" || part === "href") define(this, { _params: null });
    },
    configurable: true, enumerable: true,
  });
}
Object.defineProperty(URL.prototype, "origin", { get() { return this[PARTS].origin; }, configurable: true, enumerable: true });

// location is where the page is: setting it, or a part of it, goes
// there, a place in the page itself (#…) without leaving it.
let here = parseURL(host("address"));
// placeIn is the address of a place in a page: an empty one is the page's
// own with its "#", without which it would be loaded again.
const placeIn = (url) => (url.hash ? url.href : url.href.split("#")[0] + "#");
const go = (address, replace) => {
  const to = host("url", String(address), here.href);
  if (!to) throw new DOMException(`'${address}' is not a valid URL.`, "SyntaxError");
  if (to.href.split("#")[0] === here.href.split("#")[0] && (to.hash || String(address).includes("#"))) {
    if (to.href !== here.href) moved(to, null, replace ? "replace" : "push", true);
    return;
  }
  host("navigate", to.href, Boolean(replace));
};
// moved is the page at another address without having left: a place in
// it, or what a script pushed.
const moved = (to, state, how, hashed) => {
  const old = here.href;
  here = to;
  historyState = state;
  if (how) host("history", how, to.href, Boolean(hashed));
  if (hashed) dispatch(window, trusted(new HashChangeEvent("hashchange", { oldURL: old, newURL: to.href })));
};
const location = {
  assign(address) { go(address, false); },
  replace(address) { go(address, true); },
  reload() { host("reload"); },
  toString() { return here.href; },
  get ancestorOrigins() { return []; },
};
for (const part of ["href", "protocol", "host", "hostname", "port", "pathname", "search", "hash", "origin"]) {
  Object.defineProperty(location, part, {
    get() { return here[part]; },
    set(value) {
      if (part === "href") return go(value, false);
      if (part === "origin") return undefined;
      const changed = host("urlWith", here.href, part, String(value));
      if (!changed) return undefined;
      return go(part === "hash" ? placeIn(changed) : changed.href, false);
    },
    configurable: true, enumerable: true,
  });
}

// history is the tab's, as far as it is this page's: what the page
// pushed, and going back and forth through it.
let historyState = null;
const states = new Map();
const history = {
  get length() { return host("history", "length", ""); },
  get state() { return historyState; },
  scrollRestoration: "auto",
  pushState(state, _, address) { history._put(state, address, "push"); },
  replaceState(state, _, address) { history._put(state, address, "replace"); },
  _put(state, address, how) {
    const to = address === undefined || address === null ? here : host("url", String(address), here.href);
    if (!to || to.origin !== here.origin) {
      throw new DOMException(`A history state object with URL '${address}' cannot be created in a document with origin '${here.origin}'.`, "SecurityError");
    }
    const kept = state === undefined ? null : structuredClone(state);
    states.set(to.href, kept);
    moved(to, kept, how, false);
  },
  back() { host("go", -1); },
  forward() { host("go", 1); },
  go(delta) {
    if (!delta) host("reload");
    else host("go", Number(delta));
  },
};
// arrived is the tab back at an address this page pushed: the state it
// kept for it pops.
const arrived = (address) => {
  const to = parseURL(address);
  const hashed = to.href.split("#")[0] === here.href.split("#")[0] && to.hash !== here.hash;
  const old = here.href;
  here = to;
  historyState = states.has(to.href) ? states.get(to.href) : null;
  dispatch(window, trusted(new PopStateEvent("popstate", { state: historyState })));
  if (hashed) dispatch(window, trusted(new HashChangeEvent("hashchange", { oldURL: old, newURL: to.href })));
};

// ---- what else a window has

const storage = (area) => {
  const methods = {
    getItem(key) { return host("storage", area, "get", String(key)); },
    setItem(key, value) { host("storage", area, "set", String(key), String(value)); },
    removeItem(key) { host("storage", area, "remove", String(key)); },
    clear() { host("storage", area, "clear", ""); },
    key(i) { const keys = host("storage", area, "keys", ""); return i < keys.length ? keys[i] : null; },
  };
  return new Proxy(methods, {
    get(target, name) {
      if (typeof name !== "string") return undefined;
      if (name === "length") return host("storage", area, "keys", "").length;
      if (name in target) return target[name];
      const value = target.getItem(name);
      return value === null ? undefined : value;
    },
    set(target, name, value) { target.setItem(name, value); return true; },
    has(target, name) { return name in target || target.getItem(name) !== null; },
    deleteProperty(target, name) { target.removeItem(name); return true; },
    ownKeys() { return host("storage", area, "keys", ""); },
    getOwnPropertyDescriptor(target, name) {
      const value = target.getItem(name);
      return value === null ? undefined : { value, enumerable: true, configurable: true, writable: true };
    },
  });
};

const performance = {
  timeOrigin: Date.now() - now(),
  now,
  mark(name) { return { name, entryType: "mark", startTime: now(), duration: 0 }; },
  measure(name) { return { name, entryType: "measure", startTime: 0, duration: now() }; },
  clearMarks() {}, clearMeasures() {}, clearResourceTimings() {},
  getEntries() { return []; }, getEntriesByName() { return []; }, getEntriesByType() { return []; },
  timing: { navigationStart: Date.now() - now() },
  navigation: { type: 0, redirectCount: 0 },
  toJSON() { return {}; },
};

// navigator says what light's requests say: its User-Agent, the user's
// languages, and of the machine what is true. The names every browser
// answers alike (Netscape, Mozilla, Gecko) are those constants; light
// has no plugin, and nothing here names another browser.
const told = host("navigator");
const none = (extra) => Object.freeze({ length: 0, item: () => null, namedItem: () => null, ...extra, [Symbol.iterator]: function* () {} });
const navigator = {
  userAgent: told.agent, appName: "Netscape", appCodeName: "Mozilla", appVersion: told.agent.replace(/^Mozilla\//, ""),
  product: "Gecko", vendor: "", platform: told.platform,
  language: told.languages[0], languages: Object.freeze([...told.languages]), onLine: true,
  get cookieEnabled() { return host("canCookie"); },
  doNotTrack: null, hardwareConcurrency: told.cores, maxTouchPoints: 0, webdriver: told.driven,
  plugins: none({ refresh() {} }), mimeTypes: none(), pdfViewerEnabled: false,
  javaEnabled: () => false,
  sendBeacon: (url, data) => beacon(url, data),
  clipboard: {
    writeText: () => Promise.reject(new DOMException("light keeps the clipboard from scripts.", "NotAllowedError")),
    readText: () => Promise.reject(new DOMException("light keeps the clipboard from scripts.", "NotAllowedError")),
  },
  serviceWorker: undefined,
};

const CSS = {
  escape(text) {
    return String(text).replace(/[^a-zA-Z0-9_ -￿-]/g, (c) => "\\" + c).replace(/^(-?)(\d)/, (_, dash, digit) => `${dash}\\3${digit} `);
  },
  supports() { return false; },
};

// mediaText is a media query list as CSSOM writes it: each query in
// lower case, a space after its colons, without an "all" that adds
// nothing, and "not all" for one that is none.
const mediaText = (text) => {
  const queries = [];
  let depth = 0, query = "";
  for (const char of text) {
    if (char === "," && depth === 0) {
      queries.push(query);
      query = "";
      continue;
    }
    if (char === "(") depth++;
    if (char === ")") depth--;
    query += char;
  }
  queries.push(query);
  if (queries.length === 1 && !query.trim()) return "";

  return queries.map((each) => {
    const written = each.trim().toLowerCase().replace(/\s+/g, " ").replace(/ ?: ?/g, ": ").replace(/^all and (?=\()/, "");
    const opened = written.split("(").length, closed = written.split(")").length;
    return /^[a-z(-]/.test(written) && opened === closed ? written : "not all";
  }).join(", ");
};

// mediaLists are the lists something listens to, by their numbers, which
// follow the order they were made in: they hear of a change in it.
const mediaLists = new Map();
let mediaCount = 0;
let heedMedia;

class MediaQueryList extends EventTarget {
  #media;
  #number = ++mediaCount;

  constructor(key, query) {
    if (key !== token) illegal();
    super();
    this.#media = mediaText(String(query));
  }

  static {
    heedMedia = (list) => {
      if (mediaLists.has(list.#number)) return;
      mediaLists.set(list.#number, list);
      host("watchMedia", list.#number, list.#media);
    };
  }

  get media() { return this.#media; }
  get matches() { return host("media", this.#media); }
  addListener(fn) { this.addEventListener("change", fn); }
  removeListener(fn) { this.removeEventListener("change", fn); }
  removeEventListener(type, callback, options) {
    super.removeEventListener(type, callback, options);
    if (String(type) !== "change" || this.onchange || listenersOf(this)?.get("change")?.length) return;
    if (mediaLists.delete(this.#number)) host("unwatchMedia", this.#number);
  }
}
withHandlers(MediaQueryList.prototype, ["change"]);

// mediaChanged tells the lists that hold no more, or hold now.
const mediaChanged = (...told) => {
  for (let i = 0; i < told.length; i += 2) {
    const list = mediaLists.get(told[i]);
    if (list) dispatch(list, trusted(new MediaQueryListEvent("change", { media: list.media, matches: told[i + 1] })));
  }
};

// VisualViewport is the part of the page's view that shows: all of it,
// as light does not pinch a page.
class VisualViewport extends EventTarget {
  constructor(key) {
    if (key !== token) illegal();
    super();
  }
  get offsetLeft() { return 0; }
  get offsetTop() { return 0; }
  get pageLeft() { return window.scrollX; }
  get pageTop() { return window.scrollY; }
  get width() { return window.innerWidth; }
  get height() { return window.innerHeight; }
  get scale() { return 1; }
}
withHandlers(VisualViewport.prototype, ["resize", "scroll", "scrollend"]);
const visualViewport = new VisualViewport(token);

// computedKnown is each element's computed values as read since the
// tree last changed, and its version then: a script reading the same
// properties again, as a positioning library walking the ancestors does
// for each placement it tries, asks light once a property until the tree
// changes, where each read was a call of its own.
const computedKnown = new WeakMap();
const valuesOf = (element) => {
  const known = computedKnown.get(element);
  if (known && known.version === bag.version) return known.values;
  const values = new Map();
  computedKnown.set(element, { version: bag.version, values });
  treeRead();
  return values;
};

// computed is the style of an element, or of its pseudo-element pseudo,
// as ui computed it: every property after the cascade, a width and a
// height as laid out. An element ui has not styled yet answers by what
// light knows of it: what its style attribute says, and whether and how
// wide it is laid out.
// One out of the page has none: every property is "", and there are no names.
const computedStyle = (element, pseudo) => {
  const own = declarations(element.getAttribute("style") || "");
  const of = pseudo == null ? "" : String(pseudo);
  const value = (name) => {
    name = kebab(String(name));
    const known = of === "" ? valuesOf(element) : null;
    if (known && known.has(name)) return known.get(name);
    if (!element.isConnected) return "";
    const computed = host("computed", element[REF], name, of);
    if (computed !== null) {
      if (known) known.set(name, computed);
      return computed;
    }
    const [, , width, height] = host("box", element[REF]);
    const laid = host("laid", element[REF]);
    if (own.has(name)) return own.get(name).replace(/\s*!important$/, "");
    switch (name) {
      case "display": return laid ? (width || height ? "block" : "inline") : "none";
      case "visibility": return "visible";
      case "width": return `${width}px`;
      case "height": return `${height}px`;
      case "opacity": return "1";
      case "position": return "static";
      default: return "";
    }
  };
  // names are the properties listed, asked of ui again only once a
  // style may have changed: a loop over length and item reads them at
  // each step.
  let listed = null;
  let since = -1;
  const names = () => {
    if (!element.isConnected) return [];
    const changes = host("styleChanges", element[REF]);
    if (listed === null || changes !== since) {
      const style = host("computedStyle", element[REF]) || Array.from(own);
      listed = style.map(([property]) => property);
      since = changes;
    }
    return listed;
  };
  return new Proxy({}, {
    get(_, name) {
      if (name === Symbol.iterator) return () => names().values();
      if (typeof name !== "string") return undefined;
      if (name === "getPropertyValue") return value;
      if (name === "getPropertyPriority") return () => "";
      if (name === "cssText") return "";
      if (name === "length" || name === "item") {
        const listed = names();
        return name === "length" ? listed.length : (i) => listed[i] || "";
      }
      return value(name === "cssFloat" ? "float" : name);
    },
    has() { return true; },
    ownKeys() { return names(); },
    getOwnPropertyDescriptor(_, name) { return { value: value(name), enumerable: true, configurable: true }; },
  });
};

// Bytes cross to light and back in a buffer both see: shared is one
// holding bytes, for light to read, and a new one is for it to fill.
const SharedBuffer = SharedArrayBuffer;
const shared = (bytes) => {
  const buffer = new SharedBuffer(bytes.length);
  new Uint8Array(buffer).set(bytes);
  return buffer;
};
// utf8 decodes as UTF-8 without its byte order mark, and with a label
// in the encoding a byte order mark tells of, else the label's.
const utf8 = {
  encode(text) {
    text = String(text);
    const buffer = new SharedBuffer(text.length * 3);
    return new Uint8Array(buffer, 0, host("utf8", text, buffer)).slice();
  },
  decode(bytes, label = "") { return host("text8", shared(bytes), label); },
};
class TextEncoder {
  get encoding() { return "utf-8"; }
  encode(text = "") { return utf8.encode(text); }
  encodeInto(text, into) {
    const bytes = utf8.encode(text).subarray(0, into.length);
    into.set(bytes);
    return { read: text.length, written: bytes.length };
  }
}
class TextDecoder {
  constructor(label = "utf-8") {
    if (!/^(utf-?8|unicode-1-1-utf-8)$/i.test(label)) throw new RangeError(`light decodes UTF-8 only, not '${label}'`);
  }
  get encoding() { return "utf-8"; }
  decode(input) {
    if (input === undefined) return "";
    const view = input instanceof ArrayBuffer ? new Uint8Array(input) : new Uint8Array(input.buffer, input.byteOffset, input.byteLength);
    return utf8.decode(view);
  }
}

const crypto = {
  getRandomValues(array) {
    const bytes = host("random", array.byteLength);
    new Uint8Array(array.buffer, array.byteOffset, array.byteLength).set(bytes);
    return array;
  },
  randomUUID() {
    const b = host("random", 16);
    b[6] = (b[6] & 0x0f) | 0x40;
    b[8] = (b[8] & 0x3f) | 0x80;
    const hex = b.map((n) => n.toString(16).padStart(2, "0")).join("");
    return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
  },
  subtle: undefined,
};

// light measures nothing for a PerformanceObserver to be told.
class PerformanceObserver {
  observe() {}
  disconnect() {}
  takeRecords() { return []; }
}
PerformanceObserver.supportedEntryTypes = [];

// ---- shadow roots
//
// A shadow root is kept by its host for the host's scripts, which fill
// and read it as a fragment; light draws none: the host shows its own
// children, where Chrome shows the shadow tree (docs/reference.md).

// shadows are the shadow roots by host, and shadowStates what each was
// attached with.
const shadows = new WeakMap();
const shadowStates = new WeakMap();
// shadowHosts are the elements of HTML that may have a shadow root, but
// those of a page's own.
const shadowHosts = new Set(["article", "aside", "blockquote", "body", "div", "footer", "h1", "h2", "h3", "h4", "h5",
  "h6", "header", "main", "nav", "p", "section", "span"]);

class ShadowRoot extends DocumentFragment {
  constructor(key, ref) {
    if (key !== token) illegal();
    super(token, ref);
  }
  get isConnected() { return this.host.isConnected; }
  get mode() { return shadowStates.get(this).mode; }
  get host() { return shadowStates.get(this).host; }
  get delegatesFocus() { return shadowStates.get(this).delegatesFocus; }
  get clonable() { return shadowStates.get(this).clonable; }
  get serializable() { return shadowStates.get(this).serializable; }
  get slotAssignment() { return shadowStates.get(this).slotAssignment; }
  get activeElement() { return null; }
  get styleSheets() { return []; }
  get adoptedStyleSheets() { return shadowStates.get(this).adopted; }
  set adoptedStyleSheets(sheets) { shadowStates.get(this).adopted = Array.from(sheets); }
  get innerHTML() { return host("html", this[REF], false); }
  set innerHTML(markup) { writeMarkup(this, markup === null ? "" : String(markup)); }
  getHTML() { return this.innerHTML; }
  setHTMLUnsafe(markup) { writeMarkup(this, String(markup), { declares: true }); }
}
withHandlers(ShadowRoot.prototype, ["slotchange"]);

// mayHost reports whether element is of a kind that may have a shadow root.
const mayHost = (element) => element[NS] === "" && (shadowHosts.has(element[TAG]) || validCustomName(element[TAG]));

// attachShadow gives element a shadow root of init's mode, as
// Element.attachShadow does: the one its markup declared, emptied, the
// first time a script asks for one of that mode.
const attachShadow = (element, init) => {
  const mode = init && init.mode;
  if (mode !== "open" && mode !== "closed") throw new TypeError(`"${mode}" is no mode of a shadow root`);
  const local = element[TAG];
  if (!mayHost(element)) {
    throw new DOMException(`A ${local} cannot have a shadow root`, "NotSupportedError");
  }
  const before = shadows.get(element);
  if (before) {
    const state = shadowStates.get(before);
    if (!state.declared || state.mode !== mode) {
      throw new DOMException("This element has a shadow root", "NotSupportedError");
    }
    state.declared = false;
    before.innerHTML = "";
    return before;
  }
  const root = new ShadowRoot(token, host("create", FRAGMENT, "", element.ownerDocument[REF]));
  wrappers.set(root[REF], root);
  shadowStates.set(root, {
    host: element,
    mode,
    delegatesFocus: Boolean(init.delegatesFocus),
    clonable: Boolean(init.clonable),
    serializable: Boolean(init.serializable),
    slotAssignment: init.slotAssignment === "manual" ? "manual" : "named",
    adopted: [],
  });
  shadows.set(element, root);
  shadowsMade = true;
  if (init.clonable) clonableShadows = true;
  hostTags.add(CSS.escape(local));
  return root;
};

// withShadowsOf is the copy of node that light just made, of number ref, with copies of the
// shadow trees that are clonable. Its elements are built by their classes once these are
// there, so that a class finds the one its element was copied with.
const withShadowsOf = (node, ref, deep) => {
  const before = heldBack;
  let copy;
  heldBack = true;
  try {
    copy = wrap(ref);
    copyShadows(node, copy, deep);
  } finally {
    heldBack = before;
  }

  if (!heldBack && definitions.size > 0) upgradeWithin(copy);
  return copy;
};
// upgradeWithin has node and all under it, in shadow trees too, built by their classes.
const upgradeWithin = (node) => {
  if (node instanceof HTMLElement) upgrade(node);
  if (shadows.has(node)) upgradeWithin(shadows.get(node));
  for (const child of kidsOf(node)) if (child instanceof Element) upgradeWithin(child);
};
// copyShadows gives copy, a copy of element, a copy of its shadow tree where that is
// clonable, and when the copy is deep, those under element to what they were copied to.
const copyShadows = (element, copy, deep) => {
  const root = shadows.get(element);
  if (root && root.clonable) {
    const made = attachShadow(copy, root);
    shadowStates.get(made).declared = shadowStates.get(root).declared;
    for (const child of kidsOf(root)) insert(made, nodeCopy(child, true), null);
  }
  if (!deep) return;

  if (element instanceof HTMLTemplateElement) copyShadows(element.content, copy.content, true);
  const copies = kidsOf(copy);
  kidsOf(element).forEach((child, i) => {
    if (child instanceof Element) copyShadows(child, copies[i], true);
  });
};

// Markup declares a shadow root with a template that says its mode: what
// it holds becomes the root of the element it is in, and it goes.
reflects(HTMLTemplateElement.prototype, {
  shadowRootMode: keyword("shadowrootmode", ["open", "closed"]),
  shadowRootDelegatesFocus: flag("shadowrootdelegatesfocus"),
  shadowRootClonable: flag("shadowrootclonable"),
  shadowRootSerializable: flag("shadowrootserializable"),
});

// declaredRoot is the root template gives the element it is in, null
// where it is a template as any other.
const declaredRoot = (template) => {
  const element = template.parentElement;
  const mode = template.shadowRootMode;
  if (mode === "" || !element || !mayHost(element) || shadows.has(element)) return null;

  const root = attachShadow(element, {
    mode,
    delegatesFocus: template.shadowRootDelegatesFocus,
    clonable: template.shadowRootClonable,
    serializable: template.shadowRootSerializable,
  });
  shadowStates.get(root).declared = true;
  return root;
};

// declareShadows gives the elements under top, and those its templates hold, the shadow
// roots their markup, just read, declares, before any of them is built by a class.
const declareIn = (top) => {
  for (const template of foundIn(top, "template")) {
    const root = template.parentNode === top ? null : declaredRoot(template);
    if (!root) {
      declareIn(template.content);
      continue;
    }
    for (const child of kidsOf(template.content)) insert(root, child, null);
    detach(template);
    cameOpen([root]);
    declareIn(root);
  }
};
const declareShadows = (top) => {
  heldBack = true;
  try {
    hushing(() => declareIn(top));
  } finally {
    heldBack = false;
  }
};
define(Document, {
  parseHTMLUnsafe(markup) {
    const made = parseDocument(String(markup), "text/html");
    declareShadows(made);
    return made;
  },
});

// shadowOf is the shadow root a script sees of element: an open one.
const shadowOf = (element) => {
  const root = shadows.get(element);
  return root && root.mode === "open" ? root : null;
};

class DOMParser {
  parseFromString(markup, type) { return parseDocument(markup, type); }
}
class XMLSerializer {
  serializeToString(node) { return writtenAsXML(node); }
}
