// ---- mutation observers

// A MutationRecord is what an observer is told of one change.
const recorded = new WeakMap();
class MutationRecord {
  constructor() { illegal(); }
}
for (const key of ["type", "target", "addedNodes", "removedNodes", "previousSibling", "nextSibling", "attributeName",
  "attributeNamespace", "oldValue"]) {
  Object.defineProperty(MutationRecord.prototype, key, {
    get() {
      const record = recorded.get(this);
      if (!record) throw new TypeError("Illegal invocation");
      return record[key];
    },
    enumerable: true, configurable: true,
  });
}
const mutationRecord = (fields) => {
  const record = Object.create(MutationRecord.prototype);
  recorded.set(record, fields);
  return record;
};
const observers = new Set();
let delivering = false;
// A ChangePlace is where a change happened: what stands above its target
// is asked of light once, for all the observers told of the change.
class ChangePlace {
  constructor(target) {
    this.target = target;
    this.line = undefined;
  }
  // numbers are those of the target and of the nodes above it.
  numbers() {
    if (this.line === undefined) {
      const [, ...above] = host("above", this.target[REF]);
      this.line = new Set(above);
    }
    return this.line;
  }
  // isUnder reports whether the target is node or under it.
  isUnder(node) {
    if (node === this.target) return true;
    if (bag.mixed) return isAbove(node, this.target);
    return this.numbers().has(node[REF]);
  }
}
// asksFor reports whether options ask for changes such as this one.
const asksFor = (options, change) => {
  if (change.type === "childList") return options.childList;
  if (change.type === "characterData") return options.characterData;
  if (!options.attributes) return false;
  return !options.attributeFilter || options.attributeFilter.includes(change.attributeName);
};
// keepsOld reports whether options ask for the value there was before a change.
const keepsOld = (options, change) =>
  Boolean(change.type === "attributes" ? options.attributeOldValue : options.characterDataOldValue);
// Followed are the nodes that left a subtree an observer watches, each by
// its number with the options it is followed under: found by what stands
// above a change, however many there are.
class Followed {
  constructor() {
    this.byNumber = new Map();
    this.count = 0;
  }
  add(node, options, source) {
    const ref = node[REF];
    const entry = { node, options, source, order: this.count++ };
    const entries = this.byNumber.get(ref);
    if (entries === undefined) this.byNumber.set(ref, [entry]);
    else if (!entries.some((one) => one.options === options && one.source === source)) entries.push(entry);
  }
  // holding are the entries of the nodes a change happened in, in the
  // order they were added.
  holding(place) {
    const found = [];
    if (this.count === 0) return found;
    for (const ref of bag.mixed ? this.byNumber.keys() : place.numbers()) {
      for (const entry of this.byNumber.get(ref) || []) {
        if (!bag.mixed || place.isUnder(entry.node)) found.push(entry);
      }
    }
    return found.sort((a, b) => a.order - b.order);
  }
  // forget drops the entries that came of watching source.
  forget(source) {
    for (const [ref, entries] of this.byNumber) {
      this.byNumber.set(ref, entries.filter((entry) => entry.source !== source));
    }
  }
}
class MutationObserver {
  constructor(callback) {
    if (typeof callback !== "function") throw new TypeError("MutationObserver needs a function");
    this._callback = callback;
    this._watched = new Map();
    this._records = [];
    this._followed = new Followed();
  }
  observe(target, options = {}) {
    if (!(target instanceof Node)) throw new TypeError("MutationObserver observes a Node");
    const attributes = options.attributes === undefined
      ? options.attributeFilter !== undefined || options.attributeOldValue !== undefined : Boolean(options.attributes);
    const characterData = options.characterData === undefined
      ? options.characterDataOldValue !== undefined : Boolean(options.characterData);
    if (!options.childList && !attributes && !characterData) {
      throw new TypeError("The options object must set at least one of 'attributes', 'characterData', or 'childList' to true.");
    }
    if (!attributes && (options.attributeOldValue || options.attributeFilter !== undefined)) {
      throw new TypeError("The options object asks for attributes it does not watch.");
    }
    if (!characterData && options.characterDataOldValue) {
      throw new TypeError("The options object asks for the old text of text it does not watch.");
    }
    this._watched.set(target, { ...options, attributes, characterData });
    this._followed.forget(target);
    observers.add(this);
    kinWatch();
  }
  disconnect() {
    this._watched.clear();
    this._records = [];
    this._followed = new Followed();
    observers.delete(this);
    kinWatch();
  }
  takeRecords() {
    const records = this._records;
    this._records = [];
    return records;
  }
  // _heard is the options under which the observer is told of a change,
  // null when it is not: those that keep the old value, if any do. What
  // the change took out of a subtree it watches is followed from then on,
  // until it is next told of its records.
  _heard(change, place) {
    const followed = this._followed.holding(place);
    const removed = change.type === "childList" ? change.removedNodes || [] : [];
    let told = null;

    for (const [target, options] of this._watched) {
      if (target !== change.target && !(options.subtree && place.isUnder(target))) continue;
      if (asksFor(options, change) && (told === null || keepsOld(options, change))) told = options;
      if (!options.subtree) continue;
      for (const node of removed) this._followed.add(node, options, target);
    }
    for (const { options, source } of followed) {
      if (asksFor(options, change) && (told === null || keepsOld(options, change))) told = options;
      for (const node of removed) this._followed.add(node, options, source);
    }

    return told;
  }
}
observing = () => observers.size > 0;
observed = (change) => {
  if (!bag.mixed) return observedHere(change);
  for (const one of bag("all")) one.heard(change);
  return undefined;
};
const observedHere = (change) => {
  const place = new ChangePlace(change.target);
  let queued = false;
  for (const observer of observers) {
    const options = observer._heard(change, place);
    if (!options) continue;
    observer._records.push(mutationRecord({
      type: change.type, target: change.target,
      addedNodes: nodeList(Array.from(change.addedNodes || [])),
      removedNodes: nodeList(Array.from(change.removedNodes || [])),
      previousSibling: change.previousSibling || null, nextSibling: change.nextSibling || null,
      attributeName: change.attributeName || null, attributeNamespace: change.attributeNamespace || null,
      oldValue: keepsOld(options, change) && change.oldValue !== undefined ? change.oldValue : null,
    }));
    queued = true;
  }
  if (!queued || delivering) return;
  delivering = true;
  Promise.resolve().then(() => {
    delivering = false;
    for (const observer of Array.from(observers)) {
      observer._followed = new Followed();
      const records = observer.takeRecords();
      if (records.length) guarded(observer._callback, observer, [records, observer]);
    }
  });
};
