// ---- FontFace: a font a script makes

// fontPercent and the others are what each descriptor of an @font-face takes, as a script gives it: its text as
// it is read again, or null for what it does not take.
const fontPercent = (text) => (/^\+?(\d+\.?\d*|\.\d+)%$/.test(text) ? text : null);
const fontOverride = (text) => (/^normal$/i.test(text) ? "normal" : fontPercent(text));
const fontOneOf = (...words) => (text) => (words.includes(text.toLowerCase()) ? text.toLowerCase() : null);
// fontPair takes one or two values, each of which one does.
const fontPair = (one) => (text) => {
  const values = text.split(/\s+/);
  return values.length <= 2 && values.every(one) ? values.join(" ") : null;
};
const fontWeight = (text) => /^(normal|bold)$/i.test(text) ||
  /^\+?(\d+\.?\d*|\.\d+)$/.test(text) && Number(text) >= 1 && Number(text) <= 1000;
const fontStretches = ["normal", "ultra-condensed", "extra-condensed", "condensed", "semi-condensed", "semi-expanded",
  "expanded", "extra-expanded", "ultra-expanded"];
const fontStretch = (text) => fontStretches.includes(text.toLowerCase()) || fontPercent(text) !== null;
const fontStyle = (text) => {
  if (/^(auto|normal|italic|oblique)$/i.test(text)) return text.toLowerCase();
  const [word, ...angles] = text.split(/\s+/);
  const angled = angles.length <= 2 && angles.every((angle) => /^[+-]?(\d+\.?\d*|\.\d+)(deg|grad|rad|turn)$/i.test(angle));
  return /^oblique$/i.test(word) && angled ? text.toLowerCase() : null;
};
const fontRange = (text) => {
  const part = /^u\+([0-9a-f]{1,6}(-[0-9a-f]{1,6})?|[0-9a-f]{0,5}\?{1,6})$/i;
  const parts = text.split(",").map((range) => range.trim());
  if (!parts.every((range) => part.test(range))) return null;

  const spans = parts.map((range) => {
    const [first, last = first] = range.slice(2).split("-");
    return [parseInt(first.replaceAll("?", "0"), 16), parseInt(last.replaceAll("?", "f"), 16)];
  });
  if (!spans.every(([first, last]) => first <= last && last <= 0x10ffff)) return null;
  const hex = (point) => point.toString(16).toUpperCase();
  return spans.map(([first, last]) => `U+${hex(first)}${last > first ? `-${hex(last)}` : ""}`).join(", ");
};
// fontTags reads a list of tags of four letters, each with a value that takes gives, written again so that it
// holds nothing else. The end of text closes what is open.
const fontTags = (takes) => (text) => {
  if (/^normal$/i.test(text)) return "normal";
  const plain = text.replace(/\/\*[^]*?(\*\/|$)/g, " ").trim();
  const one = /^\s*(?:"((?:[^"\\\n]|\\.)*)(?:"|$)|'((?:[^'\\\n]|\\.)*)(?:'|$))\s*([^\s,"']*)\s*(,|$)/;
  const tags = [];
  for (let left = plain; ;) {
    const [whole, inDouble, inSingle, given, more] = one.exec(left) || [];
    if (whole === undefined) return null;
    const tag = (inDouble ?? inSingle).replace(/\\(.)/g, "$1");
    const value = takes(given.toLowerCase());
    if (!/^[ -~]{4}$/.test(tag) || value === null) return null;
    tags.push(`"${tag.replace(/["\\]/g, "\\$&")}"${value}`);
    if (!more) return tags.join(", ");
    left = left.slice(whole.length);
  }
};
const fontFeature = (value) => {
  if (value === "" || value === "on" || value === "1") return "";
  if (value === "off") return " 0";
  return /^\+?\d+$/.test(value) ? ` ${Number(value)}` : null;
};
const fontAxis = (value) => (/^[+-]?(\d+\.?\d*|\.\d+)$/.test(value) ? ` ${Number(value)}` : null);
const autoOr = (reads) => (text) => (/^auto$/i.test(text) ? "auto" : reads(text));

// fontDescriptors are those of a FontFace: the name of each in an @font-face, what it says where a script says
// nothing, and how it is read. One with no name in CSS is kept and changes nothing.
const fontDescriptors = {
  style: ["font-style", "normal", fontStyle],
  weight: ["font-weight", "normal", autoOr(fontPair(fontWeight))],
  stretch: ["font-stretch", "normal", autoOr(fontPair(fontStretch))],
  unicodeRange: ["unicode-range", "U+0-10FFFF", fontRange],
  variant: ["", "normal", (text) => (CSS.supports("font-variant", text) ? text : null)],
  featureSettings: ["font-feature-settings", "normal", fontTags(fontFeature)],
  variationSettings: ["font-variation-settings", "normal", fontTags(fontAxis)],
  display: ["font-display", "auto", fontOneOf("auto", "block", "swap", "fallback", "optional")],
  ascentOverride: ["ascent-override", "normal", fontOverride],
  descentOverride: ["descent-override", "normal", fontOverride],
  lineGapOverride: ["line-gap-override", "normal", fontOverride],
  sizeAdjust: ["size-adjust", "100%", fontPercent],
};
const notTaken = (value) => `Failed to set '${value}' as a property value.`;

// fontSources are the files a src names, in their order: each the address of one, or the local() it is, written
// again so that it holds nothing but a name. It is null for what is no src. The end of src closes what is open.
const fontSources = (src) => {
  const url = /url\(\s*(?:"([^"]*)"|'([^']*)'|([^"')]*))\s*(?:\)|$)/.source;
  const quoted = /"((?:[^"\\\n]|\\.)*)(?:"\s*(?:\)|$)|$)|'((?:[^'\\\n]|\\.)*)(?:'\s*(?:\)|$)|$)/.source;
  const named = /([\w\u0080-\uffff-]+(?:\s+[\w\u0080-\uffff-]+)*)\s*(?:\)|$)/.source;
  const hints = /((?:\s*(?:format|tech)\([^)]*\))*)\s*(,|$)/.source;
  const one = new RegExp(`^\\s*(?:${url}|local\\(\\s*(?:${quoted}|${named}))${hints}`, "i");
  const sources = [];
  for (let left = src; ;) {
    const read = one.exec(left);
    if (!read) return null;
    const [whole, double, single, bare, inDouble, inSingle, words, hinted, more] = read;
    const unread = /format\(\s*["']?(svg|embedded-opentype)/i.test(hinted);
    const name = inDouble ?? inSingle?.replace(/\\.|"/g, (part) => (part === '"' ? '\\"' : part)) ?? words;
    const local = name === undefined ? undefined : `local("${name}")`;
    if (!unread) sources.push(local ? { local } : { address: double ?? single ?? bare.trim() });
    if (!more) return sources;
    left = left.slice(whole.length);
  }
};

const cssString = (text) => `"${text.replace(/["\\]/g, "\\$&").replace(/\n/g, "\\a ")}"`;
// familyShown is a family as its FontFace says it: in quotes, where it is not a name by itself.
const familyShown = (family) => {
  const named = /^-?[a-z_\u0080-\uffff][\w\u0080-\uffff-]*$/i.test(family);
  const own = /^(serif|sans-serif|cursive|fantasy|monospace|system-ui|math|ui-[a-z-]+|inherit|initial|unset|revert|revert-layer|default)$/i;
  return named && !own.test(family) ? family : cssString(family);
};

// fontStates are what each FontFace is at, and fontsById the faces by the number the browser knows each by.
const fontStates = new WeakMap(), fontsById = new Map();
const fontState = (face) => {
  const state = fontStates.get(face);
  if (!state) throw new TypeError("Illegal invocation");
  return state;
};

const fontEnds = (face, status, why) => {
  const state = fontState(face);
  state.status = status;
  fontsById.delete(state.id);
  if (status === "loaded") {
    state.settled.done(face);
  } else {
    host("faceLost", state.id);
    state.why = why;
    state.settled.failed(why);
  }
  fontSettled(face);
};

// fontTries asks for the next file of face.
const fontTries = (face) => {
  const state = fontState(face);
  const next = state.left.shift();
  if (next) host("faceAsked", state.id, next.address);
  else fontEnds(face, "error", new DOMException("A network error occurred.", "NetworkError"));
};
// fontSeeks looks for the fonts of the machine's that face names before its files.
const fontSeeks = (face) => host("faceSought", fontState(face).id, fontSoughtRule(face));
const fontStarts = (face) => {
  const state = fontState(face);
  if (state.status !== "unloaded") return;
  state.status = "loading";
  state.left = state.sources.filter(({ local }) => !local);
  fontsChanged(face);
  if (state.sources[0]?.local) fontSeeks(face);
  else fontTries(face);
};

// faceCame is told whether the file asked for last is a font, or the machine has the one sought, and faceWanted
// that a text needs one.
const faceCame = (id, came) => {
  const face = fontsById.get(id);
  if (!face) return;
  const state = fontState(face);
  if (state.again && came) state.again = false;
  if (state.status !== "loading" && !state.again) return;
  if (came) fontEnds(face, "loaded");
  else fontTries(face);
};
const faceWanted = (id) => {
  const face = fontsById.get(id);
  if (!face) return;
  const state = fontState(face);
  if (state.again) {
    state.left = state.sources.filter(({ local }) => !local);
    fontTries(face);
  } else if (!state.own) {
    fontStarts(face);
  }
};

// fontSrc is the src of face in light's own sheet: the local() fonts it names, before and after its file.
const fontSrc = (state) => {
  const own = `url("light-font:${state.id}")`;
  const files = state.sources.map(({ local }) => local || own);
  if (!files.includes(own)) files.push(own);
  return [...new Set(files)].join(", ");
};
// fontSoughtRule is the @font-face by which the local() fonts of face are looked for.
const fontSoughtRule = (face) => {
  const state = fontState(face);
  const { weight, style } = state.said;
  const said = `font-weight: ${weight}; font-style: ${style};`;
  return `@font-face { font-family: "light-font:${state.id}"; src: ${fontSrc(state)}; ${said} }`;
};
// fontRule is the @font-face that has the page draw with face.
const fontRule = (face) => {
  const state = fontState(face);
  const said = Object.entries(fontDescriptors)
    .filter(([key, [name, plain]]) => name && state.said[key] !== plain)
    .map(([key, [name]]) => `${name}: ${state.said[key]};`);
  return `@font-face { font-family: ${cssString(state.family)}; src: ${fontSrc(state)}; ${said.join(" ")} }`;
};

class FontFace {
  constructor(family, source, descriptors = {}) {
    if (arguments.length < 2) {
      throw new TypeError(`Failed to construct 'FontFace': 2 arguments required, but only ${arguments.length} present.`);
    }
    const state = { family: String(family), status: "unloaded", sources: [], said: {}, id: host("faceMade") };
    state.shown = familyShown(state.family);
    state.loaded = new Promise((done, failed) => { state.settled = { done, failed }; });
    state.loaded.catch(() => {});
    fontStates.set(this, state);
    fontsById.set(state.id, this);

    const wrong = (why) => {
      if (state.status !== "error") fontEnds(this, "error", new DOMException(why, "SyntaxError"));
    };
    const asked = { ...descriptors };
    asked.stretch = asked.width ?? asked.stretch;
    for (const [key, [, plain, reads]] of Object.entries(fontDescriptors)) {
      const given = asked[key];
      const read = given === undefined ? plain : reads(String(given).trim());
      state.said[key] = read ?? plain;
      if (read === null) wrong(notTaken(given));
    }
    if (source instanceof ArrayBuffer || ArrayBuffer.isView(source)) {
      if (state.status === "error") return;
      if (host("faceRead", state.id, shared(bytesOf(source)))) fontEnds(this, "loaded");
      else wrong("Invalid font data in ArrayBuffer.");
      return;
    }
    const sources = fontSources(String(source));
    if (sources) state.sources = sources;
    else wrong(`The source provided ('${source}') could not be parsed as a value list.`);
  }
  get family() { return fontState(this).shown; }
  set family(value) {
    const state = fontState(this);
    state.family = state.shown = String(value);
    fontsChanged(this);
  }
  get status() {
    const state = fontState(this);
    if (state.own) return ownStatus(this);
    if (state.status === "unloaded" && host("faceNeeded", state.id)) fontStarts(this);
    return state.status;
  }
  get loaded() { return fontState(this).loaded; }
  load() {
    if (fontState(this).own) ownLoads(this);
    else fontStarts(this);
    return this.loaded;
  }
}
for (const [key, [, , reads]] of Object.entries(fontDescriptors)) {
  const descriptor = {
    get() { return fontState(this).said[key]; },
    set(value) {
      const read = reads(String(value).trim());
      if (read === null) {
        throw new DOMException(`Failed to set the '${key}' property on 'FontFace': ${notTaken(value)}`, "SyntaxError");
      }
      fontState(this).said[key] = read;
      fontsChanged(this);
    },
    enumerable: true,
    configurable: true,
  };
  Object.defineProperty(FontFace.prototype, key, descriptor);
  if (key === "stretch") Object.defineProperty(FontFace.prototype, "width", descriptor);
}

class FontFaceSetLoadEvent extends Event {
  constructor(type, init) {
    super(type, init = eventInit(init, arguments));
    define(this, { fontfaces: Object.freeze([...(init.fontfaces || [])]) });
  }
}
for (const Class of [FontFace, FontFaceSetLoadEvent]) {
  Object.defineProperty(Class.prototype, Symbol.toStringTag, { value: Class.name, configurable: true });
}
define(window, { FontFace, FontFaceSetLoadEvent });
