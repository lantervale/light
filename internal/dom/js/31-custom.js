// ---- custom elements
//
// A page names an element of its own with a hyphen and builds it with a
// class extending HTMLElement (customElements.define). An element of the
// page's document of that name is made as any other, then built by its
// class: its constructor runs, and HTMLElement's, which its super() reaches
// without light's token, hands it the element being built, as the spec's
// construction stack does.

// definitions are the classes defined, by name, and definedNames their
// names, by class.
const definitions = new Map();
const definedNames = new Map();
// building are the elements being built by their class, the innermost
// last; taken once HTMLElement's constructor handed it over.
const building = [];
// defining is whether a definition is being read, during which another
// is refused.
let defining = false;
afterStop(() => {
  building.length = 0;
  defining = false;
});
// awaited are the promises whenDefined gave for names not defined yet,
// with what settles each.
const awaited = new Map();
// CUSTOM is an element's state once its class built it, "custom", or
// failed to, "failed": it is built once. One built is :defined, which a sheet asks too.
const CUSTOM = Symbol("custom");
// frozenCustoms are the states of those that take no mark, as one frozen by
// its own constructor, and customsFroze whether there is any.
const frozenCustoms = new WeakMap();
let customsFroze = false;
const customOf = (element) => (customsFroze && frozenCustoms.get(element)) || element[CUSTOM];
const markCustom = (element, state) => {
  if (takesMarks(element)) {
    element[CUSTOM] = state;
  } else {
    frozenCustoms.set(element, state);
    customsFroze = true;
  }
  if (state === "custom" && element[REF] !== undefined) host("markDefined", element[REF]);
};

const reservedNames = new Set(["annotation-xml", "color-profile", "font-face", "font-face-src", "font-face-uri",
  "font-face-format", "font-face-name", "missing-glyph"]);
const nameChars = "\\-.0-9_a-z\\u00B7\\u00C0-\\u00D6\\u00D8-\\u00F6\\u00F8-\\u037D\\u037F-\\u1FFF\\u200C\\u200D" +
  "\\u203F\\u2040\\u2070-\\u218F\\u2C00-\\u2FEF\\u3001-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFFD\\u{10000}-\\u{EFFFF}";
const customName = new RegExp(`^[a-z][${nameChars}]*-[${nameChars}]*$`, "u");

// validCustomName reports whether name may name an element of a page's
// own.
const validCustomName = (name) => customName.test(name) && !reservedNames.has(name);

const callbackNames = ["connectedCallback", "disconnectedCallback", "adoptedCallback", "attributeChangedCallback",
  "connectedMoveCallback"];

// definitionOf is the definition of an element of the page's document
// local names in namespace, undefined for none: an element extending
// another is not built yet.
const definitionOf = (local, namespace) => {
  const definition = namespace === "" ? definitions.get(local) : undefined;
  return definition && definition.local === local ? definition : undefined;
};

// ofThePage reports whether node is the page's document's.
const ofThePage = (node) => !(strangers || bag.mixed) || ownerRef(node) === 0;

// build has element built by the class of definition, and gives what its
// constructor made of it.
const build = (definition, element) => {
  const entry = { element, taken: false };
  building.push(entry);
  markCustom(element, "failed");
  try {
    const made = new definition.constructor();
    markCustom(made, "custom");
    return made;
  } finally {
    building.pop();
  }
};

// heldBack keeps the elements of markup just read from being built until
// they have the shadow roots it gives them, which their classes look for.
let heldBack = false;
afterStop(() => { heldBack = false; });

// upgrade has element built by its class, unless it was built, or
// tried, and tells it of the attributes it observes and of its place in
// the page, as the spec's upgrade does; it reports whether it did.
const upgrade = (element) => {
  const definition = customOf(element) || heldBack ? undefined : definitionOf(element[TAG], element[NS]);
  if (!definition || !ofThePage(element)) return false;

  const attributes = attrRows(element), connected = element.isConnected;
  builtQuietly(definition, element);
  for (const [, value, space, , local] of attributes) {
    if (observes(element, local)) owe(element, "attributeChangedCallback", [local, null, value, space || null]);
  }
  if (connected) owe(element, "connectedCallback", []);
  tellOwed(element);

  return true;
};

// owed are what elements are still to be told, in the order it happened to
// each: a callback that moves an element not told yet has it hear the first
// thing first, as the spec's custom element reactions do.
const owed = new WeakMap();

// oweTurn adds what tells element of a thing to what it is owed.
const oweTurn = (element, tell) => {
  const turns = owed.get(element);
  if (turns) turns.push(tell);
  else owed.set(element, [tell]);
};

// tellOwed tells element all it is owed.
const tellOwed = (element) => {
  const turns = owed.get(element);
  while (turns && turns.length > 0) turns.shift()();
};

// builtDefinition is the definition that built element, undefined for
// none.
const builtDefinition = (element) =>
  (customOf(element) === "custom" ? definitionOf(element[TAG], element[NS]) : undefined);

// owe has element owed a call of the callback name of the class that built
// it, if it has one, with args; what it throws is reported.
const owe = (element, name, args) => {
  const definition = builtDefinition(element);
  const callback = definition && definition.callbacks[name];
  if (!callback) return;

  oweTurn(element, () => guarded(callback, element, args));
};

// react is owe, told now, after what element is owed already.
const react = (element, name, args) => {
  owe(element, name, args);
  tellOwed(element);
};

// observes reports whether the class that built element observes its
// attribute local.
const observes = (element, local) => {
  const definition = builtDefinition(element);
  return definition !== undefined && definition.observedAttributes.includes(local);
};

// attributeChanged tells element of its attribute local, of namespace
// space, going from was to is, when its class observes it.
const attributeChanged = (element, local, was, is, space = null) => {
  if (observes(element, local)) react(element, "attributeChangedCallback", [local, was, is, space]);
};

// upgradeIn has the elements of name in the page's document built by the
// class just defined for it, in tree order.
const upgradeIn = (name) => {
  const elements = withShadows(host("query", 0, tagsAsked([CSS.escape(name)]), true)).map(wrap);
  for (const element of elements) if (element[TAG] === name) upgrade(element);
};

// built is build for an element a script asked for by its name, which
// is what the constructor gives back, a TypeError where it is no HTML
// element.
const built = (definition, element) => {
  const made = build(definition, element);
  if (!(made instanceof HTMLElement)) throw new TypeError("A custom element's constructor gave no HTML element");
  return made;
};

// builtQuietly is build for an element the page's markup made: what its
// constructor throws is reported, and leaves the element as it is.
const builtQuietly = (definition, element) => {
  try {
    build(definition, element);
  } catch (error) {
    report(error);
  }
  return element;
};

// takeBuilt is the element HTMLElement's constructor hands to a class it
// is reached from by super(): the one being built, with the class's
// prototype, or for `new` of the class an element made now. A class
// extending another element is none of HTMLElement's.
const takeBuilt = (target) => {
  const name = definedNames.get(target);
  if (name === undefined || definitions.get(name).local !== name) illegal();
  const entry = building.at(-1);
  if (!entry) {
    const made = madeElement(host("createNamed", name, "", pageRef));
    Object.setPrototypeOf(made, target.prototype);
    markCustom(made, "custom");
    return made;
  }
  if (entry.taken) throw new TypeError("This custom element was already built");
  entry.taken = true;
  // One that the page froze keeps its own, and is built all the same.
  Reflect.setPrototypeOf(entry.element, target.prototype);
  return entry.element;
};

// hostTags are the names of the elements that were given a shadow root,
// as a selector has them: with the names defined, they find the shadow
// trees under a node.
const hostTags = new Set();
const tagsAsked = (names) => [...new Set([...names, ...hostTags])].join(",");

// customUnder are the numbers of the elements of the names defined
// under node, in tree order, with those of the shadow trees under it: a
// host's before its children. The hosts are among them, of any name. known
// asks for those alone that a script may have an object for: for whoever makes
// none for the others, as a number without one is never let go of.
const customUnder = (node, known = false) => {
  const names = [...definitions.values()].filter((d) => d.local === d.name).map((d) => CSS.escape(d.name));
  if (names.length === 0) return [];
  return withShadows(host("query", node[PAGE] ? 0 : node[REF], tagsAsked(names), true, known), known);
};

// withShadows are refs, each followed by those of its shadow tree.
const withShadows = (refs, known = false) => {
  if (!shadowsMade) return refs;
  return refs.flatMap((ref) => {
    const element = met(ref);
    const root = element && shadows.get(element);
    return root ? [ref, ...customUnder(root, known)] : [ref];
  });
};

// customRefs is customUnder, node first when it is one of them or a host.
const customRefs = (node, known = false) => {
  const found = customUnder(node, known);
  const counts = node instanceof Element && (definitionOf(node[TAG], node[NS]) || shadows.has(node));
  return counts ? [...withShadows([node[REF]], known), ...found] : found;
};

// met is the object a script has for the node of ref, undefined while
// it has none.
const met = (ref) => {
  const kept = wrappers.get(ref);
  return kept instanceof WeakRef ? kept.deref() : kept;
};

// customEntered tells the elements of the names defined that nodes put
// in the page brought of their place, upgrading those not built yet:
// one no script met yet is, and told, as it is first met.
const customEntered = (nodes) => {
  if (definitions.size === 0) return;
  for (const node of nodes) {
    if (node.isConnected) tellEntered(customRefs(node));
  }
};

// customWrittenIn is customEntered for what was just written in parent.
const customWrittenIn = (parent) => {
  if (definitions.size > 0 && parent.isConnected) tellEntered(customUnder(parent));
};

// tellEntered tells the elements of refs, just put in the page, of it: all
// are owed it before the first hears it, for its callback may move the others.
const tellEntered = (refs) => {
  const elements = refs.map(met);
  for (const element of elements) {
    if (!element) continue;
    if (customOf(element)) owe(element, "connectedCallback", []);
    else oweTurn(element, () => upgrade(element));
  }

  refs.forEach((ref, at) => {
    if (elements[at]) tellOwed(elements[at]);
    else wrap(ref);
  });
};

// customLeft tells elements, taken out of the page, that they left it.
const customLeft = (elements) => {
  for (const element of elements) owe(element, "disconnectedCallback", []);
  for (const element of elements) tellOwed(element);
};

// customLeaving are the elements built by the classes defined that
// nodes, about to leave the page, take out of it.
const customLeaving = (nodes) => {
  if (definitions.size === 0) return [];
  const connected = nodes.filter((node) => node.isConnected);
  return builtOf(connected.flatMap((node) => customRefs(node, true)));
};

// customEmptying are the elements built by the classes defined under
// parent, whose content is about to be replaced.
const customEmptying = (parent) => {
  if (definitions.size === 0 || !parent.isConnected) return [];
  return builtOf(customUnder(parent, true));
};

// builtOf are the elements of refs a class built.
const builtOf = (refs) => refs.map(met).filter((element) => element && customOf(element) === "custom");

// callbacksOf are the reactions prototype names, each a function or
// undefined.
const callbacksOf = (prototype) => {
  const callbacks = {};
  for (const name of callbackNames) {
    const callback = prototype[name];
    if (callback !== undefined && typeof callback !== "function") {
      throw new TypeError(`The ${name} of a custom element is not a function`);
    }
    callbacks[name] = callback;
  }
  return callbacks;
};

class CustomElementRegistry {
  constructor(key) {
    if (key !== token) illegal();
  }
  define(name, constructor, options = {}) {
    name = String(name);
    if (typeof constructor !== "function" || !isConstructor(constructor)) {
      throw new TypeError("A custom element's constructor must be a constructor");
    }
    if (!validCustomName(name)) throw new DOMException(`"${name}" is not a valid custom element name`, "SyntaxError");
    if (definitions.has(name)) throw new DOMException(`"${name}" is already defined`, "NotSupportedError");
    if (definedNames.has(constructor)) {
      throw new DOMException("This constructor is already defined", "NotSupportedError");
    }
    const extending = options && options.extends !== undefined ? String(options.extends) : undefined;
    if (extending !== undefined && (validCustomName(extending) || classOf(extending) === HTMLUnknownElement)) {
      throw new DOMException(`"${extending}" is no element a custom element extends`, "NotSupportedError");
    }
    if (defining) throw new DOMException("A definition is being read", "NotSupportedError");
    defining = true;
    let definition;
    try {
      const prototype = constructor.prototype;
      if (prototype === null || (typeof prototype !== "object" && typeof prototype !== "function")) {
        throw new TypeError("A custom element's constructor has no prototype");
      }
      const callbacks = callbacksOf(prototype);
      const observed = callbacks.attributeChangedCallback ? constructor.observedAttributes : undefined;
      const observedAttributes = observed === undefined ? [] : [...observed].map(String);
      definition = { name, local: extending === undefined ? name : extending, constructor, callbacks, observedAttributes };
    } finally {
      defining = false;
    }
    definitions.set(name, definition);
    definedNames.set(constructor, name);
    if (definition.local === name) upgradeIn(name);
    const waiting = awaited.get(name);
    if (waiting) {
      awaited.delete(name);
      waiting.resolve(constructor);
    }
  }
  get(name) {
    const definition = definitions.get(String(name));
    return definition && definition.constructor;
  }
  getName(constructor) {
    const name = definedNames.get(constructor);
    return name === undefined ? null : name;
  }
  whenDefined(name) {
    name = String(name);
    if (!validCustomName(name)) {
      return Promise.reject(new DOMException(`"${name}" is not a valid custom element name`, "SyntaxError"));
    }
    if (definitions.has(name)) return Promise.resolve(definitions.get(name).constructor);
    if (!awaited.has(name)) awaited.set(name, Promise.withResolvers());
    return awaited.get(name).promise;
  }
  // upgrade has root and the elements under it built by their classes,
  // in the page's document or not.
  upgrade(root) {
    refOf(root, "The root");
    if (root instanceof Element) upgrade(root);
    for (const element of foundIn(root, "*")) upgrade(element);
  }
}

// isConstructor reports whether f can be called with new.
const isConstructor = (f) => {
  try {
    Reflect.construct(String, [], f);
    return true;
  } catch {
    return false;
  }
};

const customElements = new CustomElementRegistry(token);
