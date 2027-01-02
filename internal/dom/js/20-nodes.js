// ---- nodes
//
// A node of the page's tree is known to scripts by a number light gave
// it: a text node's is negative. wrap gives the one object a script
// ever sees for it.

const REF = bag.REF;
const TAG = Symbol("tag");
const NS = Symbol("namespace");
const token = Symbol("light");
const wrappers = bag.wrappers;
const ELEMENT_NODE = 1, TEXT_NODE = 3, CDATA_NODE = 4, INSTRUCTION_NODE = 7, COMMENT_NODE = 8, DOCUMENT_NODE = 9,
  DOCTYPE_NODE = 10, FRAGMENT_NODE = 11;
const FRAGMENT = "#document-fragment";
const HTML_NS = "http://www.w3.org/1999/xhtml";
const XML_NAMESPACE = "http://www.w3.org/XML/1998/namespace", XMLNS_NAMESPACE = "http://www.w3.org/2000/xmlns/";
// namespaces are those of the elements that are not HTML's, by the name
// light knows each by. An element of another namespace is known by the
// namespace itself, and one of none by "-".
const namespaces = { svg: "http://www.w3.org/2000/svg", math: "http://www.w3.org/1998/Math/MathML" };
const NO_NS = "-";
const namespaceOf = (uri) => Object.keys(namespaces).find((name) => namespaces[name] === uri) || "";
const spaceOf = (uri) => (uri === null || uri === undefined || uri === "" ? NO_NS
  : uri === HTML_NS ? "" : namespaceOf(String(uri)) || String(uri));
// The page's document is a node as any other: pageRef is its number,
// and pageInfo what the page is: its type, whether it was read by XML's
// rules, its address, its encoding and whether it is in quirks mode.
// strangers is whether a script made a document of its own, and
// xmlAbout whether any document is of XML: until then every node is
// the page's, and every name is HTML's.
const PAGE = Symbol("page");
const INFO = Symbol("info");
const pageRef = host("document", "page");
const pageInfo = host("document", "info", pageRef);
let strangers = false;
let xmlAbout = pageInfo[1];
// prefixed is whether a script made an element with a prefix; those a
// document of XML was written with are asked for while one is about.
let prefixed = false;
const inXML = (node) => xmlAbout && host("document", "xml", node[REF]);
// objectOf is the object of the node of a number, of that name.
const objectOf = (ref, tag) => {
  if (tag === FRAGMENT) return new DocumentFragment(token, ref);
  if (tag === "#text") return new Text(token, ref);
  if (tag[0] === "@") return bag("get", Number(tag.slice(1))).node(ref);
  if (tag === "#comment") return new Comment(token, ref);
  if (tag === "#doctype") return new DocumentType(token, ref);
  if (tag === "#cdata-section") return new CDATASection(token, ref);
  if (tag === "#document:xml") return new XMLDocument(token, ref);
  if (tag === "#document:html") return new Document(token, ref);
  if (tag[0] === "?") return new ProcessingInstruction(token, ref, tag.slice(1));
  if (tag[0] === "{") {
    const end = tag.indexOf("}");
    return new Element(token, ref, tag.slice(end + 1), tag.slice(1, end) || NO_NS);
  }
  const colon = tag.indexOf(":");
  if (colon < 0) return new (classOf(tag))(token, ref, tag);
  if (colon === 0) return new HTMLUnknownElement(token, ref, tag.slice(1));
  const namespace = tag.slice(0, colon);
  const local = tag.slice(colon + 1);
  const Class = namespace === "svg" ? svgClassOf(local) : Element;
  return new Class(token, ref, local, namespace);
};

// nodeNamed is the object of the node of a number as light names it: a name
// after a space is that of a node another document has, any other but a
// kin's that of a node of the page (ownerRef).
const nodeNamed = (ref, name) => {
  if (name[0] === " ") return objectOf(ref, name.slice(1));
  const node = objectOf(ref, name);
  if (name[0] !== "@") ownedByThePage(node);
  return node;
};

// takesMarks reports whether light may note on the object of a node what it knows of it. A node that
// the page froze takes none, and what is noted of others is asked of light each time.
const takesMarks = (node) => Object.isExtensible(node);

// The mates of a node are the objects of the nodes in its tree, one out of the page, on each of
// them: a script that holds one holds all, with what it put on them, as in a
// browser. They are as the last sweep found them. An object made since for a
// node of the tree holds them too, but for a text's. A node the page froze
// takes no mark: its mates stand in a table, which the engine sees through more
// seldom.
const MATES = bag.MATES;
const matesOf = (node) => (takesMarks(node) ? node[MATES] : bag.frozenMates.get(node));
const tie = (node, mates) => {
  if (takesMarks(node)) node[MATES] = mates;
  else bag.frozenMates.set(node, mates);
};
const withItsMates = (ref, name) => {
  if (name[0] !== "~") return nodeNamed(ref, name);
  const space = name.indexOf(" ");
  const node = nodeNamed(ref, name.slice(space + 1));
  const kept = wrappers.get(Number(name.slice(1, space)));
  const mate = kept instanceof WeakRef ? kept.deref() : kept;
  if (mate) tie(node, matesOf(mate));
  return node;
};
// movedAgain are the nodes of such trees that a script has moved since: they
// are held as those of the page until the next sweep.
const movedAgain = [];
const moves = (node, ref) => {
  if (matesOf(node) === undefined) return;
  wrappers.set(ref, node);
  movedAgain.push(node);
};

const wrap = (ref) => {
  if (!ref) return null;
  let node = wrappers.get(ref);
  if (node) {
    if (node instanceof WeakRef) {
      const alive = node.deref();
      if (alive) return alive;
    } else {
      return node;
    }
  }
  node = ref < 0 && !bag.mixed ? new Text(token, ref) : withItsMates(ref, host("tag", ref));
  wrappers.set(ref, node);
  if (node instanceof HTMLElement) upgrade(node);
  return node;
};
// madeElement wraps an element light just made, from its number and its name
// as createNamed answers them ("12 span").
const madeElement = (answer) => {
  const space = answer.indexOf(" ");
  const ref = Number(answer.slice(0, space));
  const node = objectOf(ref, answer.slice(space + 1));
  wrappers.set(ref, node);
  return node;
};
const wrapAll = (refs) => nodeList(refs.map(wrap));
// fragmentOf are the nodes markup makes as the children of an element of that name.
const fragmentOf = (markup, ...within) => {
  const nodes = wrapAll(host("fragment", markup, ...within));
  if (mayOpen(markup)) cameOpen(nodes);
  return nodes;
};
// kidsOf are the children of a node now, foundIn the elements under it
// a selector matches: arrays, for light's own code.
const kidsOf = (node) => host("children", node[REF], false).map(wrap);
const foundIn = (node, selector) => host("query", node[PAGE] ? 0 : node[REF], selector, true).map(wrap);
// inPage reports whether node is in a document's own tree, which light
// draws, and not in a shadow tree.
const inPage = (node) => node[REF] !== undefined && host("connected", node[REF]);
const refOf = (node, what = "a node") => {
  if (!(node instanceof Node) || node[REF] === undefined) throw new TypeError(`${what} is not a Node`);
  return node[REF];
};

// byName has the objects of a prototype answer, for a name nothing else
// of them has, with what find finds under it: a form its controls, the
// document its forms and pictures.
const byName = (prototype, find) => {
  let looking = false;
  afterStop(() => { looking = false; });
  const own = (target, name, receiver) => typeof name !== "string" || name in target || looking ||
    !(receiver instanceof Node) || !Object.hasOwn(receiver, REF);
  const found = (receiver, name) => {
    looking = true;
    try {
      return find(receiver, name);
    } finally {
      looking = false;
    }
  };
  Object.setPrototypeOf(prototype, new Proxy(Object.create(Object.getPrototypeOf(prototype)), {
    has(target, name) { return name in target; },
    get(target, name, receiver) {
      if (own(target, name, receiver)) return Reflect.get(target, name, receiver);
      const item = found(receiver, name);
      return item === null ? undefined : item;
    },
  }));
};

// keptBy is the kin whose document keeps a node, for what follows a
// document's tree to be done there: undefined for a node of the page.
const keptBy = (node) => {
  const id = node instanceof Node ? host("keeper", node[REF]) : kin.self;
  return id === kin.self ? undefined : bag("get", id);
};
// mixing has the page tell a node of its kin from what is no node, by
// the interface of the same name where the node was made, and its
// observers hear of what the kin change: done once one of the kin has
// reached into another.
const mixing = () => {
  const ordinary = Function.prototype[Symbol.hasInstance];
  // A window of another document, which is asked nothing, is no node.
  const told = (brand) => ({
    configurable: true,
    value(value) {
      if (ordinary.call(this, value)) return true;
      if (value === null || typeof value !== "object") return false;
      try {
        if (!brand(value)) return false;
        for (let of = Object.getPrototypeOf(value); of; of = Object.getPrototypeOf(of)) {
          const made = Object.getOwnPropertyDescriptor(of, "constructor");
          if (made && typeof made.value === "function" && made.value.name === this.name) return true;
        }
      } catch {
        return false;
      }
      return false;
    },
  });
  Object.defineProperty(Node, Symbol.hasInstance, told((value) => Object.hasOwn(value, REF)));
  Object.defineProperty(Event, Symbol.hasInstance, told((value) => eventStates.has(value)));
  kinWatch();
};
// mixed is told when the page reaches into one of its kin.
const mixed = () => {
  if (bag.mixed) return;
  bag.mixed = true;
  for (const one of bag("all")) one.mixing();
};
// kinWatch has the kin tell their observers of each other's changes
// once one of them has any.
const kinWatch = () => {
  if (!bag.mixed) {
    watching = observing();
    return;
  }
  const all = bag("all");
  const any = all.some((one) => one.observing());
  for (const one of all) one.watch(any);
};
let observing = () => false;
// choiceLeaves is told of an option, or a group of them, about to leave its select (30-html.js).
let choiceLeaves = () => {};
let leavingTogether = new Set();
afterStop(() => { leavingTogether = new Set(); });
// takenTogether has does take nodes out of their parent: options say then what they were before
// the first of them went.
const isOffered = (node) => node instanceof HTMLOptionElement || node instanceof HTMLOptGroupElement;
const takenTogether = (nodes, does) => {
  for (const node of nodes) if (isOffered(node)) choiceLeaves(node);
  const outer = leavingTogether;
  leavingTogether = new Set(nodes);
  try {
    does();
  } finally {
    leavingTogether = outer;
  }
};

// observed tells the mutation observers of a change (60-observers.js),
// and watching is whether there is any to tell.
let observed = () => {};
let watching = false;
// hushed counts the changes under way that tell observers once, of the
// whole, and not node by node.
let hushed = 0;

// movedWithin is set while a node is moved without leaving the page
// (moveBefore), and emptyFrames are the iframes with no document of
// their own just put in it, told they loaded once the whole insertion is
// done, before the script goes on.
let movedWithin = false;
const emptyFrames = [];
afterStop(() => {
  hushed = 0;
  movedWithin = false;
  host("batch", 2);
});
const loadEmptyFrames = () => {
  for (const ref of emptyFrames.splice(0)) {
    const frame = wrap(ref);
    if (frame.isConnected) dispatch(frame, trusted(new Event("load")));
  }
};
const hushing = (run) => {
  hushed++;
  try {
    run();
  } finally {
    hushed--;
  }
  if (hushed) return;
  loadEmptyFrames();
  settleSlots();
};

// ownerRef is the number of the document a node is of, 0 for the page's.
// A page may ask for it at every element it touches. The answer that a
// node is the page's stands until a node leaves the page's document for
// another, and that it is another's until one leaves such a document.
const OWNER = Symbol("owner"), OWNER_AS_OF = Symbol("owner as of");
let leftPage = 1, leftOther = 1;
const ownerLeft = (owner) => {
  if (owner === 0) leftPage++;
  else leftOther++;
};
const ownedByThePage = (node) => {
  node[OWNER] = 0;
  node[OWNER_AS_OF] = leftPage;
};
const ownerRef = (node) => {
  if (bag.mixed) return host("document", "owner", node[REF]);
  if (node[OWNER_AS_OF] !== (node[OWNER] === 0 ? leftPage : leftOther)) {
    const owner = host("document", "owner", node[REF]);
    if (!takesMarks(node)) return owner;
    node[OWNER] = owner;
    node[OWNER_AS_OF] = owner === 0 ? leftPage : leftOther;
  }
  return node[OWNER];
};

// isAbove reports whether node is other or above it. Asked again of the
// same other while no node changed its place, as each observer does of the
// place of one change, it is answered from what lies above other. A node
// that had no number when that was listed, beyond last, is asked of light.
let lineage = { ref: 0, places: -1, refs: null, last: 0 };
const isAbove = (node, other) => {
  const ref = other[REF];
  if (bag.mixed) return host("contains", node[REF], ref);
  if (lineage.ref !== ref || lineage.places !== bag.places) {
    lineage = { ref, places: bag.places, refs: null, last: 0 };
    treeRead();
    return host("contains", node[REF], ref);
  }
  if (lineage.refs === null) {
    const [last, ...refs] = host("above", ref);
    lineage.refs = new Set(refs);
    lineage.last = last;
  }
  if (Math.abs(node[REF]) > lineage.last) return host("contains", node[REF], ref);
  return lineage.refs.has(node[REF]);
};

// parentRef is what light answers of the parent of node, asked again once
// a node changed its place.
const PARENT = Symbol("parent"), PARENT_AS_OF = Symbol("parent as of");
const parentRef = (node) => {
  if (bag.mixed) return host("parent", node[REF]);
  if (node[PARENT_AS_OF] !== bag.places) {
    const parent = host("parent", node[REF]);
    treeRead();
    if (!takesMarks(node)) return parent;
    node[PARENT] = parent;
    node[PARENT_AS_OF] = bag.places;
  }
  return node[PARENT];
};

// nodeCopy is a copy of node, whatever a page's class makes of cloneNode.
const nodeCopy = (node, deep) => {
  if (node instanceof ShadowRoot) throw new DOMException("A shadow root may not be copied.", "NotSupportedError");
  const ref = host("clone", node[REF], deep);
  const copy = clonableShadows ? withShadowsOf(node, ref, deep) : wrap(ref);
  if (openMet) cameOpen([copy]);
  return copy;
};

class Node extends EventTarget {
  constructor(key, ref) {
    super();
    if (key !== token) illegal();
    this[REF] = ref;
  }
  get nodeType() { return ELEMENT_NODE; }
  get nodeName() { return ""; }
  get nodeValue() { return null; }
  set nodeValue(_) { /* an element has none */ }
  get ownerDocument() { return ((strangers || bag.mixed) && wrap(ownerRef(this))) || document; }
  get isConnected() { return inPage(this) || (shadowsMade && inShadowTree(this) && this.getRootNode().isConnected); }
  get parentNode() {
    const parent = parentRef(this);
    return parent === "document" ? document : wrap(parent);
  }
  get parentElement() {
    const parent = this.parentNode;
    return parent instanceof Element ? parent : null;
  }
  get childNodes() { return keptList(this, "childNodes", () => liveList(NodeList, () => kidsOf(this))); }
  get firstChild() { return wrap(host("child", this[REF], 0, false)); }
  get lastChild() { return wrap(host("child", this[REF], -1, false)); }
  get nextSibling() { return wrap(host("sibling", this[REF], 1, false)); }
  get previousSibling() { return wrap(host("sibling", this[REF], -1, false)); }
  get textContent() { return host("text", this[REF]); }
  set textContent(text) {
    const removed = watching ? kidsOf(this) : null;
    const leaving = customEmptying(this);
    emptied(this);
    host("setText", this[REF], text === null || text === undefined ? "" : String(text));
    customLeft(leaving);
    childrenMoved(this);
    if (!watching) return;
    const added = kidsOf(this);
    if (removed.length || added.length) {
      observed({ type: "childList", target: this, removedNodes: removed, addedNodes: added });
    }
  }
  hasChildNodes() { return host("holdsAny", this[REF]); }
  getRootNode(options) {
    if (shadowsMade && dictionary(options).composed) {
      const root = this.getRootNode();
      return root instanceof ShadowRoot ? root.host.getRootNode(options) : root;
    }
    if (!bag.mixed && this[REF] !== undefined && !(this instanceof Document)) {
      const top = host("treeTop", this[REF]);
      return top === "document" ? document : wrap(top);
    }
    let root = this;
    for (let parent = root.parentNode; parent; parent = root.parentNode) root = parent;
    return root;
  }
  contains(other) {
    if (other === null || other === undefined) return false;
    if (this === document) return other === document || inPage(other);
    return other instanceof Node && other[REF] !== undefined && isAbove(this, other);
  }
  appendChild(child) { return insert(this, aNode(child), null); }
  insertBefore(child, before) {
    if (arguments.length < 2) throw new TypeError("insertBefore takes a node and the one it goes before.");
    return insert(this, aNode(child), before === undefined || before === null ? null : aNode(before));
  }
  removeChild(child) {
    if (aNode(child).parentNode !== this) {
      throw new DOMException("The node to be removed is not a child of this node.", "NotFoundError");
    }
    detach(child);
    return child;
  }
  replaceChild(child, old) {
    if (arguments.length < 2) throw new TypeError("replaceChild takes a node and the child it replaces.");
    insertable(this, aNode(child), aNode(old), old);
    let next = old.nextSibling;
    if (next === child) next = child.nextSibling;
    const previousSibling = watching ? old.previousSibling : null;
    const added = child instanceof DocumentFragment ? kidsOf(child) : [child];
    if (child.parentNode && !(child instanceof DocumentFragment)) detach(child);
    const removed = old.parentNode === this ? [old] : [];
    hushing(() => {
      detach(old);
      insert(this, child, next);
    });
    if (watching) {
      observed({
        type: "childList", target: this, addedNodes: added, removedNodes: removed, previousSibling, nextSibling: next,
      });
    }
    return old;
  }
  cloneNode(deep) { return nodeCopy(this, Boolean(deep)); }
  get baseURI() { return (this.ownerDocument || document).baseURI; }
  isSameNode(other) { return this === other; }
  isEqualNode(other) { return other instanceof Node && equalNodes(this, other); }
  compareDocumentPosition(other) {
    if (this === other) return 0;
    if (other instanceof Attr) {
      const from = other.compareDocumentPosition(this);
      return (from & 33) | (from & 2 ? 4 : 0) | (from & 4 ? 2 : 0) | (from & 8 ? 16 : 0) | (from & 16 ? 8 : 0);
    }
    if (!(other instanceof Node) || other[REF] === undefined) return 35;
    return host("compare", this[REF], other[REF]);
  }
  normalize() {
    for (const child of kidsOf(this)) {
      if (!(child instanceof Text)) {
        child.normalize();
        continue;
      }
      const before = child.previousSibling;
      if (child.data === "") detach(child);
      else if (before instanceof Text) {
        const length = before.length;
        retexted(before, before.data, length, 0, child.data);
        textJoined(before, length, child);
        detach(child);
      }
    }
  }
  lookupNamespaceURI(prefix) { return namespaceFrom(this, prefix === "" || prefix === undefined ? null : prefix); }
  lookupPrefix(uri) { return uri === null || uri === undefined || uri === "" ? null : prefixFrom(this, String(uri)); }
  isDefaultNamespace(uri) {
    return namespaceFrom(this, null) === (uri === "" || uri === undefined ? null : uri);
  }
}
const nodeTypes = {
  ELEMENT_NODE, ATTRIBUTE_NODE: 2, TEXT_NODE, CDATA_SECTION_NODE: CDATA_NODE, ENTITY_REFERENCE_NODE: 5, ENTITY_NODE: 6,
  PROCESSING_INSTRUCTION_NODE: INSTRUCTION_NODE, COMMENT_NODE, DOCUMENT_NODE, DOCUMENT_TYPE_NODE: 10,
  DOCUMENT_FRAGMENT_NODE: FRAGMENT_NODE, NOTATION_NODE: 12,
  DOCUMENT_POSITION_DISCONNECTED: 1, DOCUMENT_POSITION_PRECEDING: 2, DOCUMENT_POSITION_FOLLOWING: 4,
  DOCUMENT_POSITION_CONTAINS: 8, DOCUMENT_POSITION_CONTAINED_BY: 16, DOCUMENT_POSITION_IMPLEMENTATION_SPECIFIC: 32,
};

// declaringFrom is the element a namespace is looked up from for a node
// that is none: a document's own, else the one the node is in.
const declaringFrom = (node) => (node instanceof Document ? node.documentElement
  : node instanceof DocumentType || node instanceof DocumentFragment ? null : node.parentElement);
// declaredOn are the attributes of an element that declare a
// namespace: those of the namespace of such declarations, and the
// xmlns HTML's parser leaves without one on an element that is not
// HTML's.
const declaredOn = (element) => attrRows(element).filter((row) => row[2] === XMLNS_NAMESPACE ||
  (element[NS] && row[2] === "" && row[0] === "xmlns"));
// namespaceFrom is the namespace a prefix stands for at a node, the
// default one for null, as the elements from it up declare them.
const namespaceFrom = (node, prefix) => {
  if (!(node instanceof Element)) {
    const from = declaringFrom(node);
    return from ? namespaceFrom(from, prefix) : null;
  }
  if (prefix === "xml") return XML_NAMESPACE;
  if (prefix === "xmlns") return XMLNS_NAMESPACE;
  for (let at = node; at; at = at.parentElement) {
    if (at.namespaceURI !== null && prefixOf(at) === prefix) return at.namespaceURI;
    const declared = declaredOn(at).find((row) => row[4] === (prefix === null ? "xmlns" : prefix) &&
      (row[3] === "") === (prefix === null));
    if (declared) return declared[1] || null;
  }
  return null;
};
// prefixOf is the prefix an element was written with, null for none.
const prefixOf = (element) => ((prefixed || xmlAbout) && host("document", "prefix", element[REF])) || null;
// prefixFrom is a prefix the elements from a node up declare for a
// namespace, null for none.
const prefixFrom = (node, uri) => {
  if (!(node instanceof Element)) {
    const from = declaringFrom(node);
    return from ? prefixFrom(from, uri) : null;
  }
  for (let at = node; at; at = at.parentElement) {
    if (at.namespaceURI === uri && prefixOf(at) !== null) return prefixOf(at);
    const declared = declaredOn(at).find((row) => row[3] === "xmlns" && row[1] === uri);
    if (declared) return declared[4];
  }
  return null;
};
define(Node, nodeTypes);
define(Node.prototype, nodeTypes);

const refuse = (why) => { throw new DOMException(why, "HierarchyRequestError"); };
// admit refuses what a document cannot hold: more than one element,
// more than one doctype, or a doctype after its element. replaced is
// the child the new one takes the place of.
const admit = (parent, child, before, replaced, leaving = []) => {
  const kids = kidsOf(parent).filter((n) => !leaving.includes(n));
  const at = before ? kids.indexOf(before) : kids.length;
  const has = (from, kind) => kids.slice(...from).some((n) => n !== replaced && n instanceof kind);
  const parts = child instanceof DocumentFragment ? kidsOf(child) : [child];
  const elements = parts.filter((n) => n instanceof Element).length;
  if (elements > 1 || parts.some((n) => n instanceof Text)) refuse("A document holds one element, and no text.");
  if (elements && (has([0], Element) || has([at], DocumentType))) {
    refuse("Only one element on document allowed.");
  }
  if (child instanceof DocumentType && (has([0], DocumentType) || has([0, at], Element))) {
    refuse("Only one doctype on document allowed, before its element.");
  }
};
// holdsHostOf reports whether child is, or holds, the host of a shadow tree
// that parent is in: parent would be under itself.
const holdsHostOf = (child, parent) => {
  for (let root = parent.getRootNode(); root instanceof ShadowRoot; root = root.host.getRootNode()) {
    if (child === root.host || isAbove(child, root.host)) return true;
  }
  return false;
};
// insertable refuses a child a parent cannot take before another of
// its children, and gives the two numbers light knows them by and
// whether the child has a parent to leave.
const insertable = (parent, child, before, replaced = null) => {
  if (!(parent instanceof Element || parent instanceof Document || parent instanceof DocumentFragment)) {
    refuse("This node type does not support this method.");
  }
  const into = refOf(parent);
  if (child instanceof Attr) refuse("An attribute is held by its element only.");
  const ref = refOf(child, "the child");
  const [holds, placed] = host("placing", ref, into);
  const round = child === parent || holds || (shadowsMade && holdsHostOf(child, parent));
  if (round) refuse("The new child element contains the parent.");
  if (before !== null && (!(before instanceof Node) || before.parentNode !== parent)) {
    throw new DOMException("The node before which the new node is to be inserted is not a child of this node.",
      "NotFoundError");
  }
  if (child instanceof Document) refuse("Nodes of type '#document' may not be inserted inside nodes of type '" + parent.nodeName + "'.");
  if (parent instanceof Document) admit(parent, child, before, replaced);
  else if (child instanceof DocumentType) refuse("A doctype is held by a document only.");
  return [into, ref, placed];
};
// insert puts child in parent before another of its children, at its
// end for none: a fragment gives its children in its place.
const insert = (parent, child, before, replaced = null) => {
  const keeps = bag.mixed && keptBy(parent);
  if (keeps) return keeps.insert(parent, child, before, replaced);
  const [into, ref, placed] = insertable(parent, child, before, replaced);
  if (before === child && replaced === null) before = child.nextSibling;
  if (child instanceof DocumentFragment) {
    const parts = kidsOf(child);
    if (!parts.length) return child;
    const previousSibling = watching ? (before ? before.previousSibling : parent.lastChild) : null;
    host("batch", 1);
    try {
      hushing(() => { for (const one of parts) insert(parent, one, before); });
    } finally {
      host("batch", 0);
    }
    if (watching) {
      observed({ type: "childList", target: child, addedNodes: [], removedNodes: parts });
      if (!hushed) {
        observed({ type: "childList", target: parent, addedNodes: parts, removedNodes: [], previousSibling, nextSibling: before });
      }
    }
    return child;
  }
  if (placed) detach(child);
  if (!placed) moves(child, ref);
  moves(parent, into);
  const owner = strangers ? ownerRef(child) : 0;
  const leaves = strangers && (parent instanceof Document || owner !== ownerRef(parent));
  const choice = choiceBefore(parent, child);
  const found = host("insert", into, ref, before ? before[REF] : 0, movedWithin, groupMet);
  const entered = found ? found.map(wrap) : [];
  if (leaves) ownerLeft(owner);
  nodeEntered(parent, child);
  if (child instanceof HTMLSourceElement) sourceEntered(parent);
  customEntered([child]);
  if (watching && !hushed) {
    observed({
      type: "childList", target: parent, addedNodes: [child], removedNodes: [],
      previousSibling: child.previousSibling, nextSibling: child.nextSibling,
    });
  }
  for (const frame of entered) if (!(frame instanceof HTMLDetailsElement)) emptyFrames.push(frame[REF]);
  if (!hushed) loadEmptyFrames();
  childrenMoved(parent);
  if (choice) choiceAfter(choice);
  for (const details of entered) if (details instanceof HTMLDetailsElement) joinsGroup(details);
  return child;
};
const detach = (child) => {
  const keeps = bag.mixed && keptBy(child);
  if (keeps) return keeps.detach(child);
  moves(child, child[REF]);
  if (shownDialogs.length > 0) {
    dialogsLeaving(child);
  }
  if (shownAs.size > 0) {
    popoversLeaving(child);
  }
  if (isOffered(child) && !leavingTogether.has(child)) choiceLeaves(child);
  const leaving = customLeaving([child]);
  // Only an observer, a hook and a slot need the parent: light removes a
  // node without one as nothing.
  if (!watching && !treeHooked() && !shadowsMade) {
    host("remove", child[REF]);
    customLeft(leaving);
    return;
  }
  const parent = child.parentNode;
  if (!parent) return;
  const previousSibling = watching ? child.previousSibling : null, nextSibling = watching ? child.nextSibling : null;
  nodeLeaving(child);
  host("remove", child[REF]);
  customLeft(leaving);
  if (watching && !hushed) {
    observed({ type: "childList", target: parent, addedNodes: [], removedNodes: [child], previousSibling, nextSibling });
  }
  childrenMoved(parent);
};
// nodesOf turns what append and its kin take, nodes and strings, into
// one node.
// aNode is what a script gave where a node is taken.
const aNode = (given) => {
  if (!(given instanceof Node)) throw new TypeError("The value given is not a Node.");
  return given;
};
// beside is the nearest sibling of a node, one way, that is not among
// the nodes about to be moved.
const beside = (node, items, next) => {
  let at = next ? node.nextSibling : node.previousSibling;
  while (at && items.includes(at)) at = next ? at.nextSibling : at.previousSibling;
  return at;
};
const putBefore = (node, items) => {
  const parent = node.parentNode;
  if (!parent) return;
  const kept = beside(node, items, false);
  const nodes = nodesOf(items);
  insert(parent, nodes, kept ? kept.nextSibling : parent.firstChild);
};
const putAfter = (node, items) => {
  const parent = node.parentNode;
  if (!parent) return;
  const kept = beside(node, items, true);
  insert(parent, nodesOf(items), kept);
};
const putInPlaceOf = (node, items) => {
  const parent = node.parentNode;
  if (!parent) return;
  const kept = beside(node, items, true);
  const nodes = items.length ? nodesOf(items) : null;
  if (node.parentNode === parent) detach(node);
  if (nodes) insert(parent, nodes, kept);
};
const nodesOf = (items) => {
  if (items.length === 1) return items[0] instanceof Node ? items[0] : document.createTextNode(String(items[0]));
  const fragment = document.createDocumentFragment();
  for (const item of items) fragment.appendChild(item instanceof Node ? item : document.createTextNode(String(item)));
  return fragment;
};

class CharacterData extends Node {
  get data() { return host("text", this[REF]); }
  set data(text) {
    const data = this.data;
    retexted(this, data, 0, data.length, text === null ? "" : String(text));
  }
  get nodeValue() { return this.data; }
  set nodeValue(text) { this.data = text; }
  get textContent() { return this.data; }
  set textContent(text) { this.data = text === null ? "" : text; }
  get length() { return this.data.length; }
  get childNodes() { return keptList(this, "childNodes", () => nodeList([])); }
  get firstChild() { return null; }
  get lastChild() { return null; }
  hasChildNodes() { return false; }
  get nextElementSibling() { return wrap(host("sibling", this[REF], 1, true)); }
  get previousElementSibling() { return wrap(host("sibling", this[REF], -1, true)); }
  appendData(text) {
    if (!arguments.length) throw new TypeError("appendData takes the text to add.");
    const data = this.data;
    retexted(this, data, data.length, 0, String(text));
  }
  substringData(at, count) { return this.data.substr(offsetIn(this, at), count >>> 0); }
  insertData(at, text) { this.replaceData(at, 0, text); }
  deleteData(at, count) { this.replaceData(at, count, ""); }
  replaceData(at, count, text) {
    const data = this.data;
    at = offsetIn(this, at);
    retexted(this, data, at, Math.min(count >>> 0, data.length - at), String(text));
  }
  remove() { detach(this); }
  before(...items) { putBefore(this, items); }
  after(...items) { putAfter(this, items); }
  replaceWith(...items) { putInPlaceOf(this, items); }
}
// retexted puts text in place of count units of a node's data, from
// at.
const retexted = (node, data, at, count, text) => {
  host("setText", node[REF], data.slice(0, at) + text + data.slice(at + count));
  if (watching) observed({ type: "characterData", target: node, oldValue: data });
  textReplaced(node, at, count, text.length);
};
// offsetIn is an offset into a node's text, refused past its end.
const offsetIn = (node, at) => {
  at >>>= 0;
  if (at > node.length) throw new DOMException("The offset is past the end of the text.", "IndexSizeError");
  return at;
};
class Text extends CharacterData {
  constructor(key, ref) {
    if (key === token) {
      super(token, ref);
      return;
    }
    const made = host("createText", key === undefined ? "" : String(key));
    super(token, made);
    wrappers.set(made, this);
  }
  get nodeType() { return TEXT_NODE; }
  get nodeName() { return "#text"; }
  get wholeText() { return this.data; }
  splitText(at) {
    if (!arguments.length) throw new TypeError("splitText takes where to split.");
    const data = this.data;
    at = offsetIn(this, at);
    const rest = (this.ownerDocument || document).createTextNode(data.slice(at));
    const parent = this.parentNode;
    if (parent) {
      insert(parent, rest, this.nextSibling);
      textSplit(this, at, rest, parent);
    }
    retexted(this, data, at, data.length - at, "");
    return rest;
  }
}
class Comment extends CharacterData {
  constructor(key, ref) {
    if (key === token) {
      super(token, ref);
      return;
    }
    const made = host("createComment", key === undefined ? "" : String(key));
    super(token, made);
    wrappers.set(made, this);
  }
  get nodeType() { return COMMENT_NODE; }
  get nodeName() { return "#comment"; }
}
class DocumentType extends Node {
  constructor(key, ref) {
    if (key !== token) illegal();
    super(token, ref);
  }
  get nodeType() { return DOCTYPE_NODE; }
  get name() { return host("text", this[REF]); }
  get nodeName() { return this.name; }
  get publicId() { return host("attr", this[REF], "public") || ""; }
  get systemId() { return host("attr", this[REF], "system") || ""; }
  get textContent() { return null; }
  set textContent(_) {}
  get childNodes() { return keptList(this, "childNodes", () => nodeList([])); }
  before(...items) { putBefore(this, items); }
  after(...items) { putAfter(this, items); }
  replaceWith(...items) { putInPlaceOf(this, items); }
  get firstChild() { return null; }
  get lastChild() { return null; }
  hasChildNodes() { return false; }
  remove() { detach(this); }
}

class DocumentFragment extends Node {
  constructor(key, ref) {
    if (key === token) {
      super(token, ref);
      return;
    }
    const made = host("create", FRAGMENT);
    super(token, made);
    wrappers.set(made, this);
  }
  get nodeType() { return FRAGMENT_NODE; }
  get nodeName() { return FRAGMENT; }
  get parentNode() { return null; }
  get isConnected() { return false; }
  getElementById(id) {
    id = String(id);
    return (id !== "" && foundIn(this, "[id]").find((node) => ownAttr(node, "id") === id)) || null;
  }
}

// parentMixin is what elements, fragments and the document share.
const parentMixin = {
  children: {
    get() {
      return keptList(this, "children", () => liveList(HTMLCollection, () => host("children", this[REF], true).map(wrap)));
    },
  },
  firstElementChild: { get() { return wrap(host("child", this[REF], 0, true)); } },
  lastElementChild: { get() { return wrap(host("child", this[REF], -1, true)); } },
  childElementCount: { get() { return host("elementCount", this[REF]); } },
};
const parentMethods = {
  append(...items) { if (items.length) insert(this, nodesOf(items), null); },
  prepend(...items) { if (items.length) insert(this, nodesOf(items), this.firstChild); },
  replaceChildren(...items) {
    const nodes = items.length ? nodesOf(items) : null;
    const removed = kidsOf(this);
    // A document is asked what it may hold as if it were empty.
    if (nodes && this instanceof Document) admit(this, nodes, null, null, removed);
    else if (nodes) insertable(this, nodes, null);
    const added = nodes instanceof DocumentFragment ? kidsOf(nodes) : nodes ? [nodes] : [];
    if (nodes && nodes.parentNode && nodes.parentNode !== this && !(nodes instanceof DocumentFragment)) detach(nodes);
    hushing(() => {
      takenTogether(removed, () => {
        for (const child of removed) if (child.parentNode === this) detach(child);
      });
      if (nodes) insert(this, nodes, null);
    });
    if (watching && (added.length || removed.length)) {
      observed({ type: "childList", target: this, addedNodes: added, removedNodes: removed });
    }
  },
  // moveBefore moves a node of the same tree to another place in it.
  moveBefore(node, before) {
    if (arguments.length < 2) throw new TypeError("moveBefore takes a node and the child to put it before.");
    aNode(node);
    if (before !== null) aNode(before);
    if (this.getRootNode() !== node.getRootNode()) refuse("A node is moved within its own tree only.");
    if (node.contains(this)) refuse("The node to move holds the place it would go to.");
    if (before !== null && before.parentNode !== this) {
      throw new DOMException("The node to move before is not a child of this node.", "NotFoundError");
    }
    if (!(node instanceof Element || node instanceof CharacterData)) refuse("Only an element or text is moved.");
    if (this instanceof Document) admit(this, node, before, node.parentNode === this ? node : null);
    if (before === node) before = node.nextSibling;
    host("batch", 1);
    movedWithin = true;
    try {
      insert(this, node, before);
    } finally {
      movedWithin = false;
      host("batch", -1);
    }
  },
  querySelector(selector) { return wrap(host("query", this[REF], String(selector), false)); },
  querySelectorAll(selector) { return wrapAll(host("query", this[REF], String(selector), true)); },
};
accessors(DocumentFragment.prototype, parentMixin);
define(DocumentFragment.prototype, parentMethods);

// ---- tokens, styles, data

const kebab = (name) => (name.startsWith("--") ? name
  : name.replace(/^(webkit|moz|ms|o)(?=[A-Z])/, "-$1").replace(/[A-Z]/g, (c) => "-" + c.toLowerCase()));
const declarations = (text) => {
  const out = new Map();
  let depth = 0, quote = "", start = 0;
  const take = (end) => {
    const part = text.slice(start, end);
    const colon = part.indexOf(":");
    if (colon > 0) {
      const name = part.slice(0, colon).trim();
      const value = part.slice(colon + 1).trim();
      if (name && value) out.set(name.startsWith("--") ? name : name.toLowerCase(), value);
    }
    start = end + 1;
  };
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quote) { if (c === quote) quote = ""; continue; }
    if (c === '"' || c === "'") quote = c;
    else if (c === "(") depth++;
    else if (c === ")") depth--;
    else if (c === ";" && depth === 0) take(i);
  }
  take(text.length);
  return out;
};
// declared is how a style reads the value for the property: null when
// the property does not take it, else the value serialized and the
// longhands it sets, each a name and its value. A custom property keeps
// any value, as written. A style keeps the value as written, so the
// cascade computes from every digit of it.
const declared = (property, value) => {
  if (property.startsWith("--")) {
    const written = value.trim();
    return [written, [[property, written]]];
  }
  return host("declare", property, value);
};
// longhandsOf are the longhands a shorthand sets, null for a longhand.
const shorthandLonghands = new Map();
const longhandsOf = (property) => {
  if (property.startsWith("--")) return null;
  if (!shorthandLonghands.has(property)) shorthandLonghands.set(property, host("longhandsOf", property));
  return shorthandLonghands.get(property);
};
// closed is a value with the parentheses, brackets and quotes it leaves
// open closed at its end, as the CSS parser closes them where the value
// ends: set alone, `calc(1px + 2px` is `calc(1px + 2px)`; written in the
// style attribute as it came, the `;` after it would fall inside.
const closed = (value) => {
  const open = [];
  let quote = "";
  for (let i = 0; i < value.length; i++) {
    const c = value[i];
    if (quote) {
      if (c === "\\") i++;
      else if (c === quote) quote = "";
      continue;
    }
    if (c === '"' || c === "'") quote = c;
    else if (c === "(" || c === "[") open.push(c === "(" ? ")" : "]");
    else if ((c === ")" || c === "]") && open.length && open[open.length - 1] === c) open.pop();
  }
  return value + quote + open.reverse().join("");
};
const unmarked = (value) => value.replace(/\s*!important$/, "");
const marked = (value) => /!important$/.test(value);
// covered are the longhands a declaration of the property sets.
const covered = (property) => longhandsOf(property) || [property];
// holder is the declaration of a style that sets the property: its own,
// or else the last shorthand that sets it; a style that holds
// descriptors has only its own.
const holder = (style, property) => {
  if (style.map.has(property)) return property;
  if (!style.checked) return undefined;
  const names = Array.from(style.map.keys()).reverse();
  return names.find((name) => (longhandsOf(name) || []).includes(property));
};
// longhandValue is the value the shorthand's declaration in the map
// gives the longhand.
const longhandValue = (map, shorthand, longhand) => {
  const declaration = declared(shorthand, unmarked(map.get(shorthand)));
  if (declaration === null) return "";
  const pair = declaration[1].find(([name]) => name === longhand);
  return pair === undefined ? "" : pair[1];
};
// composed is a shorthand the style does not declare itself, written
// from the longhands it sets one by one, or through other shorthands;
// "" when one is missing, when they differ in priority, or they make no
// shorthand.
const composed = (style, shorthand) => {
  const longhands = longhandsOf(shorthand);
  const values = longhands.map((longhand) => styleMethods.getPropertyValue(style, longhand));
  if (values.some((value) => value === "")) return "";
  const priorities = new Set(longhands.map((longhand) => styleMethods.getPropertyPriority(style, longhand)));
  if (priorities.size > 1) return "";

  return host("shorthandOf", shorthand, values);
};
// split stands each shorthand of the map, but the property itself, that
// sets one of the longhands as the longhands it sets, in its place.
const split = (map, property, longhands) => {
  const entries = Array.from(map);
  map.clear();
  for (const [name, value] of entries) {
    const sets = longhandsOf(name) || [];
    const overlaps = name !== property && sets.some((longhand) => longhands.includes(longhand));
    if (!overlaps) {
      map.set(name, value);
      continue;
    }
    const mark = marked(value) ? " !important" : "";
    const declaration = declared(name, unmarked(value));
    const pairs = declaration === null ? [] : declaration[1];
    for (const [longhand, part] of pairs) map.set(longhand, part + mark);
  }
};
// declaredNames are the properties a style sets: a shorthand's
// longhands, each property once.
const declaredNames = (style) => {
  const names = new Set();
  for (const name of style.map.keys()) {
    const sets = style.checked ? covered(name) : [name];
    for (const longhand of sets) names.add(longhand);
  }
  return Array.from(names);
};
// styleProperty is the property an attribute of a style names: itself
// when dashed, else its camel case undone, webkit's prefix the one that
// may start in lower case.
const styleProperty = (name) => {
  if (name.includes("-")) return name;
  const dashed = name.replace(/[A-Z]/g, (c) => "-" + c.toLowerCase());
  return /^webkit[A-Z]/.test(name) ? "-" + dashed : dashed;
};
// styleHas reports a style holding the attribute: the interface's own
// names, and a property the browser supports.
const styleNames = ["cssText", "cssFloat", "length", "parentRule"];
const styleAttributes = new Map();
const styleHas = (target, name) => {
  if (typeof name !== "string") return Reflect.has(target, name);
  if (Reflect.has(target, name) || name in styleMethods || styleNames.includes(name)) return true;
  if (/^\d+$/.test(name)) return true;
  if (name.startsWith("--")) return false;
  if (!styleAttributes.has(name)) {
    const supported = host("supports", styleProperty(name), "inherit");
    styleAttributes.set(name, supported);
  }
  return styleAttributes.get(name);
};
// cssTextOf is a style's declarations as the CSSOM serializes them, each
// value as it reads, those its property does not take left out.
const cssTextOf = (style) => {
  const parts = [];
  for (const [name, value] of style.map) {
    const mark = marked(value) ? " !important" : "";
    const declaration = style.checked ? declared(name, unmarked(value)) : [unmarked(value)];
    if (declaration === null) continue;
    parts.push(`${name}: ${declaration[0]}${mark};`);
  }

  return parts.join(" ");
};
const styleMethods = {
  getPropertyValue(style, name) {
    const property = kebab(String(name));
    const by = holder(style, property);
    if (by !== property && style.checked && longhandsOf(property) !== null) return composed(style, property);
    if (by === undefined) return "";
    if (by !== property) return longhandValue(style.map, by, property);

    const written = unmarked(style.map.get(by));
    if (!style.checked) return written;
    const declaration = declared(property, written);
    return declaration === null ? written : declaration[0];
  },
  getPropertyPriority(style, name) {
    const by = holder(style, kebab(String(name)));
    return by !== undefined && marked(style.map.get(by)) ? "important" : "";
  },
  setProperty(style, name, value, priority = "") {
    const text = value === null ? "" : String(value);
    if (text === "") return styleMethods.removeProperty(style, name);
    const property = kebab(String(name));
    const important = priority === null ? "" : String(priority).toLowerCase();
    if (important !== "" && important !== "important") return undefined;
    const mark = important ? " !important" : "";
    if (!style.checked) {
      style.map.set(property, text + mark);
      style.write();
      return undefined;
    }
    const declaration = declared(property, text);
    if (declaration === null) return undefined;
    const longhands = covered(property);
    split(style.map, property, longhands);
    for (const longhand of longhands) {
      if (longhand !== property) style.map.delete(longhand);
    }
    style.map.set(property, closed(text.trim()) + mark);
    style.write();
    return undefined;
  },
  removeProperty(style, name) {
    const property = kebab(String(name));
    const old = styleMethods.getPropertyValue(style, property);
    const longhands = style.checked ? covered(property) : [property];
    if (![property, ...longhands].some((one) => holder(style, one) !== undefined)) return old;
    if (style.checked) split(style.map, property, longhands);
    style.map.delete(property);
    for (const longhand of longhands) style.map.delete(longhand);
    style.write();
    return old;
  },
  item(style, i) { return declaredNames(style)[i] || ""; },
};
// scriptedValues are, by element, the declarations a script's typed OM set
// past their property's range, which ember keeps beside the attribute's
// text (decision 0309 of ember): a corner radius below zero reads back as
// set. Each is given again after light writes the attribute, and forgotten
// when its text goes, or when a script writes the attribute itself.
const scriptedValues = new WeakMap();
const rewritingStyle = new WeakSet();
const scriptValue = (element, name, text) => {
  host("scriptValue", element[REF], name, text);
  let kept = scriptedValues.get(element);
  if (!kept) {
    kept = new Map();
    scriptedValues.set(element, kept);
  }
  kept.set(name, text);
};
// styleWritten follows a write of the style attribute with text: light's
// own rewrite gives the scripted declarations still in the text again, a
// script's write forgets them, as a browser reading the text would.
const styleWritten = (element, text) => {
  const kept = scriptedValues.get(element);
  if (!kept) return;
  if (!rewritingStyle.has(element)) {
    scriptedValues.delete(element);
    return;
  }
  const written = declarations(text);
  for (const [name, value] of kept) {
    if (unmarked(written.get(name) || "") === value) host("scriptValue", element[REF], name, value);
    else kept.delete(name);
  }
};
// styleOf is an element's style attribute as scripts write it:
// el.style.color, el.style.setProperty(…), el.style.cssText.
const styles = new WeakMap();
const styleOf = (element) => {
  let proxy = styles.get(element);
  if (proxy) return proxy;
  const style = {
    get map() { return declarations(ownAttr(element, "style") || ""); },
    write: null,
  };
  const view = (read) => {
    const map = style.map;
    return read({
      map,
      checked: true,
      write() {
        const text = Array.from(map, ([name, value]) => `${name}: ${value};`).join(" ");
        rewritingStyle.add(element);
        element.setAttribute("style", text);
        rewritingStyle.delete(element);
      },
    });
  };
  proxy = new Proxy({}, {
    get(_, name) {
      if (name === Symbol.iterator) return () => view((s) => declaredNames(s)).values();
      if (typeof name !== "string") return undefined;
      if (name === "cssText") return view(cssTextOf);
      if (name === "length") return view((s) => declaredNames(s).length);
      if (name === "parentRule") return null;
      if (/^\d+$/.test(name)) return view((s) => styleMethods.item(s, Number(name)));
      if (name in styleMethods) return (...args) => view((s) => styleMethods[name](s, ...args));
      if (name === "cssFloat") name = "float";
      return view((s) => styleMethods.getPropertyValue(s, name));
    },
    set(_, name, value) {
      if (typeof name !== "string") return true;
      if (name === "cssText") {
        element.setAttribute("style", value === null ? "" : String(value));
        return true;
      }
      if (name === "cssFloat") name = "float";
      view((s) => styleMethods.setProperty(s, name, value));
      return true;
    },
    has: styleHas,
    ownKeys() { return view((s) => declaredNames(s)); },
    getOwnPropertyDescriptor(_, name) {
      return { value: view((s) => styleMethods.getPropertyValue(s, name)), enumerable: true, configurable: true, writable: true };
    },
  });
  styles.set(element, proxy);
  return proxy;
};

const dataName = (name) => "data-" + name.replace(/[A-Z]/g, (c) => "-" + c.toLowerCase());
const datasets = new WeakMap();
const datasetOf = (element) => {
  let proxy = datasets.get(element);
  if (proxy) return proxy;
  const names = () => element.getAttributeNames().filter((n) => n.startsWith("data-"))
    .map((n) => n.slice(5).replace(/-([a-z])/g, (_, c) => c.toUpperCase()));
  proxy = new Proxy({}, {
    get(_, name) {
      if (typeof name !== "string") return undefined;
      const value = element.getAttribute(dataName(name));
      return value === null ? undefined : value;
    },
    set(_, name, value) { element.setAttribute(dataName(String(name)), String(value)); return true; },
    has(_, name) { return typeof name === "string" && element.hasAttribute(dataName(name)); },
    deleteProperty(_, name) { element.removeAttribute(dataName(String(name))); return true; },
    ownKeys: names,
    getOwnPropertyDescriptor(_, name) {
      const value = element.getAttribute(dataName(String(name)));
      return value === null ? undefined : { value, enumerable: true, configurable: true, writable: true };
    },
  });
  datasets.set(element, proxy);
  return proxy;
};

// ---- elements

// writeMarkup puts what markup says in node, an element or a shadow root, in
// the place of what it holds, with the shadow roots it declares when declares
// says so. A template holds it in its content.
const writeMarkup = (node, markup, { declares = false } = {}) => {
  const holder = node instanceof HTMLTemplateElement ? node.content : node;
  const removed = watching ? kidsOf(holder) : [];
  const leaving = customEmptying(holder);
  emptied(holder);
  host("setHTML", node[REF], markup);
  if (declares) declareShadows(holder);
  customWrittenIn(holder);
  childrenMoved(holder);
  if (mayOpen(markup)) cameOpen(kidsOf(holder));
  if (watching) tellWritten(holder, removed);
  customLeft(leaving);
};
// tellWritten tells the observers of what was written in holder, in the place
// of removed. It comes before the elements that left hear of it, for their
// callbacks may write there too.
const tellWritten = (holder, removed) => {
  const added = kidsOf(holder);
  if (removed.length === 0 && added.length === 0) return;
  observed({ type: "childList", target: holder, removedNodes: removed, addedNodes: added });
};
// besideTheRoot is the error of markup put where only a root may stand, or
// beside an element that is in nothing.
const besideTheRoot = () => new DOMException("The element has no parent that takes markup.", "NoModificationAllowedError");

// isClear reports whether nothing of an element is seen for its opacity.
const isClear = (element) => Number(computedStyle(element).opacity) === 0;

class Element extends Node {
  constructor(key, ref, tag, namespace = "") {
    super(key, ref);
    this[TAG] = tag;
    this[NS] = namespace;
  }
  get nodeType() { return ELEMENT_NODE; }
  get localName() { return this[TAG]; }
  get tagName() {
    const prefix = prefixOf(this);
    const name = prefix ? prefix + ":" + this[TAG] : this[TAG];
    return this[NS] || inXML(this) ? name : name.replace(/[a-z]+/g, (run) => run.toUpperCase());
  }
  get nodeName() { return this.tagName; }
  get namespaceURI() {
    const space = this[NS];
    return space === "" ? HTML_NS : space === NO_NS ? null : namespaces[space] || space;
  }
  get prefix() { return prefixOf(this); }

  // _named is an attribute's name as this element keeps it: in lower
  // case in HTML, as it is written elsewhere (viewBox) and in a
  // document of XML.
  _named(name) { return this[NS] || inXML(this) ? String(name) : asciiLower(String(name)); }
  getAttribute(name) { return host("attr", this[REF], this._named(name)); }
  hasAttribute(name) { return this.getAttribute(name) !== null; }
  hasAttributes() { return host("attrs", this[REF]).length > 0; }
  getAttributeNames() { return host("attrs", this[REF]).map((a) => a[0]); }
  setAttribute(name, value) {
    name = this._named(name);
    if (!/^[^\t\n\f\r \0/=>]+$/.test(name)) invalid("attribute name", name);
    const watched = observes(this, name);
    const oldValue = watching || watched ? this.getAttribute(name) : null;
    const wasOpen = isOpen(this);
    const handles = name.startsWith("on");
    const handled = handles && this.hasAttribute(name);
    host("setAttr", this[REF], name, String(value));
    if (name === "style") styleWritten(this, String(value));
    if (watched) attributeChanged(this, name, oldValue, String(value));
    if (handles) forgetHandler(this, name.slice(2), handled);
    if (name === "nonce") forgetNonce(this);
    if (watching) observed({ type: "attributes", target: this, attributeName: name, oldValue });
    if (name === "popover") {
      popoverAttributeChanged(this);
    }
    if (name === "src" && this instanceof HTMLMediaElement) mediaNamed(this);
    if (name === "loading" && this instanceof HTMLMediaElement && this.loading !== "lazy") mediaIsNear(this);
    openTurned(this, name, wasOpen);
    slotAttributeChanged(this, name);
  }
  toggleAttribute(name, force) {
    if (!/^[^\t\n\f\r \0/=>]+$/.test(name)) invalid("attribute name", name);
    const has = this.hasAttribute(name);
    const on = force === undefined ? !has : Boolean(force);
    if (on && !has) this.setAttribute(name, "");
    if (!on && has) this.removeAttribute(name);
    return on;
  }

  get id() { return ownAttr(this, "id") || ""; }
  set id(value) { this.setAttribute("id", value); }
  get className() { return ownAttr(this, "class") || ""; }
  set className(value) { this.setAttribute("class", value); }

  get innerHTML() { return host("html", this[REF], false); }
  set innerHTML(markup) { writeMarkup(this, markup === null ? "" : String(markup)); }
  setHTMLUnsafe(markup) { writeMarkup(this, String(markup), { declares: true }); }
  getHTML() { return this.innerHTML; }
  get outerHTML() { return host("html", this[REF], true); }
  set outerHTML(markup) {
    const parent = this.parentNode;
    if (!parent) return;
    if (parent instanceof Document) throw besideTheRoot();
    const next = this.nextSibling;
    const within = parent instanceof Element ? parent : null;
    const nodes = fragmentOf(String(markup), within ? within.localName : "div", within ? within[REF] : 0);
    detach(this);
    for (const node of nodes) insert(parent, node, next);
  }
  insertAdjacentElement(where, element) {
    switch (String(where).toLowerCase()) {
      case "beforebegin": if (this.parentNode) insert(this.parentNode, element, this); break;
      case "afterbegin": insert(this, element, this.firstChild); break;
      case "beforeend": insert(this, element, null); break;
      case "afterend": if (this.parentNode) insert(this.parentNode, element, this.nextSibling); break;
      default: throw new DOMException(`The value provided ('${where}') is not one of 'beforeBegin', 'afterBegin', 'beforeEnd', or 'afterEnd'.`, "SyntaxError");
    }
    return element;
  }
  insertAdjacentHTML(where, markup) {
    const inside = /^(afterbegin|beforeend)$/i.test(where);
    const within = inside ? this : this.parentNode;
    if (/^(beforebegin|afterend)$/i.test(where) && (!within || within instanceof Document)) throw besideTheRoot();
    const fragment = document.createDocumentFragment();
    const parses = within instanceof Element && within.localName !== "html";
    const made = parses ? fragmentOf(String(markup), within.localName, within[REF]) : fragmentOf(String(markup), "body");
    for (const node of made) fragment.appendChild(node);
    this.insertAdjacentElement(where, fragment);
  }
  insertAdjacentText(where, text) { this.insertAdjacentElement(where, document.createTextNode(String(text))); }

  get nextElementSibling() { return wrap(host("sibling", this[REF], 1, true)); }
  get previousElementSibling() { return wrap(host("sibling", this[REF], -1, true)); }
  remove() { detach(this); }
  before(...items) { putBefore(this, items); }
  after(...items) { putAfter(this, items); }
  replaceWith(...items) { putInPlaceOf(this, items); }
  matches(selector) { return host("matches", this[REF], String(selector)); }
  webkitMatchesSelector(selector) { return this.matches(selector); }
  closest(selector) { return wrap(host("closest", this[REF], String(selector))); }
  getElementsByTagName(tag) { return tagged(this, tag); }
  getElementsByTagNameNS(uri, tag) { return tagged(this, tag, uri === "*" ? "*" : spaceOf(uri)); }
  getElementsByClassName(names) {
    return classed(this, names);
  }

  getBoundingClientRect() { return new DOMRect(...host("box", this[REF])); }
  getClientRects() {
    const boxes = host("boxes", this[REF]);
    const rects = boxes.map((box) => new DOMRect(...box));

    return rectList(rects);
  }
  checkVisibility(options) {
    const asked = dictionary(options);
    const byOpacity = Boolean(asked.checkOpacity) || Boolean(asked.opacityProperty);
    const byVisibility = Boolean(asked.checkVisibilityCSS) || Boolean(asked.visibilityProperty);

    if (!this.isConnected || !host("laid", this[REF])) return false;
    if (computedStyle(this).display === "contents") return false;
    if (byVisibility && computedStyle(this).visibility !== "visible") return false;
    if (byOpacity && isClear(this)) return false;

    for (let above = this.parentElement; above; above = above.parentElement) {
      if (computedStyle(above).contentVisibility === "hidden") return false;
      if (byOpacity && isClear(above)) return false;
    }

    return true;
  }
  get clientWidth() { return this === viewRoot() ? window.innerWidth : clientPart(this, 2); }
  get clientHeight() { return this === viewRoot() ? window.innerHeight : clientPart(this, 3); }
  get clientLeft() { return clientPart(this, 0); }
  get clientTop() { return clientPart(this, 1); }
  get scrollWidth() { return this === viewRoot() ? Math.round(host("viewExtent")[0]) : clientPart(this, 4); }
  get scrollHeight() { return this === viewRoot() ? Math.round(host("viewExtent")[1]) : clientPart(this, 5); }
  get scrollTop() { return scrolledBy(this)[1]; }
  set scrollTop(y) { this.scrollTo(this.scrollLeft, y); }
  get scrollLeft() { return scrolledBy(this)[0]; }
  set scrollLeft(x) { this.scrollTo(x, this.scrollTop); }
  scrollIntoView() { host("reveal", this[REF]); }
  scrollIntoViewIfNeeded() { host("reveal", this[REF]); }
  scrollTo(...args) {
    if (this === viewRoot()) {
      window.scrollTo(...args);
      return;
    }
    if (this === document.documentElement) return;
    const [x, y] = scrollOffset(args, this.scrollLeft, this.scrollTop);
    host("scrollTo", this[REF], x, y);
  }
  scroll(...args) { this.scrollTo(...args); }
  scrollBy(...args) {
    if (this === viewRoot()) {
      window.scrollBy(...args);
      return;
    }
    if (this === document.documentElement) return;
    const [x, y] = scrollOffset(args, 0, 0);
    host("scrollBy", this[REF], x, y);
  }
  attachShadow(init) { return attachShadow(this, init); }
  get shadowRoot() { return shadowOf(this); }
  animate(keyframes, options) { return animateElement(this, keyframes, options); }
  getAnimations() { return animationsOf(this); }
  setPointerCapture(pointerId) {
    heldPointer(arguments);
    if (!this.isConnected) throw new DOMException("The element is not in the page.", "InvalidStateError");
    host("setCapture", this[REF]);
  }
  releasePointerCapture(pointerId) {
    heldPointer(arguments);
    host("releaseCapture", this[REF]);
  }
  hasPointerCapture(pointerId) {
    return isMouse(arguments) && host("hasCapture", this[REF]);
  }
  requestFullscreen() { return Promise.reject(new TypeError("light has no fullscreen")); }
}
// isMouse is whether a method of a pointer's capture is asked of the
// mouse, the one pointer there is.
const isMouse = (args) => {
  if (!args.length) throw new TypeError("A pointer is named by its pointerId.");
  return (args[0] | 0) === 1;
};
const heldPointer = (args) => {
  if (!isMouse(args)) throw new DOMException("No active pointer has this pointerId.", "NotFoundError");
};
// viewRoot is the element that answers for the window's view, its size and
// its scroll: the body in quirks mode, where the html element scrolls
// nothing.
const viewRoot = () => (pageInfo[4] ? document.body : document.documentElement);
const scrolledBy = (element) => {
  if (element === viewRoot()) return [window.scrollX, window.scrollY];
  if (element === document.documentElement) return [0, 0];
  return host("scrolled", element[REF]);
};
const scrolls = (element) => element === document.documentElement || element === document.body;
// scrollOffset is where a script's scrollTo or scrollBy arguments
// take an element, as two numbers or a ScrollToOptions: what they leave
// out stays at left and top, what is not a finite number is 0.
const scrollOffset = (args, left, top) => {
  const finite = (value) => {
    const number = Number(value);
    return Number.isFinite(number) ? number : 0;
  };
  const [first, second] = args;
  if (args.length >= 2) return [finite(first), finite(second)];

  const options = first ?? {};
  const x = options.left === undefined ? left : finite(options.left);
  const y = options.top === undefined ? top : finite(options.top);

  return [x, y];
};
// clientPart is one of an element's left border, top border, client
// width and height and scrolling width and height, in whole px, as
// CSSOM View's client and scroll attributes read them.
const clientPart = (element, at) => Math.round(host("clientBox", element[REF])[at]);
// tagged are the elements under a node of a name, as it is written in
// a document of XML and in lower case for HTML's, or of a local name
// in a namespace.
const tagged = (root, name, space = null) => {
  name = String(name);
  return liveList(HTMLCollection, () => host("document", "tagged", root[REF], name, space).map(wrap));
};
// classed are the elements under root of every class of a list of
// them.
const classed = (root, names) => {
  const classes = String(names).split(/[\t\n\f\r ]+/).filter(Boolean);
  if (!classes.length) return liveList(HTMLCollection, () => []);
  const selector = classes.map((c) => "." + CSS.escape(c)).join("");
  return liveList(HTMLCollection, () => foundIn(root, selector));
};
accessors(Element.prototype, parentMixin);
define(Element.prototype, parentMethods);
