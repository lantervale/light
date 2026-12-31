// ---- what a click a script sends does to the element it lands on

// A click a script sends, by click() or dispatchEvent, is acted on here as
// the standard says: a checkbox or a radio is set before the listeners run
// and set back if one of them cancels the click, a submit button sends its
// form, a link is followed, a label clicks its control, and a summary opens
// its details or closes it. Of a person's click
// the page acts on a checkbox, a radio, their label, a reset button and one
// that shows a popover or closes a dialog here too (carries), so that its scripts find them set
// as they hear of it. The
// rest is ember's to act on, once they let the click stand.
const checkable = (node) => node instanceof HTMLInputElement && (node.type === "checkbox" || node.type === "radio");
const activatable = (node) => node instanceof HTMLInputElement || node instanceof HTMLButtonElement ||
  (node instanceof HTMLElement && (node[TAG] === "a" || node[TAG] === "area") && node.hasAttribute("href")) ||
  detailsOpenedBy(node) !== null;
// actorIn is the node of a click's path that acts on it, undefined for none: the innermost, a
// label only where the click is on nothing in it that takes clicks itself.
const clickTakers = /^(label|select|textarea|details|iframe|embed|object|video|audio)$/;
const takesClicks = (element) => clickTakers.test(element[TAG]) ||
  (element[TAG] === "img" && element.hasAttribute("usemap"));
const actorIn = (path) => {
  let taken = false;
  for (const node of path) {
    if (activatable(node)) return node;
    if (!(node instanceof HTMLElement)) continue;
    if (node instanceof HTMLLabelElement && !taken && node.control) return node;
    taken = taken || takesClicks(node);
  }
  return undefined;
};
// closesDialogs is whether node is a button of formmethod="dialog", which ember has close its dialog
// whatever the page's scripts say of it.
const closesDialogs = (node) => (node instanceof HTMLInputElement || node instanceof HTMLButtonElement) &&
  asciiLower(ownAttr(node, "formmethod") || "") === "dialog";
// carries is whether a person's click on node is acted on here, and not by ember.
const carries = (node) => checkable(node) || popoverOf(node) !== null || closesDialogs(node) ||
  (commandedBy(node) !== null && !sendsForm(node)) ||
  (node instanceof HTMLLabelElement && checkable(node.control)) ||
  ((node instanceof HTMLInputElement || node instanceof HTMLButtonElement) && node.type === "reset");
// preActivated sets a checkbox or a radio as a click does: turned is whether that changed it,
// and back sets it back.
const preActivated = (input) => {
  if (!checkable(input)) return null;
  if (input.type === "checkbox") {
    const { checked, indeterminate } = input;
    input.checked = !checked;
    input.indeterminate = false;
    return {
      turned: true,
      back() {
        input.checked = checked;
        input.indeterminate = indeterminate;
      },
    };
  }
  const was = radioGroup(input).find((radio) => radio.checked) || null;
  const turned = !input.checked;
  input.checked = true;
  return {
    turned,
    back() {
      if (was === input) return;
      input.checked = false;
      if (was) was.checked = true;
    },
  };
};
// A button whose type says nothing sends its form, unless it has a
// command to give.
const commands = (button) => ownAttr(button, "command") !== null || ownAttr(button, "commandfor") !== null;
const buttonType = Object.getOwnPropertyDescriptor(HTMLButtonElement.prototype, "type");
Object.defineProperty(HTMLButtonElement.prototype, "type", {
  ...buttonType,
  get() {
    const type = buttonType.get.call(this);
    const says = String(this.getAttribute("type")).toLowerCase() === type;
    return type === "submit" && commands(this) && !says ? "button" : type;
  },
});
const buttonActs = (button, type, on) => {
  if (!button.isConnected || button.disabled) return;
  const form = formOwner(button);
  if (form && (type === "submit" || type === "image")) return requestSubmit(form, button);
  if (form && type === "reset") return resetForm(form);

  const says = type === String(ownAttr(button, "type")).toLowerCase();
  const commanded = commandedBy(button);
  if (form && !says && commands(button)) return;
  if (commanded !== null) commandActs(button, commanded);
  else popoverActs(button, on);
};
// labelClicked has the click on a label click its control, which a person's gives the focus too.
const labelClicked = (label, click) => {
  const control = label.control;
  if (!control || control.matches(":disabled")) return;
  const { view, clientX, clientY, pointerId, pointerType } = click;
  const { ctrlKey, shiftKey, altKey, metaKey } = click;
  const next = new PointerEvent("click", {
    bubbles: true,
    cancelable: true,
    composed: true,
    view,
    clientX,
    clientY,
    pointerId,
    pointerType,
    ctrlKey,
    shiftKey,
    altKey,
    metaKey,
  });
  if (click.isTrusted) {
    control.focus();
    trusted(next);
  }
  dispatch(control, next);
};
// activated does what a click on node does, by what its listeners made of it: a checkbox that they
// turned into a submit button sends its form.
const activated = (node, turn, click) => {
  if (turn && checkable(node)) {
    if (!node.isConnected || !turn.turned) return;
    if (click.isTrusted) host("markChanged", node[REF]);
    dispatch(node, trusted(new Event("input", { bubbles: true, composed: true })));
    dispatch(node, trusted(new Event("change", { bubbles: true })));
  } else if (node instanceof HTMLLabelElement) labelClicked(node, click);
  else if (node instanceof HTMLInputElement || node instanceof HTMLButtonElement) buttonActs(node, node.type, click.target);
  else if (detailsOpenedBy(node)) detailsOpenedBy(node).toggleAttribute("open");
  else if (node.ownerDocument === document) host("activate", node[REF], activeNow() ? acts : -1);
};
// endReaderClick ends what a reader's click held back: light sends the form right
// after the click, unless a listener prevented it.
const endReaderClick = (held, stands) => {
  held.told = true;
  if (stands) setTimeout(releaseSends, 0, held);
  else releaseSends(held);
};
// carrying is whether light sends a person's click that it leaves to be acted on here where that
// can be (carries): the event's carried then tells it so, and ember leaves the click.
let carrying = false;
// activation is asked by dispatch of each event before it is sent: for
// a click acted on here it gives what to run once the listeners have,
// told whether the click stands.
activation = (event, path) => {
  const state = eventStates.get(event);
  if (state.type === "click" && event instanceof MouseEvent) noteImageClick(event, path[0]);
  if (state.trusted && activating(state.type, event)) acted(state.type, event);
  if (state.type !== "click" || !(event instanceof MouseEvent)) return null;
  const node = actorIn(state.bubbles ? path : path.slice(0, 1));
  if (!node) return null;

  const held = holdSends(node);
  state.carried = state.trusted && carrying && carries(node);
  if (state.carried) host("carried");
  if (state.trusted && !state.carried) return held && ((stands) => endReaderClick(held, stands));

  const turn = preActivated(node);
  return (stands) => {
    if (held) held.told = true;
    if (stands) activated(node, turn, event);
    else if (turn) turn.back();
    releaseSends(held);
  };
};

// ---- user activation

// A person's key or press activates the page: for transientActivation
// after it a script may ask, once, for what only a person may
// (showPicker), as Chrome counts it.
const transientActivation = 5000;
let activatedAt = -Infinity, everActivated = false;
// acts counts what the person did: a press is one, though it sends a
// pointerdown and a mousedown, and so is a key however long it is held.
let acts = 0, pressed = false;
const acted = (type, event) => {
  const same = type === "keydown" ? event.repeat : type === "mousedown" && pressed;
  pressed = type === "pointerdown";
  if (!same) acts++;
  [activatedAt, everActivated] = [now(), true];
};
const activating = (type, event) => (type === "keydown" ? event.key !== "Escape"
  : type === "mousedown" || type === "touchend" ||
    (type === "pointerdown" || type === "pointerup") && (event.pointerType === "mouse") === (type === "pointerdown"));
const activeNow = () => now() - activatedAt < transientActivation;
const userActivationKey = Symbol("userActivation");
class UserActivation {
  constructor(key) { if (key !== userActivationKey) illegal(); }
  get hasBeenActive() { return everActivated; }
  get isActive() { return activeNow(); }
}
define(window, { UserActivation });
navigator.userActivation = new UserActivation(userActivationKey);

// showPicker opens no picker of light's, but asks what a browser asks
// first, and takes the activation it needs.
const readOnlyApplies = /^(text|search|url|tel|email|password|date|month|week|time|datetime-local|number)$/;
const picking = (control, readOnly) => {
  if (control.matches(":disabled") || readOnly && control.hasAttribute("readonly")) {
    throw new DOMException("A control disabled or read-only shows no picker.", "InvalidStateError");
  }
  if (!activeNow()) throw new DOMException("showPicker() needs a person's activation.", "NotAllowedError");
};
define(HTMLInputElement.prototype, {
  showPicker() {
    picking(this, readOnlyApplies.test(this.type));
    activatedAt = -Infinity;
  },
});
define(HTMLSelectElement.prototype, {
  showPicker() {
    picking(this, false);
    if (!host("laid", this[REF])) throw new DOMException("A select not shown shows no picker.", "NotSupportedError");
    activatedAt = -Infinity;
  },
});
