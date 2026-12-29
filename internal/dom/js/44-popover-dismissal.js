// ---- popovers dismissed by their reader

// newestPopover is the auto or hint popover that opened last and still shows.
const newestPopover = () => popoverStack.findLast(popoverOpen) || null;

// popoverEscaped closes the newest popover on Esc, and reports whether it did: not where the
// newest dialog open is in it, which opened after.
const popoverEscaped = (dialog) => {
  const newest = newestPopover();
  if (newest === null || dialog && newest.contains(dialog)) return false;

  hidingPopover(newest, true, false);
  return true;
};

// popoverNamedOn is the popover that a control shows or hides, by a command or by its popovertarget,
// null for none. A button of a form gives a command only where its type says that it is a button.
const popoverNamedOn = (control) => {
  if (!popoverCommands.includes(commandOf(control))) return popoverOf(control);
  const gives = asciiLower(ownAttr(control, "type") || "") === "button" || !formOwner(control);
  return gives && !control.matches(":disabled") ? commandedBy(control) : null;
};

// popoverPressed is the newest popover open that a press with this path is in, or on a button of,
// null for none.
const popoverPressed = (path) => {
  const elements = path.filter((node) => node instanceof Element);
  const within = elements.find((element) => popoverStack.includes(element));
  const button = elements.find((element) => popoverStack.includes(popoverNamedOn(element)));
  const named = button ? popoverNamedOn(button) : null;
  return popoverStack[Math.max(popoverStack.indexOf(within), popoverStack.indexOf(named))] || null;
};

// pressedPopover is the popover the pointer went down in, null for none.
let pressedPopover = null;

// popoverClosing is what a person's press does to the open popovers: one that comes up where it
// went down closes, once the page has heard of the pointer, all that opened after the one it is in.
const popoverClosing = (event, path) => {
  const { type, trusted: byReader } = eventStates.get(event);
  if (!byReader || type !== "pointerdown" && type !== "pointerup") return null;

  if (type === "pointerdown") pressedPopover = popoverPressed(path);
  if (type !== "pointerup" || popoverPressed(path) !== pressedPopover) return null;
  return () => hideUntil(pressedPopover, true, false);
};

const activatedBeforePopovers = activation;
activation = (event, path) => {
  const acts = activatedBeforePopovers(event, path);
  const closes = popoverClosing(event, path);
  if (!closes) return acts;

  return (stands) => {
    if (acts) acts(stands);
    closes();
  };
};
