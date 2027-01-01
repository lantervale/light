// ---- document.fonts: the fonts the page's text waits for

// fontsAdded are the faces scripts gave document.fonts, fontsComing those of them on their way, and fontsEnded
// those that came, or did not, since it last said so.
const fontsAdded = new Set(), fontsComing = new Set();
let fontsEnded = [];

// fontsChanged has the page draw with face as it now is, where it is added.
const fontsChanged = (face) => {
  const state = fontState(face);
  const added = fontsAdded.has(face);
  if (added && state.status === "loading") fontsComing.add(face);
  else fontsComing.delete(face);
  host("faceShown", state.id, added ? fontRule(face) : "", fontsComing.size);
};
const fontSettled = (face) => {
  if (!fontsAdded.has(face)) return;
  fontsEnded.push(face);
  fontsChanged(face);
};

const facesNamed = (family) => {
  const name = family.toLowerCase();
  return [...fontsAdded].filter((face) => fontState(face).family.toLowerCase() === name);
};
// fontAway is how far the weight of face is from the one asked for, as CSS has it: the side it looks at first is
// nearer than the whole of the other.
const fontAway = (face, weight) => {
  const number = (word) => ({ normal: 400, auto: 400, bold: 700 }[word.toLowerCase()] || Number(word));
  const [least, most = least] = fontState(face).said.weight.split(" ").map(number);
  const lighter = weight - most, heavier = least - weight, far = 1000;
  if (lighter <= 0 && heavier <= 0) return 0;
  if (weight < 400) return lighter > 0 ? lighter : far + heavier;
  if (weight > 500) return heavier > 0 ? heavier : far + lighter;
  if (lighter > 0) return far + lighter;
  return least <= 500 ? heavier : 2 * far + heavier;
};
// fontCovers reports whether a letter of text is in the unicode-range of face.
const fontCovers = (face, text) => {
  const spans = fontState(face).said.unicodeRange.split(", ").map((range) => {
    const [first, last = first] = range.slice(2).split("-").map((point) => parseInt(point, 16));
    return [first, last];
  });
  const points = Array.from(text, (letter) => letter.codePointAt(0));
  return points.some((point) => spans.some(([first, last]) => point >= first && point <= last));
};

// fontsFor are the faces added that text is drawn with in a font: of each of its families, those of its style
// whose weight is nearest and which have a letter of it. families are those of its families that have any face.
const fontsFor = (font, text) => {
  const { families, weight, italic } = host("fontRead", font);
  const faces = [], known = [];
  for (const family of families) {
    const named = facesNamed(family);
    if (named.length === 0) continue;
    known.push(family);
    const styled = named.filter((face) => /^(italic|oblique)/.test(fontState(face).said.style) === italic);
    const some = styled.length > 0 ? styled : named;
    const nearest = Math.min(...some.map((face) => fontAway(face, weight)));
    faces.push(...some.filter((face) => fontAway(face, weight) === nearest && fontCovers(face, text)));
  }
  return { faces, families: known };
};

// FontFaceSet is document.fonts as far as light has it: the faces scripts
// gave it, whether the fonts of the page have come, asking for those a text
// needs, and the events of their loading. It does not list those of the
// page's own sheets.
class FontFaceSet extends EventTarget {
  get status() { return host("fontsLoading") > 0 ? "loading" : "loaded"; }
  get ready() {
    const pending = host("fontsLoading") > 0 || fontsEnded.length > 0;
    if (fontsReady && fontsReady.settled && pending) fontsReady = null;
    if (!fontsReady) {
      let done;
      const promise = new Promise((resolve) => { done = resolve; });
      fontsReady = { promise, done, settled: false };
      if (!pending) settleFonts();
    }
    return fontsReady.promise;
  }
  get size() { return fontsAdded.size; }
  add(face) {
    if (!(face instanceof FontFace)) {
      throw new TypeError("Failed to execute 'add' on 'FontFaceSet': parameter 1 is not of type 'FontFace'.");
    }
    if (!fontsAdded.has(face)) {
      fontsAdded.add(face);
      fontsChanged(face);
    }
    return this;
  }
  delete(face) {
    const had = fontsAdded.delete(face);
    if (had) fontsChanged(face);
    return had;
  }
  clear() {
    for (const face of [...fontsAdded]) this.delete(face);
  }
  check(font, text = " ") {
    font = String(font);
    text = String(text);
    const { faces, families } = fontsFor(font, text);
    return faces.every((face) => face.status === "loaded") && host("fontsCheck", font, text, families.join("\n"));
  }
  load(font, text = " ") {
    font = String(font);
    text = String(text);
    try {
      const { faces, families } = fontsFor(font, text);
      const loaded = Promise.all(faces.map((face) => face.load()));
      const there = families.join("\n");
      if (host("fontsLoad", font, text, there)) return loaded;
      return new Promise((resolve) => {
        fontLoads.push({ font, text, there, resolve: () => resolve(loaded) });
      });
    } catch (error) {
      return Promise.reject(error);
    }
  }
  forEach(act, self) { for (const face of fontsAdded) act.call(self, face, face, this); }
  has(face) { return fontsAdded.has(face); }
  values() { return fontsAdded.values(); }
  keys() { return this.values(); }
  entries() { return fontsAdded.entries(); }
  [Symbol.iterator]() { return this.values(); }
}
withHandlers(FontFaceSet.prototype, ["loading", "loadingdone", "loadingerror"]);

const fontSet = new FontFaceSet();
let fontsReady = null, fontLoads = [];
const fontsSay = (type, fontfaces) => dispatch(fontSet, trusted(new FontFaceSetLoadEvent(type, { fontfaces })));
const settleFonts = () => {
  if (fontsReady && !fontsReady.settled) {
    fontsReady.settled = true;
    fontsReady.done(fontSet);
  }
};

// fontsMoved is told how many fonts are on their way, each frame that
// one is or that the last has just landed: a load() asked for settles
// once its faces are there, or once nothing more is on its way.
const fontsMoved = (loading, was) => {
  if (loading > 0 && was === 0) {
    if (fontsReady && fontsReady.settled) fontsReady = null;
    fontsSay("loading", []);
  }
  fontLoads = fontLoads.filter((asked) => {
    if (loading > 0 && !host("fontsCheck", asked.font, asked.text, asked.there)) return true;
    asked.resolve();
    return false;
  });
  if (loading === 0) {
    const ended = fontsEnded;
    fontsEnded = [];
    if (was === 0 && ended.length > 0) fontsSay("loading", []);
    if (was > 0 || ended.length > 0) {
      const lost = ended.filter((face) => face.status === "error");
      fontsSay("loadingdone", ended.filter((face) => face.status === "loaded"));
      if (lost.length > 0) fontsSay("loadingerror", lost);
    }
    settleFonts();
  }
  return fontLoads.length;
};

Object.defineProperty(Document.prototype, "fonts", { get() { return fontSet; }, configurable: true });
define(window, { FontFaceSet });
