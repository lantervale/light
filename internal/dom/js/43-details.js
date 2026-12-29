// ---- a details that opens or closes, and what ember writes by itself

// pendingOpens are the toggle events of details not told yet, and openMet whether the page ever
// had one open: until then a copy of a node has none to look for.
const pendingOpens = new WeakMap();
let openMet = false;
const isOpen = (element) => element instanceof HTMLDetailsElement && host("attr", element[REF], "open") !== null;
// openTurned tells of a details that was open or not, and is no longer as it was: by its
// attribute, whoever wrote it.
const openTurned = (element, wasOpen) => {
  const open = isOpen(element);
  if (open === wasOpen) return;
  openMet = openMet || open;
  toggled(element, wasOpen ? "open" : "closed", open ? "open" : "closed", pendingOpens);
};
// cameOpen tells of each details among nodes, and under them, that came into being open, as
// markup writes it or a copy has it.
const cameOpen = (nodes) => {
  for (const node of nodes) {
    if (node instanceof CharacterData) continue;
    if (isOpen(node)) openTurned(node, false);
    for (const inside of foundIn(node, "details[open]")) openTurned(inside, false);
  }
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
  if (name === "open") openTurned(element, was !== null);
};
