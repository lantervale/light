// ---- the faces of the page's own @font-face rules, in document.fonts

// fontsOwn are those faces, by the rule each is of, as the sheets were at ownAt; fontsUsed is whether a script
// ever asked for document.fonts.
let fontsOwn = new Map(), ownAt = -1, fontsUsed = false;

const mediaMatches = (query) => !query || new MediaQueryList(token, query).matches;
// fontFacesIn are the blocks of the @font-face rules in use in a rule: itself, or those it holds.
const fontFacesIn = (text) => {
  const [head, body] = cssBlock(text);
  if (body === null || !/@font-face/i.test(text)) return [];
  if (/^@font-face$/i.test(head)) return [body];

  const [, name, when] = /^@([\w-]+)\s*(.*)$/s.exec(head) || [];
  const used = {
    media: () => mediaMatches(when),
    supports: () => host("supportsWhen", when),
    layer: () => true,
  }[(name || "").toLowerCase()];
  return used && used() ? cssParts(body).flatMap(fontFacesIn) : [];
};

const addressFrom = (address, base) => {
  try {
    return new URL(address, base || document.baseURI).href;
  } catch {
    return address;
  }
};
// ownFace is the face an @font-face gives, null for one that names no family or no file. A descriptor it gets
// wrong is as if it were not there.
const ownFace = (body, base) => {
  const said = declarations(body);
  const family = said.get("font-family"), src = said.get("src");
  if (!family || !src || !fontSources(src)) return null;

  const descriptors = {};
  for (const [key, [name, , reads]] of Object.entries(fontDescriptors)) {
    const given = (key === "stretch" && said.get("font-width")) || said.get(name);
    if (name && given !== undefined && reads(given) !== null) descriptors[key] = given;
  }
  const face = new FontFace(family.replace(/^(["'])(.*)\1$/s, "$2"), src, descriptors);
  const state = fontState(face);
  state.own = true;
  state.shown = state.family;
  state.sources = state.sources.map(({ local, address }) => (local ? { local } : { address: addressFrom(address, base) }));
  return face;
};

// ownLetter is a letter that a face has by its unicode-range.
const ownLetter = (face) => {
  if (fontCovers(face, "a")) return "a";
  return String.fromCodePoint(parseInt(fontState(face).said.unicodeRange.slice(2), 16));
};
const ownAsked = (face) => {
  const state = fontState(face);
  const files = state.sources.filter(({ local }) => !local).map(({ address }) => address);
  const italic = /^(italic|oblique)/.test(state.said.style);
  return [state.family, fontWeights(face)[0], italic, ownLetter(face), files.join("\n")];
};
// ownStatus is how far a face of the page's own is, which its promise and the events are told once it is over.
const ownStatus = (face) => {
  const state = fontState(face);
  if (state.status === "loaded" || state.status === "error") return state.status;

  const now = host("ownFontState", ...ownAsked(face));
  if (now !== "unloaded") state.status = now;
  if (now === "loaded") state.settled.done(face);
  if (now === "error") state.settled.failed(new DOMException("A network error occurred.", "NetworkError"));
  if (now === "loaded" || now === "error") fontsEnded.push(face);
  return state.status;
};
const ownLoads = (face) => {
  const state = fontState(face);
  if (ownStatus(face) !== "unloaded") return;
  state.status = "loading";
  host("ownFontLoad", ...ownAsked(face));
};
// ownLeaves parts face from its rule, which changed or is gone: it is then as one a script made, at what it was
// last known to be, as ember no longer knows it.
const ownLeaves = (face) => {
  const state = fontState(face);
  const { status } = state;
  state.own = false;
  state.again = status === "loaded";
  if (status === "loading") {
    state.status = "unloaded";
    fontStarts(face);
  }
};

// ownFaces are the faces of the rules in use, in their order. A rule that stays as it is keeps its face.
const ownFaces = () => {
  const at = host("fontRulesAt");
  if (at === ownAt) return [...fontsOwn.values()];
  ownAt = at;

  const before = fontsOwn, told = fontsEnded.length, fresh = new Set();
  fontsOwn = new Map();
  for (const [sheet, base, media, rules] of host("fontRules")) {
    if (!mediaMatches(media)) continue;
    const times = new Map();
    for (const body of rules.flatMap(fontFacesIn)) {
      const time = (times.get(body) || 0) + 1;
      times.set(body, time);
      const key = `${sheet} ${time} ${body}`;
      const face = before.get(key) || ownFace(body, base);
      if (!face) continue;
      if (!before.has(key)) fresh.add(face);
      fontsOwn.set(key, face);
    }
  }
  for (const [key, face] of before) if (!fontsOwn.has(key)) ownLeaves(face);
  // What came before a script first looked is no news.
  fresh.forEach(ownStatus);
  if (!fontsMoving) fontsEnded = fontsEnded.filter((face, i) => i < told || !fresh.has(face));
  return [...fontsOwn.values()];
};
const fontsAll = () => [...ownFaces(), ...fontsAdded];
