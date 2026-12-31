// ---- dialogs

// A dialog's state besides its open attribute: whether it is shown
// modal, the element that had the focus before it opened, its return
// value, and whether it is in the middle of its beforetoggle as it closes.
const dialogStates = new WeakMap();
const dialogState = (dialog) => {
  let state = dialogStates.get(dialog);
  if (!state) {
    state = { modal: false, before: null, value: "", closing: false };
    dialogStates.set(dialog, state);
  }
  return state;
};

// shownDialogs are the dialogs opened by show() and showModal(), the
// newest last.
let shownDialogs = [];

// openDialogs are the page's open dialogs, the newest last: those opened
// by their attribute first, in the document's order, then those shown.
const openDialogs = () => {
  const open = Array.from(document.querySelectorAll("dialog[open]"));
  const byAttribute = open.filter((dialog) => !shownDialogs.includes(dialog));
  const shown = shownDialogs.filter((dialog) => open.includes(dialog));

  return byAttribute.concat(shown);
};

const closedByWords = ["any", "closerequest", "none"];

// closedByOf is how the dialog may be closed: its closedby attribute's
// known value, else by a close request for a modal dialog and by nothing
// else for any other.
const closedByOf = (dialog) => {
  const said = ownAttr(dialog, "closedby");
  const word = said === null ? "" : asciiLower(said);
  if (closedByWords.includes(word)) return word;

  return dialogState(dialog).modal ? "closerequest" : "none";
};

const dialogInvalid = (message) => new DOMException(message, "InvalidStateError");

// focusables are the elements that take the focus by what they are.
const focusables = "button, input:not([type=hidden]), select, textarea, a[href], [tabindex], iframe, dialog, " +
  "details > summary:first-of-type";

// takesFocus reports whether a script may give an element the focus: by what it is, unless it is
// disabled, or as it scrolls, whatever it holds.
const takesFocus = (element) => {
  if (element.matches(":disabled")) return false;

  return element.matches(focusables) || host("scrolls", element[REF]);
};

// firstToFocus is the first element in a dialog that takes the focus, null for none.
const firstToFocus = (dialog) => {
  const control = Array.from(dialog.querySelectorAll(focusables)).find((element) => !element.matches(":disabled"));
  const scroller = wrap(host("scroller", dialog[REF]));
  if (!control || !scroller) return control || scroller;

  const scrollerIsFirst = scroller.compareDocumentPosition(control) & Node.DOCUMENT_POSITION_FOLLOWING;
  return scrollerIsFirst ? scroller : control;
};

// focusIn gives the focus to the dialog's element with autofocus, else to
// its first that takes the focus.
const focusIn = (dialog) => {
  const asked = dialog.querySelector("[autofocus]");
  const control = asked || firstToFocus(dialog);
  if (control) control.focus();
};

// dialogToggles are the toggle events of dialogs not told yet, by dialog: one that is a popover too
// is told of both.
const dialogToggles = new WeakMap();

// dialogMayOpen tells the dialog that it is about to open, and is whether it still may. source is the
// button that opens it, null for none.
const dialogMayOpen = (dialog, source) => {
  const stands = dispatch(dialog, beforeToggleOf("closed", "open", source));
  return stands && !dialog.hasAttribute("open");
};

// openDialog opens the dialog, modal or not, closes the popovers it is in none of, and gives the
// focus to what it holds, unless one of those closed it again.
const openDialog = (dialog, modal, source) => {
  const state = dialogState(dialog);
  toggled(dialog, "closed", "open", dialogToggles, source);
  dialog.setAttribute("open", "");
  state.modal = modal;
  if (modal) host("setModal", dialog[REF], true);

  state.before = document.activeElement;
  shownDialogs = shownDialogs.filter((shown) => shown !== dialog).concat([dialog]);

  popoversBeforeDialog(dialog);
  if (dialog.hasAttribute("open")) focusIn(dialog);
};

// dialogsLeaving runs HTML's removing steps for the modal dialogs at or
// under node, about to leave its parent: each leaves the top layer, open
// still and told nothing, and shows as a dialog not modal.
const dialogsLeaving = (node) => {
  for (const dialog of shownDialogs) {
    const state = dialogState(dialog);
    if (!state.modal || !node.contains(dialog)) continue;
    state.modal = false;
    host("setModal", dialog[REF], false, true);
  }
};

// giveFocusBack gives the focus to the element that had it before the dialog opened, null for none,
// unless a script gave it to another since. Where that one takes it no more, no element has it.
const giveFocusBack = (dialog, before) => {
  const focused = document.activeElement;
  const elsewhere = focused && focused !== document.body && !dialog.contains(focused);
  if (elsewhere) return;

  if (before && before.isConnected) before.focus();

  const left = document.activeElement;
  if (left && dialog.contains(left)) left.blur();
};

// closeDialog closes the dialog with result as its return value, null
// keeping the one it has; the focus goes back where it was before it
// opened. beforetoggle tells of it first, and a task by toggle and close.
// source is the button that closes it, null for none.
const closeDialog = (dialog, result, source = null) => {
  const state = dialogState(dialog);
  if (!dialog.hasAttribute("open") || state.closing) return;

  state.closing = true;
  dispatch(dialog, beforeToggleOf("open", "closed", source));
  state.closing = false;
  if (!dialog.hasAttribute("open")) return;

  toggled(dialog, "open", "closed", dialogToggles, source);
  dialog.removeAttribute("open");
  if (state.modal) host("setModal", dialog[REF], false);
  state.modal = false;
  if (result !== null) state.value = result;
  shownDialogs = shownDialogs.filter((shown) => shown !== dialog);

  const before = state.before;
  state.before = null;
  giveFocusBack(dialog, before);

  setTimeout(() => dispatch(dialog, trusted(new Event("close"))), 0);
};

// requestClosing asks the dialog's scripts by cancel, which they may
// prevent, then closes it with result. source is the button that asks,
// null for none.
const requestClosing = (dialog, result, source = null) => {
  const cancel = new Event("cancel", { cancelable: true });
  const stands = dispatch(dialog, trusted(cancel));
  if (stands) closeDialog(dialog, result, source);
};

// showingModal shows the dialog modal. source is the button that shows it, null for none.
const showingModal = (dialog, source) => {
  if (dialog.hasAttribute("open")) {
    if (dialogState(dialog).modal) return;
    throw dialogInvalid("The dialog is open, not modal.");
  }
  if (!inPage(dialog)) throw dialogInvalid("The dialog is not in a document.");
  if (popoverOpen(dialog)) throw dialogInvalid("The dialog is an open popover.");

  const opens = dialogMayOpen(dialog, source) && inPage(dialog) && !popoverOpen(dialog);
  if (opens) openDialog(dialog, true, source);
};

// returnValueOf is what close() and requestClose() were given: null for
// nothing, which keeps the dialog's return value.
const returnValueOf = (value) => (value === undefined ? null : String(value));

define(HTMLDialogElement.prototype, {
  show() {
    if (this.hasAttribute("open")) {
      if (dialogState(this).modal) throw dialogInvalid("The dialog is open modal.");
      return;
    }
    if (dialogMayOpen(this, null)) openDialog(this, false, null);
  },
  showModal() {
    showingModal(this, null);
  },
  close(value) {
    closeDialog(this, returnValueOf(value));
  },
  requestClose(value) {
    if (!this.hasAttribute("open")) return;
    requestClosing(this, returnValueOf(value));
  },
});
accessors(HTMLDialogElement.prototype, {
  returnValue: {
    get() { return dialogState(this).value; },
    set(value) { dialogState(this).value = String(value); },
  },
  closedBy: {
    get() { return closedByOf(this); },
    set(value) { this.setAttribute("closedby", value); },
  },
});

// escaped is a close request from Esc: it goes to the newest open
// popover or dialog, which a closedby of none keeps open, and no further.
const escaped = () => {
  const open = openDialogs();
  const newest = open[open.length - 1];
  if (popoverEscaped(newest)) return;
  if (!newest || closedByOf(newest) === "none") return;
  requestClosing(newest, null);
};

// nearestClickedDialog is the open dialog a press at the event's place is
// in, null for none: a press on a modal dialog outside its box is on its
// backdrop, outside it.
const nearestClickedDialog = (event, path) => {
  const target = path[0];
  if (target instanceof HTMLDialogElement && dialogState(target).modal) {
    const box = target.getBoundingClientRect();
    const inside = event.clientX >= box.left && event.clientX <= box.right &&
      event.clientY >= box.top && event.clientY <= box.bottom;
    if (!inside) return null;
  }
  const dialog = path.find((node) => node instanceof HTMLDialogElement && node.hasAttribute("open"));

  return dialog || null;
};

// lightDismiss closes the newest open dialog by a press outside it, when
// its closedby is any.
const lightDismiss = (clicked) => {
  const open = openDialogs();
  const newest = open[open.length - 1];
  if (!newest || newest === clicked) return;
  if (closedByOf(newest) !== "any") return;
  requestClosing(newest, null);
};

// pressedOn is the dialog the pointer went down in, null for none, and
// undefined while it is up.
let pressedOn;

// dialogClosing is what a person's key or press does to the open
// dialogs: Esc not prevented is a close request, and a press that went
// down and up outside the newest dialog light-dismisses it.
const dialogClosing = (event, path) => {
  const state = eventStates.get(event);
  if (!state.trusted) return null;
  if (state.type === "keydown" && event.key === "Escape") {
    return (stands) => {
      if (stands) escaped();
    };
  }
  if (state.type === "mousedown") {
    pressedOn = nearestClickedDialog(event, path);
    return null;
  }
  if (state.type === "mouseup" && pressedOn !== undefined) {
    const clicked = nearestClickedDialog(event, path);
    const same = clicked === pressedOn;
    pressedOn = undefined;
    if (same) return () => lightDismiss(clicked);
  }
  return null;
};

const activatedBefore = activation;
activation = (event, path) => {
  const acts = activatedBefore(event, path);
  const closes = dialogClosing(event, path);
  if (!closes) return acts;
  if (!acts) return closes;

  return (stands) => {
    acts(stands);
    closes(stands);
  };
};
