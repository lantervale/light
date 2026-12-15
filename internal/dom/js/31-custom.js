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
// awaited are the promises whenDefined gave for names not defined yet,
// with what settles each.
const awaited = new Map();
// CUSTOM is an element's state once its class built it, "custom", or
// failed to, "failed": it is built once.
const CUSTOM = Symbol("custom");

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
const ofThePage = (node) => !(strangers || bag.mixed) || host("document", "owner", node[REF]) === pageRef;

// build has element built by the class of definition, and gives what its
// constructor made of it.
const build = (definition, element) => {
  const entry = { element, taken: false };
  building.push(entry);
  element[CUSTOM] = "failed";
  try {
    const made = new definition.constructor();
    made[CUSTOM] = "custom";
    return made;
  } finally {
    building.pop();
  }
};

// upgrade has element built by its class, unless it was built, or tried.
const upgrade = (element) => {
  const definition = element[CUSTOM] ? undefined : definitionOf(element[TAG], element[NS]);
  if (definition) builtQuietly(definition, element);
};

// upgradeIn has the elements of name in the page's document built by the
// class just defined for it, in tree order.
const upgradeIn = (name) => {
  for (const ref of host("query", 0, CSS.escape(name), true)) upgrade(wrap(ref));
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
    return made;
  }
  if (entry.taken) throw new TypeError("This custom element was already built");
  entry.taken = true;
  Object.setPrototypeOf(entry.element, target.prototype);
  return entry.element;
};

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
