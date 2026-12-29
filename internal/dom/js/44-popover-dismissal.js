// ---- popovers dismissed by their reader

// newestPopover is the auto or hint popover that opened last and still shows.
const newestPopover = () => popoverStack.findLast(popoverOpen) || null;

// popoverEscaped closes the newest popover on Esc, and reports whether it did: not where the
// newest dialog open is in it, which opened after.
const popoverEscaped = (dialog) => {
  const newest = newestPopover();
  if (newest === null || dialog && newest.contains(dialog)) return false;

  host("escapeTaken");
  hidingPopover(newest, true, false);
  return true;
};
