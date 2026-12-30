// ---- notifications: the system's, shown by light for the page

// noteStates are what a notification was made with, and noteShown the
// notifications shown, by the number light knows each by.
const noteStates = new WeakMap();
const noteShown = new Map();
let notesMade = 0;

// permissionWaits are what requestPermission() waits on, until the
// person answers.
let permissionWaits = [];

const noteOf = (note) => {
  const state = noteStates.get(note);
  if (!state) throw new TypeError("Illegal invocation");
  return state;
};

const noteDirections = ["auto", "ltr", "rtl"];

class Notification extends EventTarget {
  constructor(title, options) {
    if (arguments.length === 0) throw new TypeError("Notification needs a title");
    super();
    const given = options === undefined || options === null ? {} : options;
    const dir = given.dir === undefined ? "auto" : String(given.dir);
    if (!noteDirections.includes(dir)) throw new TypeError(`"${dir}" is no direction of a notification`);
    notesMade += 1;
    const state = {
      number: notesMade,
      title: String(title),
      body: given.body === undefined ? "" : String(given.body),
      tag: given.tag === undefined ? "" : String(given.tag),
      lang: given.lang === undefined ? "" : String(given.lang),
      icon: given.icon === undefined ? "" : String(given.icon),
      dir,
      data: given.data === undefined ? null : given.data,
      silent: given.silent === undefined || given.silent === null ? null : Boolean(given.silent),
      requireInteraction: Boolean(given.requireInteraction),
    };
    noteStates.set(this, state);
    if (host("notifyPermission") !== "granted") {
      setTimeout(() => dispatch(this, trusted(new Event("error"))), 0);
      return;
    }
    noteShown.set(state.number, this);
    host("notify", state.number, state.title, state.body);
    setTimeout(() => dispatch(this, trusted(new Event("show"))), 0);
  }
  static get permission() { return host("notifyPermission"); }
  static get maxActions() { return 0; }
  static requestPermission(callback) {
    const answered = new Promise((resolve) => {
      const permission = host("notifyPermission");
      if (permission !== "default") {
        resolve(permission);
        return;
      }
      permissionWaits.push(resolve);
      host("notifyAsk");
    });
    if (typeof callback === "function") answered.then(callback);
    return answered;
  }
  get title() { return noteOf(this).title; }
  get body() { return noteOf(this).body; }
  get tag() { return noteOf(this).tag; }
  get lang() { return noteOf(this).lang; }
  get dir() { return noteOf(this).dir; }
  get icon() { return noteOf(this).icon; }
  get data() { return noteOf(this).data; }
  get silent() { return noteOf(this).silent; }
  get requireInteraction() { return noteOf(this).requireInteraction; }
  close() {
    const state = noteOf(this);
    if (!noteShown.delete(state.number)) return;
    setTimeout(() => dispatch(this, trusted(new Event("close"))), 0);
  }
}
withHandlers(Notification.prototype, ["click", "show", "error", "close"]);
define(window, { Notification });

// permissionAnswered is the page's permission changed: what
// requestPermission() waited on is answered once the person has.
const permissionAnswered = (permission) => {
  if (permission === "default") return;
  const waits = permissionWaits;
  permissionWaits = [];
  for (const resolve of waits) resolve(permission);
};

// noteClicked is a click on the notification light knows by number.
const noteClicked = (number) => {
  const note = noteShown.get(number);
  if (note) dispatch(note, trusted(new Event("click", { cancelable: true })));
};
