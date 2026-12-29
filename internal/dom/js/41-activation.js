// ---- what a click a script sends does to the element it lands on

// A click a person makes is ember's to act on. One a script sends, by
// click() or dispatchEvent, is acted on here as the standard says: a
// checkbox or a radio is set before the listeners run and set back if
// one of them cancels the click, a submit button sends its form, a
// link is followed, and a summary opens its details or closes it.
const checkable = (node) => node instanceof HTMLInputElement && (node.type === "checkbox" || node.type === "radio");
const activatable = (node) => node instanceof HTMLInputElement || node instanceof HTMLButtonElement ||
  (node instanceof HTMLElement && (node[TAG] === "a" || node[TAG] === "area") && node.hasAttribute("href")) ||
  detailsOpenedBy(node) !== null;
// preActivated sets a checkbox or a radio as a click does, and gives
// what sets it back.
const preActivated = (input) => {
  if (!checkable(input)) return null;
  if (input.type === "checkbox") {
    const was = input.checked;
    input.checked = !was;
    return () => { input.checked = was; };
  }
  const was = radioGroup(input).find((radio) => radio.checked) || null;
  input.checked = true;
  return () => {
    if (was && was !== input) was.checked = true;
    else if (!was) input.checked = false;
  };
};
// A button whose type says nothing sends its form, unless it has a
// command to give.
const buttonType = Object.getOwnPropertyDescriptor(HTMLButtonElement.prototype, "type");
Object.defineProperty(HTMLButtonElement.prototype, "type", {
  ...buttonType,
  get() {
    const type = buttonType.get.call(this);
    const commands = this.hasAttribute("command") || this.hasAttribute("commandfor");
    const says = String(this.getAttribute("type")).toLowerCase() === type;
    return type === "submit" && commands && !says ? "button" : type;
  },
});
const buttonActs = (button, type) => {
  const form = formOwner(button);
  if (!form || !button.isConnected || button.disabled) return;
  if (type === "submit" || type === "image") requestSubmit(form, button);
  else if (type === "reset") resetForm(form);
};
const activated = (node) => {
  if (checkable(node)) {
    if (!node.isConnected) return;
    dispatch(node, new Event("input", { bubbles: true, composed: true }));
    dispatch(node, new Event("change", { bubbles: true }));
  } else if (node instanceof HTMLInputElement || node instanceof HTMLButtonElement) buttonActs(node, node.type);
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
// checking is whether the click sent is a key's on a checkbox or a radio,
// which its script sets, as for a click it made: ember leaves the key.
let checking = false;
// activation is asked by dispatch of each event before it is sent: for
// a click a script made it gives what to run once the listeners have,
// told whether the click stands.
activation = (event, path) => {
  const state = eventStates.get(event);
  if (state.type === "click" && event instanceof MouseEvent) noteImageClick(event, path[0]);
  if (state.trusted && activating(state.type, event)) acted(state.type, event);
  if (state.type !== "click" || !(event instanceof MouseEvent)) return null;
  const node = activatable(path[0]) ? path[0] : state.bubbles ? path.slice(1).find(activatable) : undefined;
  if (!node) return null;

  const held = holdSends(node);
  if (state.trusted && !(checking && checkable(node))) return held && ((stands) => endReaderClick(held, stands));

  const back = preActivated(node);
  return (stands) => {
    if (held) held.told = true;
    if (stands) activated(node);
    else if (back) back();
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
