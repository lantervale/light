// ---- popovers

// ToggleEvent tells a popover or a dialog's state before and after it
// toggles.
class ToggleEvent extends Event {
  constructor(type, init) {
    const given = dictionary(init);
    super(type, given);
    this.oldState = given.oldState === undefined ? "" : String(given.oldState);
    this.newState = given.newState === undefined ? "" : String(given.newState);
    this.source = given.source || null;
  }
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

// The popovers the page shows by these methods, as HTML keeps them: the
// auto and the hint ones in the order they opened (its showing auto and
// hint popover lists), each one shown and the kind it was shown as, and
// those in the middle of their beforetoggle (popover showing or hiding).
const popoverStacks = { auto: [], hint: [] };
const shownAs = new Map();
const popoverBusy = new WeakSet();

// stackOf is the list of open popovers element is in, null for none.
const stackOf = (element) => {
  const kind = shownAs.get(element);
  if (kind === "auto" || kind === "hint") {
    return popoverStacks[kind];
  }
  return null;
};

// dropFromStack takes element out of its list, as it closes.
const dropFromStack = (element) => {
  const stack = stackOf(element);
  shownAs.delete(element);
  if (!stack) {
    return;
  }
  const at = stack.indexOf(element);
  if (at >= 0) {
    stack.splice(at, 1);
  }
};

// popoverInvalid is the exception of a popover that cannot be shown or
// hidden now.
const popoverInvalid = (message) => new DOMException(message, "InvalidStateError");

// checkPopover is HTML's check popover validity: false where the popover
// already is as asked, an exception where it cannot be shown or hidden
// and throwing is asked, false then otherwise.
const checkPopover = (element, showing, throws) => {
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
  if (!element.isConnected) {
    problem = "The popover is not in a document.";
  } else if (element instanceof HTMLDialogElement && element.hasAttribute("open")) {
    problem = "The popover is a dialog already open.";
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

// toggled tells of a popover's toggle in a later task.
const toggled = (element, oldState, newState) => {
  const pending = pendingToggles.get(element);
  if (pending) {
    pending.newState = newState;
    return;
  }
  const toggle = { oldState, newState };
  pendingToggles.set(element, toggle);
  setTimeout(() => {
    pendingToggles.delete(element);
    dispatch(element, new ToggleEvent("toggle", toggle));
  }, 0);
};

// popoverAncestor is the open popover of kind's list element is shown
// under, by the tree or by source, its invoker: the latest one holding
// either, null for none.
const popoverAncestor = (element, source, kind) => {
  const stack = popoverStacks[kind];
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
const hideUntil = (stack, endpoint, fireEvents) => {
  while (stack.length > 0) {
    const top = stack[stack.length - 1];
    if (top === endpoint) {
      return;
    }
    if (!popoverOpen(top)) {
      dropFromStack(top);
      continue;
    }
    hidingPopover(top, fireEvents, false);
    if (stack[stack.length - 1] === top) {
      dropFromStack(top);
    }
  }
};

// hideAllPopovers hides every auto and hint popover, as a modal dialog
// opening does.
const hideAllPopovers = (fireEvents) => {
  hideUntil(popoverStacks.hint, null, fireEvents);
  hideUntil(popoverStacks.auto, null, fireEvents);
};

// beforeToggleOf is the beforetoggle event of a popover going from
// oldState to newState, cancelable as it opens.
const beforeToggleOf = (oldState, newState, source) => {
  const cancelable = newState === "open";
  return new ToggleEvent("beforetoggle", { cancelable, oldState, newState, source });
};

// showingPopover is HTML's show popover: source is its invoker; throws
// says whether a script's call asked it, which an invalid state then
// throws at.
const showingPopover = (element, source, throws) => {
  if (!checkPopover(element, false, throws)) {
    return;
  }
  const kind = popoverKindOf(element);
  const nested = popoverBusy.has(element);
  if (!nested) {
    popoverBusy.add(element);
    const stands = dispatch(element, beforeToggleOf("closed", "open", source));
    popoverBusy.delete(element);
    if (!stands || !checkPopover(element, false, throws)) {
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
    const ancestor = popoverAncestor(element, source, kind);
    if (ancestor !== null && popoverBusy.has(ancestor)) {
      throw popoverInvalid("The popover's ancestor is closing.");
    }
    if (kind === "auto") {
      hideUntil(popoverStacks.hint, null, true);
    }
    hideUntil(popoverStacks[kind], ancestor, true);
    if (popoverKindOf(element) !== kind || !checkPopover(element, false, false)) {
      if (throws && popoverKindOf(element) !== kind) {
        throw popoverInvalid("The popover's type changed while it opened.");
      }
      return;
    }
    popoverStacks[kind].push(element);
  }
  shownAs.set(element, kind);
  const sourceRef = source ? source[REF] : 0;
  host("showPopover", element[REF], sourceRef);
  toggled(element, "closed", "open");
};

// hidingPopover is HTML's hide popover: the popovers opened after it in
// its list close first, then it, each told by beforetoggle when
// fireEvents.
const hidingPopover = (element, fireEvents, throws) => {
  if (!checkPopover(element, true, throws)) {
    dropFromStack(element);
    return;
  }
  const stack = stackOf(element);
  if (stack !== null) {
    hideUntil(stack, element, fireEvents);
  }
  if (fireEvents && !popoverBusy.has(element)) {
    popoverBusy.add(element);
    dispatch(element, beforeToggleOf("open", "closed", null));
    popoverBusy.delete(element);
    if (stack !== null && stack.includes(element)) {
      hideUntil(stack, element, fireEvents);
    }
  }
  if (!popoverOpen(element)) {
    dropFromStack(element);
    return;
  }
  dropFromStack(element);
  host("hidePopover", element[REF]);
  if (fireEvents) {
    toggled(element, "open", "closed");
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
