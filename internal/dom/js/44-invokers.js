// ---- the buttons of popovers

// targetsSet are the elements that scripts set as a button's popover, by the button: they stand
// while its popovertarget is empty, as setting one leaves it.
const targetsSet = new WeakMap();

// inRootOf is the element of an id within the root that a node is in, in the page or in none. As in
// Chrome, that is never the root itself.
const inRootOf = (node, id) => (node.isConnected ? treeOf(node).getElementById(id)
  : node.getRootNode().querySelector(`[id="${CSS.escape(id)}"]`));

// popoverNamed is the element a button's popovertarget names, popover or not: the one a script
// set, while it is in the button's document or in what holds it, else the one of that id.
const popoverNamed = (button) => {
  const id = ownAttr(button, "popovertarget");
  if (id === null) return null;

  const set = id === "" ? targetsSet.get(button) : undefined;
  if (set === undefined) return id === "" ? null : inRootOf(button, id);

  for (let root = button.getRootNode(); root; root = root.host ? root.host.getRootNode() : null) {
    if (set.getRootNode() === root) return set;
  }
  return null;
};

// opensPopovers is whether a control may have a popover: a button, not a field.
const popoverButtons = new Set(["submit", "image", "reset", "button"]);
const opensPopovers = (control) => control instanceof HTMLButtonElement ||
  control instanceof HTMLInputElement && popoverButtons.has(control.type);

// popoverOf is the popover that a click on a control shows or hides, null for none: a button that
// is disabled has none, nor one that sends its form.
const popoverOf = (control) => {
  if (!opensPopovers(control) || control.matches(":disabled")) return null;
  const sends = control.type === "submit" || control.type === "image";
  if (sends && formOwner(control)) return null;

  const popover = popoverNamed(control);
  return popover !== null && popoverKindOf(popover) !== null ? popover : null;
};

// popoverActs is HTML's popover target attribute activation: a click on button, or on on in it,
// shows its popover or hides it.
const popoverActs = (button, on) => {
  const popover = popoverOf(button);
  if (popover === null) return;
  // A click in a popover that is within its button is the popover's.
  const inIt = popover !== button && button.contains(popover) && popover.contains(on);
  if (inIt) return;

  const open = popoverOpen(popover);
  const action = button.popoverTargetAction;
  if (open && action !== "show") hidingPopover(popover, true, false, button);
  if (!open && action !== "hide") showingPopover(popover, button, false);
};

const popoverTarget = {
  popoverTargetElement: {
    get() { return popoverNamed(this); },
    set(element) {
      if (element === null || element === undefined) {
        targetsSet.delete(this);
        this.removeAttribute("popovertarget");
        return;
      }
      if (!(element instanceof Element)) {
        throw new TypeError("Failed to set 'popoverTargetElement': the value is no Element.");
      }
      this.setAttribute("popovertarget", "");
      targetsSet.set(this, element);
    },
  },
  popoverTargetAction: keyword("popovertargetaction", ["toggle", "show", "hide"], { missing: "toggle" }),
};
reflects(HTMLButtonElement.prototype, popoverTarget);
reflects(HTMLInputElement.prototype, popoverTarget);
