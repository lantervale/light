// ---- files read by a script

const READER_EMPTY = 0, READER_LOADING = 1, READER_DONE = 2;

// readerStates are what each FileReader is at: turn counts its reads, so that what an earlier one
// left to tell is told no more, and settled is set once its bytes are there, when abort() is too late.
const readerStates = new WeakMap();
const readerState = (reader) => {
  const state = readerStates.get(reader);
  if (!state) throw new TypeError("Illegal invocation");
  return state;
};
const readerTells = (reader, type, loaded, total) => {
  dispatch(reader, trusted(new ProgressEvent(type, { lengthComputable: true, loaded, total })));
};

// readerReads has reader read blob, as what made makes of its bytes: each turn of it in a task of
// its own, as a browser does, whose file is not in its hands yet.
const readerReads = (reader, method, given, made) => {
  const state = readerState(reader);
  const refused = `Failed to execute '${method}' on 'FileReader': `;
  if (given.length === 0) throw new TypeError(refused + "1 argument required, but only 0 present.");
  const [blob] = given;
  if (!(blob instanceof Blob)) throw new TypeError(refused + "parameter 1 is not of type 'Blob'.");
  if (state.at === READER_LOADING) {
    throw new DOMException(refused + "The object is already busy reading Blobs.", "InvalidStateError");
  }

  const turn = ++state.turn;
  Object.assign(state, { at: READER_LOADING, result: null, error: null, settled: false });
  const later = (act) => setTimeout(() => {
    if (state.turn === turn) act();
  }, 0);

  later(() => {
    readerTells(reader, "loadstart", 0, blob.size);
    later(() => readerEnds(reader, state, blob, made));
  });
};
const readerEnds = (reader, state, blob, made) => {
  const { turn } = state, { size } = blob;
  state.settled = true;
  if (size > 0) readerTells(reader, "progress", size, size);

  state.at = READER_DONE;
  state.result = made(blob);
  readerTells(reader, "load", size, size);
  if (state.turn === turn) readerTells(reader, "loadend", size, size);
};

// binaryOf is a character for each byte. It is made in parts, as a call takes only so many arguments.
const binaryOf = (bytes) => {
  const part = 8192, texts = [];
  for (let at = 0; at < bytes.length; at += part) texts.push(String.fromCharCode(...bytes.subarray(at, at + part)));
  return texts.join("");
};

class FileReader extends EventTarget {
  constructor() {
    super();
    readerStates.set(this, { at: READER_EMPTY, result: null, error: null, turn: 0, settled: false });
  }
  get readyState() { return readerState(this).at; }
  get result() { return readerState(this).result; }
  get error() { return readerState(this).error; }
  abort() {
    const state = readerState(this);
    if (state.at !== READER_LOADING || state.settled) return;

    const turn = ++state.turn;
    state.at = READER_DONE;
    state.error = new DOMException("An ongoing operation was aborted, typically with a call to abort().", "AbortError");
    dispatch(this, trusted(new ProgressEvent("abort")));
    if (state.turn === turn) dispatch(this, trusted(new ProgressEvent("loadend")));
  }
  readAsArrayBuffer(blob) {
    readerReads(this, "readAsArrayBuffer", arguments, ({ _bytes }) => _bytes.slice().buffer);
  }
  readAsBinaryString(blob) {
    readerReads(this, "readAsBinaryString", arguments, ({ _bytes }) => binaryOf(_bytes));
  }
  readAsDataURL(blob) {
    readerReads(this, "readAsDataURL", arguments, ({ type, _bytes }) =>
      `data:${type || "application/octet-stream"};base64,${host("base64", shared(_bytes))}`);
  }
  readAsText(blob, label) {
    const encoding = label === undefined ? "utf-8" : String(label);
    readerReads(this, "readAsText", arguments, ({ _bytes }) => utf8.decode(_bytes, encoding));
  }
}
Object.defineProperty(FileReader.prototype.readAsText, "length", { value: 1 });
for (const name of ["readyState", "result", "error", "abort", "readAsArrayBuffer", "readAsBinaryString", "readAsDataURL",
  "readAsText"]) {
  Object.defineProperty(FileReader.prototype, name, { enumerable: true });
}
withHandlers(FileReader.prototype, ["loadstart", "progress", "load", "abort", "error", "loadend"]);
constants(FileReader, { EMPTY: READER_EMPTY, LOADING: READER_LOADING, DONE: READER_DONE });
Object.defineProperty(FileReader.prototype, Symbol.toStringTag, { value: "FileReader", configurable: true });
