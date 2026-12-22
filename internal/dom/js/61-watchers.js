// ---- observers of what is in view, and of sizes
//
// light looks at what they watch once a page is drawn, and tells the
// page only of what changed (internal/dom/watches.go).

// watchers are the observers by the number of each element they watch: a
// number is one observer's and one element's.
const watchers = new Map();
let watchCount = 0;

// Watcher is what the two have in common: what they watch, by element,
// and how they are told. An element is held by the page, or by nothing.
class Watcher {
  #callback;
  #numbers = new Set();
  #ofTarget = new WeakMap();

  constructor(callback, name) {
    if (typeof callback !== "function") throw new TypeError(`${name} needs a function`);
    this.#callback = callback;
  }

  has(target) { return this.#ofTarget.has(target); }

  add(target, observer) {
    watchCount++;
    watchers.set(watchCount, { watcher: this, observer });
    this.#numbers.add(watchCount);
    this.#ofTarget.set(target, watchCount);
    return watchCount;
  }

  remove(target) {
    const number = this.#ofTarget.get(target);
    if (number === undefined) return;
    this.#ofTarget.delete(target);
    this.forget(number);
    host("unwatch", number);
  }

  clear() {
    const numbers = [...this.#numbers];
    if (!numbers.length) return;
    this.#ofTarget = new WeakMap();
    for (const number of numbers) this.forget(number);
    host("unwatch", ...numbers);
  }

  forget(number) {
    this.#numbers.delete(number);
    watchers.delete(number);
  }

  tell(entries, observer) { guarded(this.#callback, observer, [entries, observer]); }
}

// tellWatchers gives each observer its entries, made from as many values of a
// flat list each, in the order they came to be watched.
const tellWatchers = (values, count, entryOf) => {
  const byWatcher = new Map();
  for (let i = 0; i < values.length; i += count) {
    const watching = watchers.get(values[i]);
    if (!watching) continue;
    const { watcher, observer } = watching;
    if (!byWatcher.has(watcher)) byWatcher.set(watcher, { observer, entries: [] });
    byWatcher.get(watcher).entries.push(entryOf(values.slice(i + 1, i + count)));
  }
  for (const [watcher, { observer, entries }] of byWatcher) watcher.tell(entries, observer);
};

const elementGiven = (target, name) => {
  if (!(target instanceof Element)) throw new TypeError(`${name} observes an Element`);
};

// lengthsInPx are the units a margin may be written in besides percents.
const lengthsInPx = { px: 1, cm: 96 / 2.54, mm: 96 / 25.4, q: 96 / 101.6, in: 96, pt: 96 / 72, pc: 16 };

// marginOf reads a rootMargin or a scrollMargin: its four sides, each a
// number and whether it is in percents.
const marginOf = (text, name) => {
  const sides = String(text).trim().split(/\s+/).filter(Boolean).map((side) => {
    const [, number, unit] = /^([-+]?(?:\d+\.?\d*|\.\d+)(?:e[-+]?\d+)?)(%|[a-z]+)$/i.exec(side) || [];
    if (unit === "%") return { of: Number(number), percent: true };
    const px = unit && lengthsInPx[unit.toLowerCase()];
    if (!px) throw new DOMException(`${name} is written in pixels or in percents, not '${side}'.`, "SyntaxError");
    return { of: Math.trunc(Number(number) * px), percent: false };
  });
  if (sides.length > 4) throw new DOMException(`${name} has four sides at most.`, "SyntaxError");
  const [top = { of: 0, percent: false }, right = top, bottom = top, left = right] = sides;
  return [top, right, bottom, left];
};
const marginText = (sides) => sides.map(({ of, percent }) => of + (percent ? "%" : "px")).join(" ");

const thresholdsOf = (given) => {
  const list = typeof given === "object" && given !== null ? [...given] : [given];
  const numbers = list.map((value) => {
    const number = Number(value);
    if (!Number.isFinite(number)) throw new TypeError("A threshold is a finite number.");
    if (number < 0 || number > 1) throw new RangeError("A threshold is between 0 and 1.");
    return number;
  });
  if (!numbers.length) numbers.push(0);
  return Object.freeze(numbers.sort((a, b) => a - b));
};

class IntersectionObserverEntry {
  #init;

  constructor(init) {
    const given = dictionaryOf(init, "IntersectionObserverEntryInit");
    for (const key of ["boundingClientRect", "intersectionRatio", "intersectionRect", "isIntersecting", "isVisible",
      "rootBounds", "target", "time"]) {
      if (given[key] === undefined) throw new TypeError(`An IntersectionObserverEntry needs its ${key}.`);
    }
    elementGiven(given.target, "An IntersectionObserverEntry");
    this.#init = {
      time: toDouble(given.time),
      rootBounds: given.rootBounds === null ? null : DOMRectReadOnly.fromRect(given.rootBounds),
      boundingClientRect: DOMRectReadOnly.fromRect(given.boundingClientRect),
      intersectionRect: DOMRectReadOnly.fromRect(given.intersectionRect),
      isIntersecting: Boolean(given.isIntersecting),
      isVisible: Boolean(given.isVisible),
      intersectionRatio: toDouble(given.intersectionRatio),
      target: given.target,
    };
  }

  get time() { return this.#init.time; }
  get rootBounds() { return this.#init.rootBounds; }
  get boundingClientRect() { return this.#init.boundingClientRect; }
  get intersectionRect() { return this.#init.intersectionRect; }
  get isIntersecting() { return this.#init.isIntersecting; }
  get isVisible() { return this.#init.isVisible; }
  get intersectionRatio() { return this.#init.intersectionRatio; }
  get target() { return this.#init.target; }
}

const rectAt = (values, at) => ({ x: values[at], y: values[at + 1], width: values[at + 2], height: values[at + 3] });

class IntersectionObserver {
  #watcher;
  #root;
  #rootMargin;
  #scrollMargin;
  #thresholds;
  #delay;
  #trackVisibility;

  constructor(callback, options) {
    this.#watcher = new Watcher(callback, "IntersectionObserver");
    const given = dictionaryOf(options, "IntersectionObserverInit");
    const { delay = 0, root = null, rootMargin = "0px", scrollMargin = "0px", threshold = 0, trackVisibility = false } = given;
    if (root !== null && !(root instanceof Element) && !(root instanceof Document)) {
      throw new TypeError("The root of an IntersectionObserver is an Element or a Document.");
    }
    this.#root = root;
    this.#rootMargin = marginOf(rootMargin, "rootMargin");
    this.#scrollMargin = marginOf(scrollMargin, "scrollMargin");
    this.#thresholds = thresholdsOf(threshold);
    this.#trackVisibility = Boolean(trackVisibility);
    this.#delay = Math.max(Math.trunc(Number(delay)) || 0, this.#trackVisibility ? 100 : 0);
  }

  get root() { return this.#root; }
  get rootMargin() { return marginText(this.#rootMargin); }
  get scrollMargin() { return marginText(this.#scrollMargin); }
  get thresholds() { return this.#thresholds; }
  get delay() { return this.#delay; }
  get trackVisibility() { return this.#trackVisibility; }

  observe(target) {
    elementGiven(target, "IntersectionObserver");
    if (this.#watcher.has(target)) return;
    const root = this.#root instanceof Document ? this.#root.documentElement : this.#root;
    const sides = [...this.#rootMargin, ...this.#scrollMargin].flatMap(({ of, percent }) => [of, percent]);
    const number = this.#watcher.add(target, this);
    host("watchSight", target[REF], number, root ? root[REF] : 0, ...sides, ...this.#thresholds);
  }
  unobserve(target) {
    elementGiven(target, "IntersectionObserver");
    this.#watcher.remove(target);
  }
  disconnect() { this.#watcher.clear(); }
  // An entry is given to the callback in the frame that finds it: none
  // waits here.
  takeRecords() { return []; }
}

// sighted tells the observers of what came in view of what they watch,
// or left it.
const sighted = (...values) => {
  const time = now();
  tellWatchers(values, 17, ([ref, isIntersecting, intersectionRatio, rooted, ...rects]) => new IntersectionObserverEntry({
    time,
    target: wrap(ref),
    isIntersecting,
    isVisible: false,
    intersectionRatio,
    boundingClientRect: rectAt(rects, 0),
    intersectionRect: rectAt(rects, 4),
    rootBounds: rooted ? rectAt(rects, 8) : null,
  }));
};

const sizesGiven = new WeakMap();
class ResizeObserverSize {
  constructor() { illegal(); }

  get inlineSize() { return sizesGiven.get(this).inline; }
  get blockSize() { return sizesGiven.get(this).block; }
}
// sizeAt is one box's size as an entry has it, in a list of one.
const sizeAt = (values, at) => {
  const size = Object.create(ResizeObserverSize.prototype);
  sizesGiven.set(size, { inline: values[at], block: values[at + 1] });
  return Object.freeze([size]);
};

const resizes = new WeakMap();
class ResizeObserverEntry {
  constructor() { illegal(); }

  get target() { return resizes.get(this).target; }
  get contentRect() { return resizes.get(this).contentRect; }
  get borderBoxSize() { return resizes.get(this).borderBoxSize; }
  get contentBoxSize() { return resizes.get(this).contentBoxSize; }
  get devicePixelContentBoxSize() { return resizes.get(this).devicePixelContentBoxSize; }
}

// hostsOf are the elements whose shadow trees element is in, from the
// inside out.
const hostsOf = (element) => {
  const hosts = [];
  let root = element.getRootNode();
  while (root instanceof ShadowRoot) {
    hosts.push(root.host[REF]);
    root = root.host.getRootNode();
  }

  return hosts;
};

const resizeBoxes = new Set(["content-box", "border-box", "device-pixel-content-box"]);
class ResizeObserver {
  #watcher;
  #boxes = new WeakMap();

  constructor(callback) { this.#watcher = new Watcher(callback, "ResizeObserver"); }

  observe(target, options) {
    elementGiven(target, "ResizeObserver");
    const { box = "content-box" } = dictionaryOf(options, "ResizeObserverOptions");
    if (!resizeBoxes.has(String(box))) throw new TypeError(`A ResizeObserver watches no '${box}'.`);
    if (this.#watcher.has(target)) {
      if (this.#boxes.get(target) === String(box)) return;
      this.#watcher.remove(target);
    }
    this.#boxes.set(target, String(box));
    host("watchSize", target[REF], this.#watcher.add(target, this), String(box), ...hostsOf(target));
  }
  unobserve(target) {
    elementGiven(target, "ResizeObserver");
    this.#watcher.remove(target);
  }
  disconnect() { this.#watcher.clear(); }
}

// resized tells the observers of the sizes that changed of what they
// watch, and resizedAgain the window that some did again as they were
// told, which waits for the next frame.
const resized = (...values) => tellWatchers(values, 12, ([ref, x, y, width, height, ...boxes]) => {
  const entry = Object.create(ResizeObserverEntry.prototype);
  resizes.set(entry, {
    target: wrap(ref),
    contentRect: new DOMRectReadOnly(x, y, width, height),
    borderBoxSize: sizeAt(boxes, 0),
    contentBoxSize: sizeAt(boxes, 2),
    devicePixelContentBoxSize: sizeAt(boxes, 4),
  });
  return entry;
});
const resizedAgain = () => {
  const message = "ResizeObserver loop completed with undelivered notifications.";
  dispatch(window, trusted(new ErrorEvent("error", { message })));
};

// watchersGone ends what light watches no more: elements that nothing
// holds.
const watchersGone = (...numbers) => {
  for (const number of numbers) watchers.get(number)?.watcher.forget(number);
};
