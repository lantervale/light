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

const facesNamed = (family, faces) => {
  const name = family.toLowerCase();
  return faces.filter((face) => fontState(face).family.toLowerCase() === name);
};
// fontWeights are the least and the most weight of face.
const fontWeights = (face) => {
  const number = (word) => ({ normal: 400, auto: 400, bold: 700 }[word.toLowerCase()] || Number(word));
  const [least, most = least] = fontState(face).said.weight.split(" ").map(number);
  return [least, most];
};
// fontAway is how far the weight of face is from the one asked for, as CSS has it: the side it looks at first is
// nearer than the whole of the other.
const fontAway = (face, weight) => {
  const [least, most] = fontWeights(face);
  const lighter = weight - most, heavier = least - weight, far = 1000;
  if (lighter <= 0 && heavier <= 0) return 0;
  if (weight < 400) return lighter > 0 ? lighter : far + heavier;
  if (weight > 500) return heavier > 0 ? heavier : far + lighter;
  if (lighter > 0) return far + lighter;
  return least <= 500 ? heavier : 2 * far + heavier;
};
// fontWidths are font-stretch's words in percents, and fontAside how far the width of face is from the normal one:
// a narrower one is nearer than any wider.
const fontWidths = {
  "ultra-condensed": 50, "extra-condensed": 62.5, condensed: 75, "semi-condensed": 87.5, normal: 100, auto: 100,
  "semi-expanded": 112.5, expanded: 125, "extra-expanded": 150, "ultra-expanded": 200,
};
const fontAside = (face) => {
  const percents = (word) => fontWidths[word.toLowerCase()] ?? parseFloat(word);
  const [least, most = least] = fontState(face).said.stretch.split(" ").map(percents);
  if (least <= 100 && most >= 100) return 0;
  return most < 100 ? 100 - most : 100 + least;
};
// nearest are those of faces that away puts nearest.
const nearest = (faces, away) => {
  const least = Math.min(...faces.map(away));
  return faces.filter((face) => away(face) === least);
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

// fontsFor are the faces that text is drawn with in a font: of each of its families, those of its style
// whose weight is nearest and which have a letter of it. families are those of its families that scripts gave
// any face.
const fontsFor = (font, text) => {
  const { families, weight, italic } = host("fontRead", font);
  const faces = [], known = [], all = fontsAll();
  for (const family of families) {
    const named = facesNamed(family, all);
    if (named.length === 0) continue;
    if (named.some((face) => fontsAdded.has(face))) known.push(family);
    const wide = nearest(named, fontAside);
    const styled = nearest(wide, (face) => (/^(italic|oblique)/.test(fontState(face).said.style) === italic ? 0 : 1));
    const weighed = nearest(styled, (face) => fontAway(face, weight));
    faces.push(...weighed.filter((face) => fontCovers(face, text)));
  }
  return { faces, families: known };
};

// FontFaceSet is document.fonts: the faces of the page's own rules, then those
// scripts gave it, whether the fonts of the page have come, asking for those a
// text needs, and the events of their loading.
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
  get size() { return fontsAll().length; }
  add(face) {
    if (!(face instanceof FontFace)) {
      throw new TypeError("Failed to execute 'add' on 'FontFaceSet': parameter 1 is not of type 'FontFace'.");
    }
    if (!fontsAdded.has(face) && !ownFaces().includes(face)) {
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
    const there = (face) => (fontState(face).own ? face.status !== "error" : face.status === "loaded");
    return faces.every(there) && host("fontsCheck", font, text, families.join("\n"));
  }
  load(font, text = " ") {
    font = String(font);
    text = String(text);
    try {
      const { faces, families } = fontsFor(font, text);
      const loaded = Promise.all(faces.map((face) => face.load()));
      const there = families.join("\n");
      if (host("fontsLoad", font, text, there)) return loaded;
      // Who asked hears of a lost font once the others came: until then nobody handles it, which the page is not told.
      loaded.catch(() => {});
      return new Promise((resolve) => {
        fontLoads.push({ font, text, there, resolve: () => resolve(loaded) });
      });
    } catch (error) {
      return Promise.reject(error);
    }
  }
  forEach(act, self) { for (const face of fontsAll()) act.call(self, face, face, this); }
  has(face) { return fontsAll().includes(face); }
  values() { return new Set(fontsAll()).values(); }
  keys() { return this.values(); }
  entries() { return new Set(fontsAll()).entries(); }
  [Symbol.iterator]() { return this.values(); }
}
withHandlers(FontFaceSet.prototype, ["loading", "loadingdone", "loadingerror"]);

const fontSet = new FontFaceSet();
let fontsReady = null, fontLoads = [], fontsMoving = false;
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
  fontsMoving = true;
  if (fontsUsed && loading === 0 && was > 0) ownFaces();
  fontsOwn.forEach(ownStatus);
  fontsMoving = false;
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

Object.defineProperty(Document.prototype, "fonts", { get() { fontsUsed = true; return fontSet; }, configurable: true });
define(window, { FontFaceSet });
