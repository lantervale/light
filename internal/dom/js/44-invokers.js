// ---- the buttons that act on another element

// targetsSet and commandedSet are the elements that scripts set as a button's popover and as what
// it commands, by the button: they stand while its attribute is empty, as setting one leaves it.
const targetsSet = new WeakMap();
const commandedSet = new WeakMap();

// inRootOf is the element of an id within the root that a node is in, in the page or in none. As in
// Chrome, that is never the root itself.
const inRootOf = (node, id) => (node.isConnected ? treeOf(node).getElementById(id)
  : node.getRootNode().querySelector(`[id="${CSS.escape(id)}"]`));

// namedBy is the element a button's attribute names: the one a script set, of those in given,
// while it is in the button's document or in what holds it, else the one of that id.
const namedBy = (button, attribute, given) => {
  const id = ownAttr(button, attribute);
  if (id === null) return null;

  const set = id === "" ? given.get(button) : undefined;
  if (set === undefined) return id === "" ? null : inRootOf(button, id);

  for (let root = button.getRootNode(); root; root = root.host ? root.host.getRootNode() : null) {
    if (set.getRootNode() === root) return set;
  }
  return null;
};

// popoverNamed is the element a button's popovertarget names, popover or not.
const popoverNamed = (button) => namedBy(button, "popovertarget", targetsSet);

// opensPopovers is whether a control may have a popover: a button, not a field.
const popoverButtons = new Set(["submit", "image", "reset", "button"]);
const opensPopovers = (control) => control instanceof HTMLButtonElement ||
  control instanceof HTMLInputElement && popoverButtons.has(control.type);

// sendsForm is whether a click on a control sends the form it is of.
const sendsForm = (control) => (control.type === "submit" || control.type === "image") && Boolean(formOwner(control));

// popoverOf is the popover that a click on a control shows or hides, null for none: a button that
// is disabled has none, nor one that sends its form.
const popoverOf = (control) => {
  if (!opensPopovers(control) || control.matches(":disabled")) return null;
  if (sendsForm(control)) return null;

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

// naming is the property of the element that a button's attribute names, kept in given where a
// script sets one.
const naming = (attribute, given) => ({
  get() { return namedBy(this, attribute, given); },
  set(element) {
    if (element === null || element === undefined) {
      given.delete(this);
      this.removeAttribute(attribute);
      return;
    }
    if (!(element instanceof Element)) throw new TypeError(`The element of ${attribute} is no Element.`);
    this.setAttribute(attribute, "");
    given.set(this, element);
  },
});

const popoverTarget = {
  popoverTargetElement: naming("popovertarget", targetsSet),
  popoverTargetAction: keyword("popovertargetaction", ["toggle", "show", "hide"], { missing: "toggle" }),
};
reflects(HTMLButtonElement.prototype, popoverTarget);
reflects(HTMLInputElement.prototype, popoverTarget);

// CommandEvent tells an element of the command that a button gives it.
class CommandEvent extends Event {
  #command;
  #source;
  constructor(type, init) {
    const given = eventInit(init, arguments);
    super(type, given);
    this.#command = given.command === undefined ? "" : String(given.command);
    this.#source = eventSource(given);
  }
  get command() { return this.#command; }
  get source() { return sourceSeen(this, this.#source); }
}

// The commands of the standard, those of a popover first: one of a page's own begins with two
// hyphens.
const popoverCommands = ["toggle-popover", "show-popover", "hide-popover"];
const dialogCommands = ["close", "request-close", "show-modal"];

// commandOf is the command a button has to give, "" for one that nobody knows.
const commandOf = (button) => {
  const said = ownAttr(button, "command");
  if (said === null) return "";
  if (said.startsWith("--")) return said;

  const command = asciiLower(said);
  return popoverCommands.includes(command) || dialogCommands.includes(command) ? command : "";
};

// commandedBy is the element that a control has a command for, null for none.
const commandedBy = (control) => (control instanceof HTMLButtonElement && commandOf(control) !== ""
  ? namedBy(control, "commandfor", commandedSet) : null);

// takesCommand is whether an element is told of a command: every one of the page's own, HTML's
// elements of a popover's too, and a dialog of all.
const takesCommand = (element, command) => command.startsWith("--") || element instanceof HTMLDialogElement ||
  popoverCommands.includes(command) && element instanceof HTMLElement;

// commandActs gives a button's command to target, which hears of it first and may prevent it.
const commandActs = (button, target) => {
  const command = commandOf(button);
  if (!takesCommand(target, command)) return;

  const told = trusted(new CommandEvent("command", { cancelable: true, composed: true, command, source: button }));
  if (!dispatch(target, told) || !target.isConnected) return;

  if (popoverCommands.includes(command)) commandsPopover(target, command, button);
  else if (target instanceof HTMLDialogElement) commandsDialog(target, command, button);
};

const commandsPopover = (popover, command, button) => {
  if (popoverKindOf(popover) === null) return;
  const open = popoverOpen(popover);
  if (open && command !== "show-popover") hidingPopover(popover, true, false, button);
  if (!open && command !== "hide-popover") showingPopover(popover, button, false);
};

const commandsDialog = (dialog, command, button) => {
  const open = dialog.hasAttribute("open");
  const result = ownAttr(button, "value");
  if (command === "close" && open) closeDialog(dialog, result, button);
  if (command === "request-close" && open) requestClosing(dialog, result, button);
  if (command === "show-modal" && !open && !popoverOpen(dialog)) showingModal(dialog, button);
};

reflects(HTMLButtonElement.prototype, {
  command: {
    get() { return commandOf(this); },
    set(value) { this.setAttribute("command", value); },
  },
  commandForElement: naming("commandfor", commandedSet),
});
