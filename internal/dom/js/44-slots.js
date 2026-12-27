// ---- slots, and the way of an event through shadow trees

// What a slot is given is worked out each time it is asked: by name, the
// first slot of the tree that has the name takes the children of the host
// that ask for it; by hand, a slot takes what assign gave it.
const manualNodes = new WeakMap();
const manualSlots = new WeakMap();

const slottable = (node) => node instanceof Element || node instanceof Text;
const inShadowTree = (node) => node.getRootNode() instanceof ShadowRoot;

// slotOf is the slot that takes node, null for none.
const slotOf = (node) => {
  if (!slottable(node)) return null;
  const parent = node.parentNode;
  const root = parent instanceof Element ? shadows.get(parent) : undefined;
  if (!root) return null;

  if (root.slotAssignment === "manual") {
    const slot = manualSlots.get(node);
    return slot && slot.getRootNode() === root ? slot : null;
  }
  const wanted = node instanceof Element ? node.slot : "";
  return foundIn(root, "slot").find((slot) => slot.name === wanted) || null;
};

// givenTo are the nodes slot is given, in the order it shows them.
const givenTo = (slot) => {
  const root = slot.getRootNode();
  if (!(root instanceof ShadowRoot)) return [];

  const candidates = root.slotAssignment === "manual" ? manualNodes.get(slot) || [] : kidsOf(root.host);
  return candidates.filter((node) => node.parentNode === root.host && slotOf(node) === slot);
};

// flattened are the nodes slot shows: those it is given, or its own
// content when it is given none, a slot among them giving way to its own.
const flattened = (slot) => {
  if (!inShadowTree(slot)) return [];

  const given = givenTo(slot);
  const shown = given.length > 0 ? given : kidsOf(slot).filter(slottable);
  return shown.flatMap((node) => (node instanceof HTMLSlotElement && inShadowTree(node) ? flattened(node) : [node]));
};

define(HTMLSlotElement.prototype, {
  assignedNodes(options) {
    return dictionary(options).flatten ? flattened(this) : givenTo(this);
  },
  assignedElements(options) {
    return this.assignedNodes(options).filter((node) => node instanceof Element);
  },
  assign(...nodes) {
    if (!nodes.every(slottable)) throw new TypeError("A slot is given elements and texts.");

    for (const node of manualNodes.get(this) || []) manualSlots.delete(node);
    const given = [...new Set(nodes)];
    for (const node of given) {
      const before = manualSlots.get(node);
      if (before) manualNodes.set(before, manualNodes.get(before).filter((other) => other !== node));
      manualSlots.set(node, this);
    }
    manualNodes.set(this, given);
  },
});

// openSlotOf is the slot a script may know node by: none in a closed root.
const openSlotOf = {
  get() {
    const slot = slotOf(this);
    return slot && slot.getRootNode().mode === "open" ? slot : null;
  },
};
accessors(Element.prototype, { assignedSlot: openSlotOf });
accessors(Text.prototype, { assignedSlot: openSlotOf });

// holdsTree reports whether node is in the tree of root, or in a shadow
// tree under it.
const holdsTree = (root, node) => {
  for (let top = node.getRootNode(); ; top = top.host.getRootNode()) {
    if (top === root) return true;
    if (!(top instanceof ShadowRoot)) return false;
  }
};

// retargeted is target as seen from viewer: the host that hides it, where
// viewer is outside its shadow tree.
const retargeted = (target, viewer) => {
  let seen = target;
  while (seen instanceof Node) {
    const root = seen.getRootNode();
    if (!(root instanceof ShadowRoot)) return seen;
    if (viewer instanceof Node && holdsTree(root, viewer)) return seen;
    seen = root.host;
  }
  return seen;
};

const isClosedRoot = (node) => node instanceof ShadowRoot && node.mode === "closed";

// aboveOnPath is where an event goes after node: the slot that takes it,
// the host of a root unless the event stays in the tree it began in, or
// its parent.
const aboveOnPath = (node, event, began) => {
  if (!(node instanceof Node)) return null;
  if (node instanceof ShadowRoot) {
    const stays = !event.composed && began.getRootNode() === node;
    return stays ? null : node.host;
  }
  return slotOf(node) || node.parentNode || viewAbove(node, event);
};

// shadowPath is the path of an event through shadow trees. Each step has
// the node it is told at, the target and the related target as seen from
// there, target null where the event only passes, and whether the step is
// a closed root or a slot in one, which composedPath hides from outside.
const shadowPath = (target, event) => {
  const asked = event.relatedTarget;
  let seen = target;
  let related = retargeted(asked, target);
  if (target === related && target !== asked) return [];

  const steps = [{ at: target, target, related, closed: isClosedRoot(target), slotInClosed: false }];
  let from = target;
  for (let at = aboveOnPath(target, event, target); at; at = aboveOnPath(at, event, target)) {
    const bySlot = from instanceof Node && slotOf(from) === at;
    const slotInClosed = bySlot && isClosedRoot(at.getRootNode());
    related = retargeted(asked, at);

    const passes = !(at instanceof Node) || holdsTree(seen.getRootNode(), at);
    if (!passes && at === related) break;
    if (!passes) seen = at;
    steps.push({ at, target: passes ? null : at, related, closed: isClosedRoot(at), slotInClosed });
    from = at;
  }
  return steps;
};

// openPath is the path of an event as the listener at current may know it:
// without what is in a closed root current is not in.
const openPath = (steps, current) => {
  const middle = steps.findIndex((step) => step.at === current);
  if (middle < 0) return [];

  const path = [current];
  const walk = (from, by, enters, leaves, add) => {
    let depth = 0;
    let least = 0;
    for (let i = from; i >= 0 && i < steps.length; i += by) {
      if (steps[i][enters]) depth++;
      if (depth <= least) add(steps[i].at);
      if (steps[i][leaves]) {
        depth--;
        least = Math.min(least, depth);
      }
    }
  };
  walk(middle - 1, -1, "closed", "slotInClosed", (at) => path.unshift(at));
  walk(middle + 1, 1, "slotInClosed", "closed", (at) => path.push(at));
  return path;
};

// sendThrough tells the steps of an event's path of it, down then up, its
// targets at each as seen from there.
const sendThrough = (steps, event) => {
  const state = eventStates.get(event);
  const asked = event.relatedTarget;
  const tell = (i, phase, capture) => {
    if (state.stopped) return;
    let from = i;
    while (steps[from].target === null) from--;
    state.target = steps[from].target;
    if (asked) event.relatedTarget = steps[i].related;
    invoke(steps[i].at, event, steps[i].target === null ? phase : AT_TARGET, capture);
  };

  for (let i = steps.length - 1; i >= 0; i--) tell(i, CAPTURING, true);
  for (let i = 0; i < steps.length; i++) {
    if (steps[i].target !== null || state.bubbles) tell(i, BUBBLING, false);
  }

  const last = steps.findLast((step) => step.target !== null);
  const hidden = [last.target, last.related].some((node) => node instanceof Node && inShadowTree(node));
  state.target = hidden ? null : last.target;
  if (asked) event.relatedTarget = hidden ? null : last.related;
};
