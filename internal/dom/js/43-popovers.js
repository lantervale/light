// ---- popovers

// ToggleEvent tells a popover or a dialog's state before and after it
// toggles.
class ToggleEvent extends Event {
  #states;
  #source;
  constructor(type, init) {
    const given = eventInit(init, arguments);
    super(type, given);
    this.#states = [given.oldState, given.newState].map((state) => (state === undefined ? "" : String(state)));
    this.#source = eventSource(given);
  }
  get oldState() { return this.#states[0]; }
  get newState() { return this.#states[1]; }
  get source() { return sourceSeen(this, this.#source); }
}

// popoverKindOf is the state element's popover attribute puts it in:
// auto, hint or manual, an invalid value manual, null without one.
const popoverKindOf = (element) => {
  if (!element.hasAttribute("popover")) {
    return null;
  }
  const value = element.getAttribute("popover").toLowerCase();
  if (value === "" || value === "auto") {
    return "auto";
  }
  if (value === "hint") {
    return "hint";
  }
  return "manual";
};

// popoverOpen reports whether ui shows element as an open popover.
const popoverOpen = (element) => host("popoverOpen", element[REF]);

// The popovers the page shows by these methods: the auto and the hint
// ones in the order they opened, one list as ui keeps them (HTML's showing
// auto and hint popover lists), each one shown and the kind it was shown
// as, and those in the middle of their beforetoggle (popover showing or
// hiding).
const popoverStack = [];
const shownAs = new Map();
const popoverBusy = new WeakSet();

// dropFromStack takes element out of the list, as it closes.
const dropFromStack = (element) => {
  shownAs.delete(element);
  const at = popoverStack.indexOf(element);
  if (at >= 0) {
    popoverStack.splice(at, 1);
  }
};

// popoverInvalid is the exception of a popover that cannot be shown or
// hidden now.
const popoverInvalid = (message) => new DOMException(message, "InvalidStateError");

// checkPopover is HTML's check popover validity: false where the popover
// already is as asked, an exception where it cannot be shown or hidden
// and throwing is asked, false then otherwise. home, when given, is the
// document the popover was in as its show began, which it must still be.
const checkPopover = (element, showing, throws, home = null) => {
  if (popoverKindOf(element) === null) {
    if (!throws) {
      return false;
    }
    throw new DOMException("The element has no popover attribute.", "NotSupportedError");
  }
  if (popoverOpen(element) !== showing) {
    return false;
  }
  let problem = null;
  if (!inPage(element)) {
    problem = "The popover is not in a document.";
  } else if (home !== null && element.ownerDocument !== home) {
    problem = "The popover moved to another document.";
  } else if (element instanceof HTMLDialogElement && dialogState(element).modal) {
    problem = "The popover is a dialog open modal.";
  }
  if (problem === null) {
    return true;
  }
  if (throws) {
    throw popoverInvalid(problem);
  }
  return false;
};

// pendingToggles are the toggle events of popovers not told yet, by
// popover: toggles in one task are told once, from the first old state to
// the last new one, as HTML's popover toggle event task does.
const pendingToggles = new WeakMap();

// toggled tells of a popover's toggle in a later task, or a details' (43-details.js), pending
// among its own kind's. source is the button that did it, null for none.
const toggled = (element, oldState, newState, kind = pendingToggles, source = null) => {
  const pending = kind.get(element);
  if (pending) clearTimeout(pending.task);

  const toggle = { oldState: pending ? pending.oldState : oldState, newState, source };
  const task = setTimeout(() => {
    kind.delete(element);
    dispatch(element, trusted(new ToggleEvent("toggle", toggle)));
  }, 0);
  kind.set(element, { oldState: toggle.oldState, task });
};

// popoverAncestor is the open popover element is shown under, by the tree
// or by source, its invoker: the latest of the list holding either, null
// for none.
const popoverAncestor = (element, source) => {
  const stack = popoverStack;
  const holds = (popover) => {
    if (popover === element) {
      return false;
    }
    const byTree = popover.contains(element);
    const bySource = source !== null && popover.contains(source);
    return byTree || bySource;
  };
  for (let at = stack.length - 1; at >= 0; at--) {
    if (holds(stack[at])) {
      return stack[at];
    }
  }
  return null;
};

// hideUntil hides the popovers of the list that opened after endpoint,
// the latest first, all of them for none: HTML's hide all popovers until.
// hintsOnly stops at the first auto popover, as a hint opening does.
const hideUntil = (endpoint, fireEvents, hintsOnly) => {
  while (popoverStack.length > 0) {
    const top = popoverStack[popoverStack.length - 1];
    if (top === endpoint) {
      return;
    }
    if (hintsOnly && shownAs.get(top) === "auto") {
      return;
    }
    if (!popoverOpen(top)) {
      dropFromStack(top);
      continue;
    }
    hidingPopover(top, fireEvents, false);
    if (popoverStack[popoverStack.length - 1] === top) {
      dropFromStack(top);
    }
  }
};

// popoversBeforeDialog hides the auto and hint popovers a dialog
// opening closes: all of them but the one it is in and those that one
// opened inside of.
const popoversBeforeDialog = (dialog) => {
  const ancestor = popoverAncestor(dialog, null);
  hideUntil(ancestor, true, false);
};

// beforeToggleOf is the beforetoggle event of a popover going from
// oldState to newState, cancelable as it opens.
const beforeToggleOf = (oldState, newState, source) => {
  const cancelable = newState === "open";
  return trusted(new ToggleEvent("beforetoggle", { cancelable, oldState, newState, source }));
};

// showingPopover is HTML's show popover: source is its invoker; throws
// says whether a script's call asked it, which an invalid state then
// throws at.
const showingPopover = (element, source, throws) => {
  if (!checkPopover(element, false, throws)) {
    return;
  }
  const home = element.ownerDocument;
  const kind = popoverKindOf(element);
  const nested = popoverBusy.has(element);
  if (!nested) {
    popoverBusy.add(element);
    const stands = dispatch(element, beforeToggleOf("closed", "open", source));
    popoverBusy.delete(element);
    if (!stands || !checkPopover(element, false, throws, home)) {
      return;
    }
  }
  if (popoverKindOf(element) !== kind) {
    if (throws) {
      throw popoverInvalid("The popover's type changed while it opened.");
    }
    return;
  }
  if (kind === "auto" || kind === "hint") {
    const ancestor = popoverAncestor(element, source);
    if (ancestor !== null && popoverBusy.has(ancestor)) {
      throw popoverInvalid("The popover's ancestor is closing.");
    }
    hideUntil(ancestor, true, kind === "hint");
    const kept = checkPopover(element, false, throws, home);
    if (popoverKindOf(element) !== kind) {
      if (throws) {
        throw popoverInvalid("The popover's type changed while it opened.");
      }
      return;
    }
    if (!kept) {
      return;
    }
    popoverStack.push(element);
  }
  shownAs.set(element, kind);
  const sourceRef = source ? source[REF] : 0;
  host("showPopover", element[REF], sourceRef);
  toggled(element, "closed", "open", pendingToggles, source);
};

// hidingPopover is HTML's hide popover: the popovers opened after it in
// its list close first, then it, each told by beforetoggle when
// fireEvents. source is the button that hides it, null for none.
const hidingPopover = (element, fireEvents, throws, source = null) => {
  if (!checkPopover(element, true, throws)) {
    dropFromStack(element);
    return;
  }
  const listed = popoverStack.includes(element);
  if (listed) {
    hideUntil(element, fireEvents, false);
  }
  if (fireEvents && !popoverBusy.has(element)) {
    popoverBusy.add(element);
    dispatch(element, beforeToggleOf("open", "closed", source));
    popoverBusy.delete(element);
    if (popoverStack.includes(element)) {
      hideUntil(element, fireEvents, false);
    }
  }
  if (!popoverOpen(element)) {
    dropFromStack(element);
    return;
  }
  dropFromStack(element);
  host("hidePopover", element[REF]);
  if (fireEvents) {
    toggled(element, "open", "closed", pendingToggles, source);
  }
};

// popoverAttributeChanged runs HTML's attribute change steps of popover:
// an open popover whose attribute now puts it in another state closes.
const popoverAttributeChanged = (element) => {
  if (!shownAs.has(element) || !popoverOpen(element)) {
    return;
  }
  if (popoverKindOf(element) === shownAs.get(element)) {
    return;
  }
  hidingPopover(element, true, false);
};

// popoversLeaving runs HTML's removing steps of the open popovers at or
// under node, about to leave its parent: each closes, told nothing.
const popoversLeaving = (node) => {
  const shown = Array.from(shownAs.keys()).reverse();
  for (const popover of shown) {
    if (node.contains(popover)) {
      hidingPopover(popover, false, false);
    }
  }
};

define(HTMLElement.prototype, {
  showPopover(options) {
    const source = options && options.source ? options.source : null;
    showingPopover(this, source, true);
  },
  hidePopover() {
    hidingPopover(this, true, true);
  },
  togglePopover(options) {
    let force;
    let source = null;
    if (typeof options === "boolean") {
      force = options;
    } else if (options) {
      force = options.force;
      source = options.source || null;
    }
    const open = popoverOpen(this);
    const wanted = force === undefined ? !open : Boolean(force);
    if (wanted && !open) {
      showingPopover(this, source, true);
    }
    if (!wanted && open) {
      hidingPopover(this, true, true);
    }
    return popoverOpen(this);
  },
});
