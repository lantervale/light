// ---- a details that opens or closes, those of one name, and what ember writes by itself

// pendingOpens are the toggle events of details not told yet, and openMet whether the page ever
// had one open: until then a copy of a node has none to look for.
const pendingOpens = new WeakMap();
let openMet = false;
const isOpen = (element) => element instanceof HTMLDetailsElement && host("attr", element[REF], "open") !== null;
// detailsOpenedBy is the details that a press on node opens and closes, null for none: the one it
// is the first summary of.
const detailsOpenedBy = (node) => {
  if (!(node instanceof HTMLElement) || node[TAG] !== "summary") return null;
  const details = node.parentElement;
  if (!(details instanceof HTMLDetailsElement)) return null;
  return kidsOf(details).find((kid) => kid instanceof HTMLElement && kid[TAG] === "summary") === node ? details : null;
};

// openTold has a details that was open or not, and is no longer as it was, get its toggle.
const openTold = (element, wasOpen) => {
  const open = isOpen(element);
  if (open === wasOpen) return;
  openMet = openMet || open;
  toggled(element, wasOpen ? "open" : "closed", open ? "open" : "closed", pendingOpens);
};

// Of the details of one name in a tree one at most is open. groupMet is whether the page ever
// had an open one with a name: until then a node put in a tree has none to look for.
let groupMet = false;
const groupName = (details) => host("attr", details[REF], "name") || "";
const openInside = (node) => {
  if (node instanceof CharacterData) return [];
  const inside = foundIn(node, "details[open]");
  return isOpen(node) ? [node, ...inside] : inside;
};
// openMates are the other open details of the name of element, in its tree.
const openMates = (element) => {
  const name = groupName(element);
  if (!name) return [];
  groupMet = true;
  return openInside(element.getRootNode()).filter((other) => other !== element && groupName(other) === name);
};
const shut = (details) => dropAttr(details, attrRow(details, "", "open"));
// joinsGroup closes a details that came into a tree, or took a name, where another is open.
const joinsGroup = (details) => {
  if (openMates(details).length) shut(details);
};

// openTurned follows an attribute of an element, whoever wrote it: a details that opened closes
// the other of its name, and one that is open and takes a name may close.
const openTurned = (element, name, wasOpen) => {
  if (name !== "open" && name !== "name") return;
  openTold(element, wasOpen);
  if (!isOpen(element)) return;
  if (name === "name") joinsGroup(element);
  else if (!wasOpen) openMates(element).forEach(shut);
};
// cameOpen tells of each details among nodes, and under them, that came into being open, as
// markup writes it or a copy has it. Of one name the first stays open, and the others close
// before any observer could hear of it.
const cameOpen = (nodes) => {
  const names = new Set();
  const first = [];
  for (const details of [...nodes].flatMap(openInside)) {
    openTold(details, false);
    const name = groupName(details);
    if (names.has(name)) {
      host("attribute", details[REF], "remove", "", "open");
      openTold(details, true);
    } else if (name) {
      names.add(name);
      first.push(details);
    }
  }
  first.forEach(joinsGroup);
};
// enteredOpen has each open details in a node just put in a tree join its group there.
const enteredOpen = (node) => {
  if (groupMet) openInside(node).forEach(joinsGroup);
};
// mayOpen is whether markup may hold a details at all: most holds none.
const mayOpen = (markup) => /<details/i.test(markup);

// uiWrote tells of an attribute ember wrote on an element, or took off it, as a person opened a
// details or resized an element: was is its value before, null for none. As in Chrome, a
// resize calls no attributeChangedCallback.
const uiWrote = (ref, name, was) => {
  const element = wrap(ref);
  const is = host("attr", ref, name);
  if (name === "style") {
    rewritingStyle.add(element);
    styleWritten(element, is || "");
    rewritingStyle.delete(element);
  } else if (observes(element, name)) {
    attributeChanged(element, name, was, is);
  }
  if (is === null) letGo(element, attrKey("", name), was);
  if (watching) observed({ type: "attributes", target: element, attributeName: name, oldValue: was });
  if (name === "open") openTurned(element, name, was !== null);
};
