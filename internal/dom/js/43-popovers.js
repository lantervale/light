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

// popoverKinds are the popover attribute's states, by its value.
const popoverKinds = ["auto", "manual", "hint"];

// isPopover reports whether element's popover attribute makes it one.
const isPopover = (element) => {
  if (!element.hasAttribute("popover")) {
    return false;
  }
  const value = element.getAttribute("popover").toLowerCase();
  return value === "" || popoverKinds.includes(value);
};

// popoverOpen reports whether ui shows element as an open popover.
const popoverOpen = (element) => host("popoverOpen", element[REF]);

// checkPopover is HTML's check popover validity: false where the popover
// already is as asked, an exception where it cannot be shown or hidden.
const checkPopover = (element, showing) => {
  if (!isPopover(element)) {
    throw new DOMException("The element has no valid popover attribute.", "NotSupportedError");
  }
  if (popoverOpen(element) !== showing) {
    return false;
  }
  if (!element.isConnected) {
    throw new DOMException("The popover is not in a document.", "InvalidStateError");
  }
  if (element instanceof HTMLDialogElement && element.hasAttribute("open")) {
    throw new DOMException("The popover is a dialog already open.", "InvalidStateError");
  }
  return true;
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

// showing shows element as a popover, source its invoker, unless its
// beforetoggle is cancelled.
const showing = (element, source) => {
  if (!checkPopover(element, false)) {
    return;
  }
  const before = new ToggleEvent("beforetoggle", {
    cancelable: true,
    oldState: "closed",
    newState: "open",
    source,
  });
  const stands = dispatch(element, before);
  if (!stands || !checkPopover(element, false)) {
    return;
  }
  const sourceRef = source ? source[REF] : 0;
  host("showPopover", element[REF], sourceRef);
  toggled(element, "closed", "open");
};

// hiding hides element as a popover.
const hiding = (element) => {
  if (!checkPopover(element, true)) {
    return;
  }
  const before = new ToggleEvent("beforetoggle", {
    oldState: "open",
    newState: "closed",
  });
  dispatch(element, before);
  if (!popoverOpen(element)) {
    return;
  }
  host("hidePopover", element[REF]);
  toggled(element, "open", "closed");
};

define(HTMLElement.prototype, {
  showPopover(options) {
    const source = options && options.source ? options.source : null;
    showing(this, source);
  },
  hidePopover() {
    hiding(this);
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
      showing(this, source);
    }
    if (!wanted && open) {
      hiding(this);
    }
    return popoverOpen(this);
  },
});
