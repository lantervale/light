// ---- document.fonts: the fonts the page's text waits for

// fontsAdded are the faces scripts gave document.fonts, and fontsEnded those of them that came, or did not,
// since it last said so. fontsSought are the faces whose local() fonts are looked for.
const fontsAdded = new Set(), fontsSought = new Set();
let fontsEnded = [];

// fontsTold has the page draw with the faces added as they now are.
const fontsTold = () => {
  const loading = [...fontsAdded].filter((face) => face.status === "loading").length;
  const rules = [...Array.from(fontsAdded, fontRule), ...Array.from(fontsSought, fontSoughtRule)];
  host("facesAdded", rules.join("\n"), loading);
};
const fontsChanged = (face) => { if (fontsAdded.has(face)) fontsTold(); };
const fontSettled = (face) => {
  if (!fontsAdded.has(face)) return;
  fontsEnded.push(face);
  fontsTold();
};

const facesNamed = (family) => [...fontsAdded].filter((face) => fontState(face).family === family);

// fontsFor are the faces added that a font is drawn with: of its first family that has any, those of its style
// whose weight is nearest.
const fontsFor = (font) => {
  const { families, weight, italic } = host("fontRead", font);
  const faces = families.map(facesNamed).find((some) => some.length > 0) || [];
  const styled = faces.filter((face) => /^(italic|oblique)/.test(face.style) === italic);
  const away = (face) => {
    const ends = face.weight.split(" ").map((word) => ({ normal: 400, auto: 400, bold: 700 }[word.toLowerCase()] || Number(word)));
    const [least, most = least] = ends;
    return Math.max(least - weight, weight - most, 0);
  };
  const some = styled.length > 0 ? styled : faces;
  const nearest = Math.min(...some.map(away));
  return some.filter((face) => away(face) === nearest);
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
      fontsTold();
    }
    return this;
  }
  delete(face) {
    const had = fontsAdded.delete(face);
    if (had) fontsTold();
    return had;
  }
  clear() {
    fontsAdded.clear();
    fontsTold();
  }
  check(font, text = " ") {
    font = String(font);
    text = String(text);
    const faces = fontsFor(font);
    if (faces.some((face) => face.status === "error")) return false;
    if (host("fontsCheck", font, text, "")) return true;

    // A face that is loaded is there, though no text has asked for it yet.
    const loaded = faces.length > 0 && faces.every((face) => face.status === "loaded");
    return loaded && host("fontsCheck", font, text, fontState(faces[0]).family);
  }
  load(font, text = " ") {
    font = String(font);
    text = String(text);
    try {
      if (host("fontsLoad", font, text)) return fontsLoaded(font);
    } catch (error) {
      return Promise.reject(error);
    }
    return new Promise((resolve) => { fontLoads.push({ font, text, resolve }); });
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
// fontsLoaded is what a load() of font comes to: its faces, or why one of them has no font.
const fontsLoaded = (font) => Promise.all(fontsFor(font).map((face) => face.loaded));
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
    if (loading > 0 && !host("fontsCheck", asked.font, asked.text, "")) return true;
    asked.resolve(fontsLoaded(asked.font));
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
