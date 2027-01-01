// ---- what a form sends

// The files of a file field: a list a script reads, and replaces with
// the one of a DataTransfer.
const filesIn = new WeakMap();
class FileList {
  constructor() { illegal(); }
  get length() { return filesIn.get(this).length; }
  item(i) { return filesIn.get(this)[i >>> 0] || null; }
  [Symbol.iterator]() { return filesIn.get(this)[Symbol.iterator](); }
}
const fileList = (files) => {
  const list = Object.create(FileList.prototype);
  filesIn.set(list, files);
  return new Proxy(list, {
    get(of, name) {
      if (typeof name === "string" && /^\d+$/.test(name)) return files[name];
      const value = Reflect.get(of, name, of);
      return typeof value === "function" ? value.bind(of) : value;
    },
    has: (of, name) => (typeof name === "string" && /^\d+$/.test(name) ? Number(name) < files.length : name in of),
  });
};

const heldFiles = new WeakMap();
const isFileField = (field) => field instanceof HTMLInputElement && field.type === "file";
const filesOf = (field) => {
  if (!heldFiles.has(field)) heldFiles.set(field, fileList([]));
  return heldFiles.get(field);
};
const forgetFiles = (field) => heldFiles.delete(field);

accessors(HTMLInputElement.prototype, {
  files: {
    get() { return isFileField(this) ? filesOf(this) : null; },
    set(files) {
      if (files === null || files === undefined || !isFileField(this)) return;
      if (!(files instanceof FileList)) throw new TypeError("The provided value is not of type 'FileList'.");
      heldFiles.set(this, files);
    },
  },
});

// DataTransfer holds what a script puts in it: light drags nothing in
// or out of a page.
class DataTransferItem {
  constructor(held) { define(this, { _held: held }); }
  get kind() { return this._held.file ? "file" : "string"; }
  get type() { return this._held.type; }
  getAsFile() { return this._held.file || null; }
  getAsString(told) {
    if (told && !this._held.file) soon(() => guarded(told, undefined, [this._held.text]), 0);
  }
}
class DataTransferItemList {
  constructor() { define(this, { _items: [], _files: [] }); }
  get length() { return this._items.length; }
  add(data, type) {
    let held;
    if (data instanceof File) {
      held = { file: data, type: data.type };
    } else {
      if (type === undefined) throw new TypeError("A text is added with its type.");
      held = { text: String(data), type: String(type).toLowerCase() };
    }

    if (!held.file && this._items.some((item) => item.kind === "string" && item.type === held.type)) {
      throw new DOMException("An item of this type is already there.", "NotSupportedError");
    }

    const item = new DataTransferItem(held);
    this._keep([...this._items, item]);
    return item;
  }
  remove(i) { this._keep(this._items.filter((_, at) => at !== i)); }
  clear() { this._keep([]); }
  [Symbol.iterator]() { return this._items[Symbol.iterator](); }
}
define(DataTransferItemList.prototype, {
  _keep(items) {
    for (let i = 0; i < this._items.length; i++) delete this[i];
    this._items = items;
    items.forEach((item, i) => { this[i] = item; });
    this._files.splice(0, Infinity, ...items.map((item) => item.getAsFile()).filter(Boolean));
  },
});

const textType = (type) => {
  const lower = String(type).toLowerCase();
  if (lower === "text") return "text/plain";
  return lower === "url" ? "text/uri-list" : lower;
};
class DataTransfer {
  constructor() {
    const items = new DataTransferItemList();
    define(this, { _list: items, _files: fileList(items._files) });
    this.dropEffect = "none";
    this.effectAllowed = "none";
  }
  get items() { return this._list; }
  get files() { return this._files; }
  get types() {
    const types = Array.from(this._list).filter((item) => item.kind === "string").map((item) => item.type);
    if (types.length < this._list.length) types.push("Files");
    return Object.freeze(types);
  }
  getData(type) {
    const found = Array.from(this._list).find((item) => item.kind === "string" && item.type === textType(type));
    return found ? found._held.text : "";
  }
  setData(type, data) {
    this.clearData(type);
    this._list.add(String(data), textType(type));
  }
  clearData(type) {
    const goes = (item) => item.kind === "string" && (type === undefined || item.type === textType(type));
    this._list._keep(this._list._items.filter((item) => !goes(item)));
  }
  setDragImage() {}
}

class FormDataEvent extends Event {
  constructor(type, init) {
    if (arguments.length < 2) throw new TypeError("A FormDataEvent takes a type and a dictionary.");
    super(type, init = eventInit(init, arguments));
    if (!(init.formData instanceof FormData)) throw new TypeError("The formData of a FormDataEvent is a FormData.");
    define(this, { _formData: init.formData });
  }
  get formData() { return this._formData; }
}

for (const Class of [FileList, DataTransferItem, DataTransferItemList, DataTransfer, FormDataEvent]) {
  Object.defineProperty(Class.prototype, Symbol.toStringTag, { value: Class.name, configurable: true });
}

// clickedAt is where the last click on an image button landed in it,
// which its form sends.
const clickedAt = new WeakMap();
const noteImageClick = (event, target) => {
  if (!(target instanceof HTMLInputElement) || target.type !== "image") return;
  const [x, y] = [Math.max(0, Math.round(event.offsetX)), Math.max(0, Math.round(event.offsetY))];
  clickedAt.set(target, [x, y]);
};

const submitting = (control) => {
  const types = control instanceof HTMLInputElement ? /^(submit|image)$/ : /^submit$/;
  return (control instanceof HTMLInputElement || control instanceof HTMLButtonElement) && types.test(control.type);
};
const pressable = (control) => control instanceof HTMLButtonElement ||
  (control instanceof HTMLInputElement && /^(submit|image|reset|button)$/.test(control.type));
const saysDirection = (control) => control instanceof HTMLTextAreaElement ||
  (control instanceof HTMLInputElement && /^(hidden|text|search|tel|url|email|password|submit)$/.test(control.type));

const imageEntries = (button, name) => {
  const [x, y] = clickedAt.get(button) || [0, 0];
  const prefix = name ? name + "." : "";
  return [[prefix + "x", String(x)], [prefix + "y", String(y)]];
};
const fileEntries = (field, name) => {
  const files = Array.from(filesOf(field));
  if (!files.length) files.push(new File([], "", { type: "application/octet-stream" }));
  return files.map((file) => [name, file]);
};
const optionEntries = (select, name) => itemsOf(select.options)
  .filter((option) => option.selected && !option.matches(":disabled"))
  .map((option) => [name, option.value]);

// controlEntries is what one control adds to what its form sends, in
// the encoding charset gives.
const controlEntries = (control, charset) => {
  const name = control.getAttribute("name") || "";
  const type = control instanceof HTMLInputElement ? control.type : "";
  if (type === "image") return imageEntries(control, name);
  if (!name) return [];
  if (control instanceof HTMLSelectElement) return optionEntries(control, name);
  if (type === "file") return fileEntries(control, name);
  if (type === "checkbox" || type === "radio") {
    const value = control.getAttribute("value");
    return control.checked ? [[name, value === null ? "on" : value]] : [];
  }

  let value = pressable(control) ? control.getAttribute("value") || "" : control.value;
  if (type === "hidden" && name.toLowerCase() === "_charset_") value = charset();
  const entries = [[name, value]];

  const direction = control.getAttribute("dirname");
  if (direction && saysDirection(control)) entries.push([direction, control.matches(":dir(rtl)") ? "rtl" : "ltr"]);
  return entries;
};

// entryList is what form sends when submitter was pressed for it, as
// its formdata listeners left it: null while they are being told.
const listing = new Set();
afterStop(() => listing.clear());
const entryList = (form, submitter, charset) => {
  if (listing.has(form)) return null;
  listing.add(form);
  try {
    const data = new FormData();
    const controls = owned(form, true).filter((control) => /^(button|input|select|textarea)$/.test(control.localName));
    for (const control of controls) {
      if (control !== submitter && pressable(control)) continue;
      if (control.matches(":disabled") || control.closest("datalist")) continue;
      for (const [name, value] of controlEntries(control, charset)) data.append(name, value);
    }

    dispatch(form, trusted(new FormDataEvent("formdata", { bubbles: true, formData: data })));
    return data._list.slice();
  } finally {
    listing.delete(form);
  }
};

// ownFile is value, a file of another document's window made one of
// this one's.
const ownFile = (value) => {
  if (typeof value === "string") return value;
  return new File([value._bytes], value.name, { type: value.type, lastModified: value.lastModified });
};

// formEntries is the list a script asks for with new FormData(form,
// submitter): the window of a form of another document makes its own.
const formEntries = (form, submitter) => {
  if (!(form instanceof HTMLFormElement)) throw new TypeError("parameter 1 is not of type 'HTMLFormElement'.");
  const home = form.ownerDocument === document ? null : form.ownerDocument.defaultView;
  if (home) return Array.from(new home.FormData(form, submitter), ([name, value]) => [name, ownFile(value)]);
  if (submitter !== undefined && submitter !== null) checkSubmitter(form, submitter);
  const entries = entryList(form, submitter || null, () => "UTF-8");
  if (!entries) throw new DOMException("The form is constructing its entry list.", "InvalidStateError");
  return entries;
};
const checkSubmitter = (form, submitter) => {
  if (!submitting(submitter)) throw new TypeError("The specified element is not a submit button.");
  if (formOwner(submitter) !== form) {
    throw new DOMException("The specified element is not owned by this form element.", "NotFoundError");
  }
};

// clicked is the form whose button is being clicked. What a script sends
// of it meanwhile is held: the click sends the form itself once it has
// been told, in place of that, which goes only if the click does not.
let clicked = null;
const holdSends = (button) => {
  const form = submitting(button) ? formOwner(button) : null;
  if (!form || clicked) return null;
  clicked = { form, told: false };
  return clicked;
};
const releaseSends = (held) => {
  if (!held) return;
  if (clicked === held) clicked = null;
  host("sendHeld", held.form[REF]);
};

// methodOf is how form is sent when submitter was pressed for it, null for none, which may say
// another method for it.
const methodOf = (form, submitter) => {
  const own = submitter ? ownAttr(submitter, "formmethod") : null;
  const said = own === null ? ownAttr(form, "method") : own;
  return said === null ? "" : asciiLower(said);
};

// dialogResult is the return value that submitter gives the dialog it closes: "" where no button was
// pressed, null for one that says none, which leaves the dialog's as it is.
const dialogResult = (submitter) => {
  if (!submitter) return "";
  if (submitter.type === "image") return (clickedAt.get(submitter) || [0, 0]).join();

  return ownAttr(submitter, "value");
};

// closesItsDialog closes the dialog that form is in, unless it is closed already or the page may
// send no forms.
const closesItsDialog = (form, submitter) => {
  const dialog = form.closest("dialog");
  if (!dialog || !dialog.hasAttribute("open") || !host("closesDialogs")) return;

  closeDialog(dialog, dialogResult(submitter));
  if (submitter) clickedAt.delete(submitter);
};

// sendForm sends form, or closes its dialog where that is its method. The
// files go beside the rest: their bytes one after the other, each entry
// with how many are its own.
const sendForm = (form, submitter, pressed) => {
  if (!form.isConnected) return;
  if (methodOf(form, submitter) === "dialog") {
    closesItsDialog(form, submitter);
    return;
  }

  const entries = entryList(form, submitter, () => host("formCharset", form[REF]));
  if (submitter) clickedAt.delete(submitter);
  if (!entries || !form.isConnected) return;

  const chunks = [];
  const rows = entries.map(([name, value]) => {
    if (!(value instanceof File)) return { name, value };
    chunks.push(value._bytes);
    return { name, file: { name: value.name, type: value.type, size: value._bytes.length } };
  });
  const bytes = chunks.length ? shared(joined(chunks)) : null;
  const by = submitter ? refOf(submitter, "the submitter") : 0;
  const holds = clicked !== null && clicked.form === form && !clicked.told;
  host("submit", form[REF], by, JSON.stringify(rows), bytes, pressed, holds);
};
