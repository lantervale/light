// ---- stylesheets: the CSS object model over the sheets light keeps

// sheetHost is host for a sheet's operations: what light refuses of a
// rule or of a place is thrown as the DOMException browsers throw. All
// but a read of the rules may change a computed style, which is then
// read again (valuesOf).
const sheetHost = (...args) => {
  try {
    return light(...args);
  } catch (error) {
    const named = /^(SyntaxError|IndexSizeError|InvalidStateError|HierarchyRequestError): (.*)$/s.exec(error.message);
    if (named) throw new DOMException(named[2], named[1]);
    throw error;
  } finally {
    if (args[0] !== "sheetRules") bag.version++;
  }
};

// cssParts cuts the text of a block into what stands at its top level:
// rules, each ending with its } or its ;.
const cssParts = (text) => {
  const parts = [];
  let depth = 0, quote = "", start = 0;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quote) {
      if (c === "\\") i++;
      else if (c === quote) quote = "";
    } else if (c === '"' || c === "'") quote = c;
    else if (c === "/" && text[i + 1] === "*") {
      const end = text.indexOf("*/", i + 2);
      i = end < 0 ? text.length : end + 1;
    } else if (c === "{" || c === "(" || c === "[") depth++;
    else if (c === "}" || c === ")" || c === "]") {
      depth--;
      if (depth === 0 && c === "}") {
        parts.push(text.slice(start, i + 1).trim());
        start = i + 1;
      }
    } else if (c === ";" && depth === 0) {
      const part = text.slice(start, i + 1).trim();
      if (part.startsWith("@")) parts.push(part);
      start = i + 1;
    }
  }
  return parts;
};
// nestedParts are the parts of a style rule's body in order: each rule
// nested in it, and each run of declarations between them.
const nestedParts = (text) => {
  const parts = [];
  let depth = 0, quote = "", start = 0, run = "";
  const flushRun = () => {
    if (run) parts.push({ kind: "declarations", text: run });
    run = "";
  };
  const rule = (end) => {
    flushRun();
    parts.push({ kind: "rule", text: text.slice(start, end).trim() });
    start = end;
  };
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quote) {
      if (c === "\\") i++;
      else if (c === quote) quote = "";
    } else if (c === "\\") i++;
    else if (c === '"' || c === "'") quote = c;
    else if (c === "/" && text[i + 1] === "*") {
      const end = text.indexOf("*/", i + 2);
      i = end < 0 ? text.length : end + 1;
    } else if (c === "{" || c === "(" || c === "[") depth++;
    else if (c === "}" || c === ")" || c === "]") {
      depth--;
      if (depth === 0 && c === "}") rule(i + 1);
    } else if (c === ";" && depth === 0) {
      const part = text.slice(start, i + 1).trim();
      if (part.startsWith("@")) rule(i + 1);
      else {
        if (part) run = run ? `${run} ${part}` : part;
        start = i + 1;
      }
    }
  }
  const tail = text.slice(start).trim();
  if (tail) run = run ? `${run} ${tail};` : `${tail};`;
  flushRun();
  return parts;
};
const closers = { "{": "}", "(": ")", "[": "]" };

// cssClosed is a text with what it leaves open at its end closed, as CSS
// reads it: a string, a comment, and each bracket.
const cssClosed = (text) => {
  const open = [];
  let quote = "";
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (c === "\\") {
      i++;
      if (quote && i === text.length) text = text.slice(0, -1);
    } else if (quote) {
      if (c === quote) quote = "";
    } else if (c === '"' || c === "'") quote = c;
    else if (c === "/" && text[i + 1] === "*") {
      const end = text.indexOf("*/", i + 2);
      if (end < 0) text = text.slice(0, i);
      else i = end + 1;
    } else if (closers[c]) open.push(closers[c]);
    else if (c === open.at(-1)) open.pop();
  }

  return text + quote + open.reverse().join("");
};

const cssComment = String.raw`\/\*(?:[^*]|\*(?!\/))*\*\/`;
const leadingComments = new RegExp(String.raw`^(?:\s|${cssComment})+`);
const onlyComments = new RegExp(String.raw`^(?:\s*${cssComment}\s*)+;$`);

// givenParts are the parts of a text that a script gives as one rule,
// closed, and without the comments around them.
const givenParts = (text) => {
  const parts = nestedParts(cssClosed(text)).filter((part) => !onlyComments.test(part.text));

  return parts.map(({ kind, text }) => ({ kind, text: text.replace(leadingComments, "") }));
};

// endsUnblocked finds a rule that has no block, and that a script may
// leave without its semicolon.
const endsUnblocked = /^@(import|namespace|layer)(?![\w-])[^{]*$/i;

// cssBlock is a rule's text as what stands before its block and what
// the block holds, the whole text and null for a rule without one.
const cssBlock = (text) => {
  let quote = "";
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quote) {
      if (c === "\\") i++;
      else if (c === quote) quote = "";
    } else if (c === "\\") i++;
    else if (c === '"' || c === "'") quote = c;
    else if (c === "/" && text[i + 1] === "*") {
      const end = text.indexOf("*/", i + 2);
      i = end < 0 ? text.length : end + 1;
    } else if (c === "{") return [text.slice(0, i).trim(), text.slice(i + 1, text.lastIndexOf("}"))];
  }
  return [text.trim(), null];
};

const STYLE_RULE = 1, IMPORT_RULE = 3, MEDIA_RULE = 4, FONT_FACE_RULE = 5, KEYFRAMES_RULE = 7,
  NAMESPACE_RULE = 10, SUPPORTS_RULE = 12;

// A rule keeps its text, and reads it only when a script asks for a
// part of it. One that changes writes its text back to its sheet.
class CSSRule {
  constructor(key, text, sheet, parent) {
    if (key !== token) illegal();
    this._text = text;
    this._sheet = sheet;
    this._parent = parent || null;
  }
  get cssText() { return this._text; }
  set cssText(_) {}
  get parentStyleSheet() { return this._sheet; }
  get parentRule() { return this._parent; }
  get type() { return 0; }
  // _changed has the rule's text, and those of the rules it stands in,
  // say what the rule now is.
  _changed(text) {
    this._text = text;
    if (this._parent) this._parent._rewrite();
    else if (this._sheet) this._sheet._rewrite(this);
  }
  // _refresh gives the rule its text as light now writes it.
  _refresh(text) { this._text = text; }
  // _isRun reports whether the rule is a run of declarations.
  get _isRun() { return false; }
}
define(CSSRule, { STYLE_RULE, IMPORT_RULE, MEDIA_RULE, FONT_FACE_RULE, KEYFRAMES_RULE, NAMESPACE_RULE, SUPPORTS_RULE });

// ruleStyle is the declarations of a rule as scripts write them:
// rule.style.color, rule.style.setProperty(…), rule.style.cssText.
// A checked one holds properties, whose values it checks; a font
// face's holds descriptors.
const ruleStyle = (rule, read, write, checked) => {
  const view = (act) => {
    const map = declarations(read());
    return act({
      map,
      checked,
      write() { write(Array.from(map, ([name, value]) => `${name}: ${value};`).join(" ")); },
    });
  };
  return new Proxy({}, {
    get(_, name) {
      if (name === Symbol.iterator) return () => view((s) => declaredNames(s)).values();
      if (typeof name !== "string") return undefined;
      if (name === "cssText") return view(cssTextOf);
      if (name === "length") return view((s) => declaredNames(s).length);
      if (name === "parentRule") return rule;
      if (/^\d+$/.test(name)) return view((s) => styleMethods.item(s, Number(name)));
      if (name in styleMethods) return (...args) => view((s) => styleMethods[name](s, ...args));
      return view((s) => styleMethods.getPropertyValue(s, name === "cssFloat" ? "float" : name));
    },
    set(_, name, value) {
      if (typeof name !== "string") return true;
      if (name === "cssText") write(String(value));
      else view((s) => styleMethods.setProperty(s, name === "cssFloat" ? "float" : name, value));
      return true;
    },
    has: checked ? styleHas : (_, name) => typeof name === "string",
  });
};

// opensSheet finds a rule that stands in a sheet alone, before its others.
const opensSheet = /^@(import|namespace)(?![\w-])/i;

// A grouping rule holds rules: @media, @supports, @layer, @container,
// and a style rule with rules nested in it.
class CSSGroupingRule extends CSSRule {
  // cssRules are the rules the block holds, as light writes them, and
  // the runs of declarations between them, each a CSSNestedDeclarations,
  // or in an @function rule a CSSFunctionDeclarations.
  get cssRules() {
    if (!this._rules) this._rules = CSSRuleList.from(this._children().map((part) => this._ruleOf(part)));
    return this._rules;
  }
  _ruleOf(part) {
    if (part.kind === "rule") return ruleOf(part.text, this._sheet, this);
    const Run = this._ofFunction() ? CSSFunctionDeclarations : CSSNestedDeclarations;

    return new Run(token, part.text, this._sheet, this);
  }
  // _ofFunction reports whether the rule stands in an @function rule, or
  // is one.
  _ofFunction() { return Boolean(this._parent) && this._parent._ofFunction(); }
  // _takesRun reports whether text holds a declaration the rule takes.
  _takesRun(text) {
    if (this._ofFunction()) return functionDeclarations(text).size > 0;
    return Array.from(declarations(text)).some(([name, value]) => declared(name, unmarked(value)) !== null);
  }
  // _children are the parts of the block the rules held are read from.
  _children() {
    const parts = nestedParts(cssBlock(this._text)[1] || "");

    return parts.filter((part) => !opensSheet.test(part.text));
  }
  // _holdsRuns reports whether a run of declarations may stand among
  // the rules held: in a group rule nested in a style rule.
  _holdsRuns() { return Boolean(this._parent); }
  // _refresh gives the rule its text as light now writes it, and the
  // rules held theirs, kept when they match it in order, a run of
  // declarations emptied by a script kept without a text; read again
  // otherwise.
  _refresh(text) {
    this._text = text;
    const held = this._rules;
    if (!held) return;
    const fresh = this._children();
    let i = 0, lastRun = false;
    for (const [at, rule] of held.entries()) {
      const run = rule._isRun;
      if (run && rule._text.trim() === "") continue;
      if (run && (i >= fresh.length || fresh[i].kind !== "declarations") && (lastRun || this._absorbs(at))) continue;
      if (i >= fresh.length || (fresh[i].kind === "declarations") !== run) {
        this._rules = null;
        return;
      }
      rule._refresh(fresh[i].text);
      lastRun = run;
      i++;
    }
    if (i !== fresh.length) this._rules = null;
  }
  // _absorbs reports whether a run of declarations held at the place at
  // is written into what stands before it: light writes two runs that
  // follow each other as one, and a style rule's first among its own.
  _absorbs(_) { return false; }
  _changed(text) {
    super._changed(text);
    this._refresh(this._text);
  }
  get conditionText() { return cssBlock(this._text)[0].replace(/^@[\w-]+\s*/, ""); }
  // insertRule puts a rule, or a run of declarations, among the rules
  // held; one light then drops as none was not inserted, a SyntaxError.
  insertRule(text, index = 0) {
    const rules = this.cssRules;
    if (index < 0 || index > rules.length) throw new DOMException("The index is out of range.", "IndexSizeError");
    const [part, ...rest] = givenParts(String(text));
    if (part && opensSheet.test(part.text)) {
      throw new DOMException("An @import or an @namespace stands in no other rule.", "HierarchyRequestError");
    }
    const ended = part && !this._holdsRuns() && endsUnblocked.test(part.text);
    const run = part && part.kind === "declarations" && !ended;
    const taken = run && this._takesRun(part.text);
    if (!part || run && (!this._holdsRuns() || !taken) || this._refusesAfterARule(rest)) {
      throw new DOMException(`Failed to parse the rule '${text}'.`, "SyntaxError");
    }
    const rule = this._ruleOf(part);
    if (rule instanceof CSSStyleRule && !rule._reads(rule.selectorText)) {
      throw new DOMException(`Failed to parse the rule '${text}'.`, "SyntaxError");
    }
    rules.splice(index, 0, rule);
    const held = rules.length;
    this._rewrite();
    if (this.cssRules.length !== held) throw new DOMException(`Failed to parse the rule '${text}'.`, "SyntaxError");
    return index;
  }
  // _refusesAfterARule reports whether the parts that follow the rule a
  // script gives have it refused: any at all, and in a style rule those
  // alone that are rules or declarations themselves.
  _refusesAfterARule(rest) {
    if (!this._holdsRuns()) return rest.length > 0;

    return rest.some((part) => part.kind === "rule" || this._takesRun(part.text));
  }
  deleteRule(index) {
    const rules = this.cssRules;
    if (index < 0 || index >= rules.length) throw new DOMException("The index is out of range.", "IndexSizeError");
    rules.splice(index, 1);
    this._rewrite();
  }
  _rewrite() {
    this._changed(`${cssBlock(this._text)[0]} { ${this.cssRules.map((rule) => rule.cssText).join(" ")} }`);
  }
}
class CSSConditionRule extends CSSGroupingRule {}

// A style rule holds its own declarations and, as light writes it, the
// rules nested in it, each on a line of its own: the parts of its body.
class CSSStyleRule extends CSSGroupingRule {
  get type() { return STYLE_RULE; }
  get _parts() { return nestedParts(cssBlock(this._text)[1] || ""); }
  // _lead is the rule's own declarations: its whole body when nothing
  // is nested in it, else the body's first part when that is one of
  // declarations.
  get _lead() {
    const body = cssBlock(this._text)[1];
    if (body === null) return "";
    const parts = this._parts;
    if (!parts.some((part) => part.kind === "rule")) return body;
    return parts.length && parts[0].kind === "declarations" ? parts[0].text : "";
  }
  // _nested are the body's parts after the rule's own declarations.
  get _nested() {
    const parts = this._parts;
    if (!parts.some((part) => part.kind === "rule")) return [];
    return parts.slice(parts.length && parts[0].kind === "declarations" ? 1 : 0);
  }
  // cssText is the rule's selector and its declarations as its style
  // serializes them, those ui refused left out; a rule with rules
  // nested in it is written as light writes it, each on its own line.
  get cssText() {
    if (this.cssRules.length) return this._text;
    const declared = this.style.cssText;
    const inside = declared ? ` ${declared} ` : " ";
    return `${cssBlock(this._text)[0]} {${inside}}`;
  }
  set cssText(_) {}
  get selectorText() { return cssBlock(this._text)[0]; }
  // A text that is no selector changes nothing, and says nothing.
  set selectorText(selector) {
    const written = String(selector).trim();
    if (written === "" || !this._reads(written)) return;

    this._changed(`${written} { ${cssBlock(this._text)[1] || ""} }`);
  }
  // _reads reports whether a text is a selector that the rule may have.
  _reads(text) { return !this._sheet || sheetHost("readsSelector", this._sheet._id, text, this._isNested()); }
  // _isNested reports whether the rule stands in a style rule or in an
  // @scope, however far up.
  _isNested() {
    for (let rule = this._parent; rule; rule = rule._parent) {
      if (rule instanceof CSSStyleRule || rule instanceof CSSScopeRule) return true;
    }
    return false;
  }
  get style() {
    if (!this._style) this._style = ruleStyle(this, () => this._lead, (body) => this._restyle(body), true);
    return this._style;
  }
  set style(text) { this.style.cssText = text; }
  // _restyle gives the rule its own declarations, the rules nested in
  // it kept; a rule written among the declarations is none of them.
  _restyle(body) {
    const own = nestedParts(body).filter((part) => part.kind === "declarations").map((part) => part.text);
    const rest = this._nested.map((part) => part.text);
    this._changed(`${cssBlock(this._text)[0]} { ${[...own, ...rest].join(" ")} }`);
  }
  _children() { return this._nested; }
  _holdsRuns() { return true; }
  _absorbs(at) { return at === 0; }
  get cssRules() {
    if (!this._rules) this._rules = CSSRuleList.from(this._children().map((part) => this._ruleOf(part)));
    return this._rules;
  }
  _rewrite() {
    const inside = [this._lead, ...this.cssRules.map((rule) => rule.cssText)].filter(Boolean).join(" ");
    this._changed(`${cssBlock(this._text)[0]} { ${inside} }`);
  }
}

// The declarations of a style rule that stand after a rule nested in
// it: a rule of their own, of the style rule's selectors.
class CSSNestedDeclarations extends CSSRule {
  get _isRun() { return true; }
  get cssText() { return this._text; }
  set cssText(_) {}
  get style() {
    if (!this._style) this._style = ruleStyle(this, () => this._text, (body) => this._changed(body), true);
    return this._style;
  }
  set style(text) { this.style.cssText = text; }
}
class MediaList extends Array {
  static get [Symbol.species]() { return Array; }
  static of(text, write) {
    const list = new MediaList();
    for (const medium of String(text).split(",").map((m) => m.trim()).filter(Boolean)) list.push(medium);
    list._write = write;
    return list;
  }
  get mediaText() { return this.join(", "); }
  set mediaText(text) { if (this._write) this._write(String(text)); }
  item(i) { return this[i] === undefined ? null : this[i]; }
  appendMedium(medium) { if (!this.includes(medium)) this.mediaText = this.concat(medium).join(", "); }
  deleteMedium(medium) { this.mediaText = this.filter((m) => m !== medium).join(", "); }
  toString() { return this.mediaText; }
}
class CSSMediaRule extends CSSConditionRule {
  get type() { return MEDIA_RULE; }
  get media() {
    return MediaList.of(this.conditionText, (text) => {
      this._changed(`@media ${text} { ${cssBlock(this._text)[1] || ""} }`);
    });
  }
}
class CSSSupportsRule extends CSSConditionRule {
  get type() { return SUPPORTS_RULE; }
}
class CSSContainerRule extends CSSConditionRule {}
// A scope rule's rules apply from the elements its start matches down to
// those its end does.
class CSSScopeRule extends CSSGroupingRule {
  get start() { return this._limits()[0]; }
  get end() { return this._limits()[1]; }
  get cssText() {
    const [start, end] = this._limits();
    const from = start === null ? "" : ` (${start})`;
    const to = end === null ? "" : ` to (${end})`;
    const inside = this.cssRules.map((rule) => `  ${rule.cssText}\n`).join("");
    return `@scope${from}${to} {\n${inside}}`;
  }
  set cssText(_) {}
  _holdsRuns() { return true; }
  // _limits are the selectors of its start and of its end, null for none.
  _limits() { return host("scopeLimits", this.conditionText, this._isInStyleRule()); }
  _isInStyleRule() {
    for (let rule = this._parent; rule; rule = rule._parent) {
      if (rule instanceof CSSScopeRule) return false;
      if (rule instanceof CSSStyleRule) return true;
    }
    return false;
  }
}
class CSSLayerBlockRule extends CSSGroupingRule {
  get name() { return this.conditionText; }
}
class CSSLayerStatementRule extends CSSRule {
  get nameList() { return this._text.replace(/^@layer\s*|;$/g, "").split(",").map((name) => name.trim()); }
}
class CSSKeyframesRule extends CSSGroupingRule {
  get type() { return KEYFRAMES_RULE; }
  get name() { return this.conditionText; }
}
class CSSFontFaceRule extends CSSRule {
  get type() { return FONT_FACE_RULE; }
  get style() {
    return ruleStyle(this, () => cssBlock(this._text)[1] || "",
      (body) => this._changed(`@font-face { ${body} }`));
  }
}
// tryProperties are the properties an @position-try rule takes: the
// insets, the margins, the sizes, the self-alignment, position-anchor and
// position-area. It drops every other.
const tryProperties = new Set([
  "margin", "margin-top", "margin-right", "margin-bottom", "margin-left",
  "margin-block", "margin-block-start", "margin-block-end",
  "margin-inline", "margin-inline-start", "margin-inline-end",
  "inset", "top", "left", "right", "bottom",
  "inset-block", "inset-block-start", "inset-block-end",
  "inset-inline", "inset-inline-start", "inset-inline-end",
  "width", "height", "min-width", "max-width", "min-height", "max-height",
  "block-size", "min-block-size", "max-block-size",
  "inline-size", "min-inline-size", "max-inline-size",
  "place-self", "align-self", "justify-self",
  "position-anchor", "position-area",
]);

// tryDeclarations is the text of an @position-try rule's block with only
// the declarations it takes, none of them !important.
const tryDeclarations = (text) => {
  const taken = Array.from(declarations(text))
    .filter(([name, value]) => tryProperties.has(name) && !/!\s*important$/i.test(value));
  const written = taken.map(([name, value]) => `${name}: ${value};`);
  return written.join(" ");
};

class CSSPositionTryDescriptors {}

// tryStyle is the declarations of an @position-try rule as scripts write
// them: those it takes, read and set by their names and camel case
// names; the others are not there.
const tryStyle = (rule, read, write) => {
  const style = ruleStyle(rule, () => tryDeclarations(read()), (body) => write(tryDeclarations(body)));
  const takes = (name) => tryProperties.has(kebab(name));

  return new Proxy(Object.create(CSSPositionTryDescriptors.prototype), {
    get(_, name) {
      if (typeof name !== "string") return undefined;
      if (name === "setProperty") {
        return (property, ...rest) => (takes(String(property)) ? style.setProperty(property, ...rest) : undefined);
      }
      if (name in styleMethods || name === "cssText" || name === "length" || name === "parentRule") return style[name];
      return takes(name) ? style[name] : undefined;
    },
    set(_, name, value) {
      if (typeof name !== "string") return true;
      if (name === "cssText" || takes(name)) style[name] = value;
      return true;
    },
    has(_, name) { return typeof name === "string" && takes(name); },
  });
};

class CSSPositionTryRule extends CSSRule {
  get name() { return cssBlock(this._text)[0].replace(/^@position-try\s*/i, ""); }
  get cssText() {
    const [head, body] = cssBlock(this._text);
    const kept = tryDeclarations(body || "");
    const inside = kept ? ` ${kept} ` : " ";
    return `${head} {${inside}}`;
  }
  get style() {
    if (!this._style) {
      this._style = tryStyle(this, () => cssBlock(this._text)[1] || "",
        (body) => this._changed(`${cssBlock(this._text)[0]} { ${body} }`));
    }
    return this._style;
  }
}

class CSSImportRule extends CSSRule {
  get type() { return IMPORT_RULE; }
  get href() {
    const named = /^@import\s+(?:url\(\s*)?["']?([^"')\s;]+)/.exec(this._text);
    return named ? named[1] : "";
  }
  get styleSheet() { return null; }
}

// CSSNamespaceRule is an @namespace rule: the prefix it declares, empty
// for the sheet's default, and the address it stands for.
class CSSNamespaceRule extends CSSRule {
  get type() { return NAMESPACE_RULE; }
  get namespaceURI() { return host("namespaceOf", this._text)[1]; }
  get prefix() { return host("namespaceOf", this._text)[0]; }
  get cssText() {
    const [prefix, address] = host("namespaceOf", this._text);
    const named = prefix === "" ? "" : `${CSS.escape(prefix)} `;

    return `@namespace ${named}url(${cssStringText(address)});`;
  }
  set cssText(_) {}
}

// cssUnescaped is an identifier or a string's content as CSS reads its
// escapes: a backslash before up to six hex digits and one white space
// is that code point, before anything else that character.
const cssUnescaped = (text) => text.replace(/\\([0-9a-fA-F]{1,6})[ \t\n]?|\\([\s\S])/g, (_, hex, other) => {
  if (other !== undefined) return other;
  const point = parseInt(hex, 16);
  const kept = point === 0 || (point >= 0xd800 && point <= 0xdfff) || point > 0x10ffff;
  return String.fromCodePoint(kept ? 0xfffd : point);
});

// escapedPoint is a control character as CSSOM serializes it: its code
// point in hex and a space.
const escapedPoint = (c) => "\\" + c.codePointAt(0).toString(16) + " ";

// cssIdentifierText is a custom property's name as CSSOM serializes an
// identifier: control characters by their code point, what an
// identifier cannot hold behind a backslash.
const cssIdentifierText = (name) => Array.from(name, (c) => {
  if (c === "\0") return "�";
  if (/[\x01-\x1f\x7f]/.test(c)) return escapedPoint(c);
  if (c.codePointAt(0) >= 0x80 || /[-_0-9a-zA-Z]/.test(c)) return c;
  return "\\" + c;
}).join("");

// cssStringText is text as CSSOM serializes a string: in double quotes,
// a quote and a backslash behind a backslash, control characters by
// their code point.
const cssStringText = (text) => {
  const inside = Array.from(text, (c) => {
    if (c === "\0") return "�";
    if (/[\x01-\x1f\x7f]/.test(c)) return escapedPoint(c);
    if (c === '"' || c === "\\") return "\\" + c;
    return c;
  });

  return `"${inside.join("")}"`;
};

// CSSPropertyRule is an @property rule: its descriptors as written, a
// missing syntax the universal one, a missing inherits true, as the
// rule reads them.
class CSSPropertyRule extends CSSRule {
  get name() { return cssUnescaped(cssBlock(this._text)[0].replace(/^@property\s*/i, "")); }
  get syntax() {
    const written = this._descriptors().get("syntax");
    const string = /^(["'])([\s\S]*)\1$/.exec(written || "");
    return string ? cssUnescaped(string[2]) : "*";
  }
  get inherits() { return (this._descriptors().get("inherits") || "").toLowerCase() !== "false"; }
  get initialValue() { return this._descriptors().get("initial-value") ?? null; }
  get cssText() {
    const parts = [`syntax: ${cssStringText(this.syntax)};`, `inherits: ${this.inherits};`];
    const initial = this.initialValue;
    if (initial !== null) parts.push(`initial-value: ${initial};`);

    return `@property ${cssIdentifierText(this.name)} { ${parts.join(" ")} }`;
  }
  _descriptors() { return declarations(cssBlock(this._text)[1] || ""); }
}

// cssCut is text cut at every mark that stands in no bracket, string,
// comment or escape: at the first alone when once is set.
const cssCut = (text, mark, once = false) => {
  const pieces = [];
  let depth = 0, quote = "", start = 0;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (c === "\\") {
      i++;
    } else if (quote) {
      if (c === quote) quote = "";
    } else if (c === '"' || c === "'") {
      quote = c;
    } else if (c === "/" && text[i + 1] === "*") {
      const end = text.indexOf("*/", i + 2);
      i = end < 0 ? text.length : end + 1;
    } else if (c === mark && depth === 0) {
      pieces.push(text.slice(start, i));
      start = i + 1;
      if (once) break;
    } else if ("([{".includes(c)) {
      depth++;
    } else if (")]}".includes(c)) {
      depth--;
    }
  }
  pieces.push(text.slice(start));

  return pieces;
};

// cssUncommented is text with a space for each comment outside a string.
const cssUncommented = (text) => {
  const stringOrComment = /("(?:\\[\s\S]|[^"\\])*"|'(?:\\[\s\S]|[^'\\])*')|\/\*[\s\S]*?\*\//g;

  return text.replace(stringOrComment, (_, string) => string ?? " ");
};

// functionType is a type of an @function rule without the type() it may
// be written in: "*", any value, when it has none.
const functionType = (text) => {
  const wrapped = /^type\(([\s\S]*)\)$/i.exec(text.trim());
  const type = wrapped ? wrapped[1].trim() : text.trim();

  return type || "*";
};

// functionTypeText is a type as CSSOM serializes it: several in type(),
// one bare.
const functionTypeText = (type) => (cssCut(type, "|").length > 1 ? `type(${type})` : type);

// functionParameter reads a parameter: --name <type>: default.
const functionParameter = (text) => {
  const [head, written] = cssCut(text, ":", true);
  const [, name, type] = /^((?:\\[0-9a-fA-F]{1,6}\s?|\\[\s\S]|[^\s\\<])+)([\s\S]*)$/.exec(head.trim());
  const parameter = { name: cssUnescaped(name), type: functionType(type) };
  if (written !== undefined) parameter.defaultValue = written.trim();

  return parameter;
};

const functionParameterText = ({ name, type, defaultValue }) => {
  const typed = type === "*" ? "" : ` ${functionTypeText(type)}`;
  const given = defaultValue === undefined ? "" : `: ${defaultValue}`;

  return `${cssIdentifierText(name)}${typed}${given}`;
};

// functionDeclarations are the declarations a run of an @function rule
// takes, by their names without escapes: its result and its local custom
// properties, none of them !important.
const functionDeclarations = (text) => {
  const taken = new Map();
  for (const declaration of cssCut(cssUncommented(text), ";")) {
    const [written, value] = cssCut(declaration, ":", true);
    if (value === undefined || /!\s*important\s*$/i.test(value)) continue;

    const name = functionDescriptor(cssUnescaped(written.trimStart()).trimEnd());
    if (name !== null) taken.set(name, value.trim());
  }

  return taken;
};

// functionDescriptor is the name of a descriptor as a function's style
// knows it, null for one it does not take.
const functionDescriptor = (name) => {
  if (name.startsWith("--")) return name;

  return name.toLowerCase() === "result" ? "result" : null;
};

const functionDeclarationsText = (map) => {
  const written = Array.from(map, ([name, value]) => `${cssIdentifierText(name)}: ${value};`);

  return written.join(" ");
};

// CSSFunctionDescriptors are the declarations of a run of an @function
// rule as scripts read and write them.
class CSSFunctionDescriptors {
  constructor(key, rule) {
    if (key !== token) illegal();
    this._rule = rule;
  }
  get _map() { return functionDeclarations(this._rule._text); }
  _write(map) { this._rule._changed(functionDeclarationsText(map)); }
  get parentRule() { return this._rule; }
  get length() { return this._map.size; }
  get cssText() { return functionDeclarationsText(this._map); }
  set cssText(text) { this._write(functionDeclarations(String(text))); }
  get result() { return this.getPropertyValue("result"); }
  set result(value) { this.setProperty("result", value); }
  item(index) { return Array.from(this._map.keys())[index] ?? ""; }
  getPropertyValue(name) { return this._map.get(functionDescriptor(String(name))) ?? ""; }
  getPropertyPriority() { return ""; }
  setProperty(name, value, priority = "") {
    const property = functionDescriptor(String(name));
    if (property === null || (priority !== null && String(priority) !== "")) return;

    const text = value === null ? "" : String(value).trim();
    if (text === "") {
      this.removeProperty(property);
      return;
    }

    const given = functionDeclarations(`${cssIdentifierText(property)}: ${closed(text)}`);
    if (given.size !== 1 || !given.has(property)) return;

    const map = this._map;
    map.set(property, given.get(property));
    this._write(map);
  }
  removeProperty(name) {
    const property = functionDescriptor(String(name));
    const old = this.getPropertyValue(name);
    const map = this._map;
    if (map.delete(property)) this._write(map);

    return old;
  }
  [Symbol.iterator]() { return this._map.keys(); }
}

// functionStyle is the descriptors of rule, read by their place too.
const functionStyle = (rule) => {
  const placed = (name) => typeof name === "string" && /^\d+$/.test(name);

  return new Proxy(new CSSFunctionDescriptors(token, rule), {
    get(style, name) {
      if (placed(name)) return style.item(Number(name)) || undefined;

      return Reflect.get(style, name);
    },
    has(style, name) {
      if (placed(name)) return Number(name) < style.length;

      return Reflect.has(style, name);
    },
  });
};

// CSSFunctionDeclarations is a run of declarations in an @function rule.
class CSSFunctionDeclarations extends CSSRule {
  get _isRun() { return true; }
  get cssText() { return this.style.cssText; }
  set cssText(_) {}
  get style() {
    if (!this._style) this._style = functionStyle(this);
    return this._style;
  }
  set style(text) { this.style.cssText = text; }
}

// CSSFunctionRule is an @function rule: its name, its parameters, the
// type it returns, and what its body holds.
class CSSFunctionRule extends CSSGroupingRule {
  _ofFunction() { return true; }
  _holdsRuns() { return true; }
  // _head is what stands before the block: the name, what its
  // parentheses hold, and what follows them.
  get _head() {
    const head = cssUncommented(cssBlock(this._text)[0]).replace(/^@function\s+/i, "");
    const [name] = cssCut(head, "(", true);
    const [inside, after] = cssCut(head.slice(name.length + 1), ")", true);

    return { name, inside, after };
  }
  get name() { return cssUnescaped(this._head.name); }
  get returnType() { return functionType(this._head.after.trim().replace(/^returns/i, "")); }
  getParameters() {
    const { inside } = this._head;
    if (inside.trim() === "") return [];

    return cssCut(inside, ",").map(functionParameter);
  }
  get cssText() {
    const parameters = this.getParameters().map(functionParameterText);
    const type = this.returnType;
    const returns = type === "*" ? "" : ` returns ${functionTypeText(type)}`;
    const held = this.cssRules.map((rule) => rule.cssText).filter(Boolean);
    const inside = held.length > 0 ? ` ${held.join(" ")} ` : " ";

    return `@function ${cssIdentifierText(this.name)}(${parameters.join(", ")})${returns} {${inside}}`;
  }
  set cssText(_) {}
}

const atRules = {
  media: CSSMediaRule, supports: CSSSupportsRule, container: CSSContainerRule, scope: CSSScopeRule,
  keyframes: CSSKeyframesRule,
  "-webkit-keyframes": CSSKeyframesRule, "font-face": CSSFontFaceRule, import: CSSImportRule,
  namespace: CSSNamespaceRule,
  "position-try": CSSPositionTryRule, property: CSSPropertyRule,
  function: CSSFunctionRule,
};
const ruleOf = (text, sheet, parent) => {
  const at = /^@([\w-]+)/.exec(text);
  if (!at) return new CSSStyleRule(token, text, sheet, parent);
  const name = at[1].toLowerCase();
  if (name === "layer") return new (text.includes("{") ? CSSLayerBlockRule : CSSLayerStatementRule)(token, text, sheet, parent);
  return new (atRules[name] || CSSRule)(token, text, sheet, parent);
};

class CSSRuleList extends Array {
  static get [Symbol.species]() { return Array; }
  static from(rules) {
    const list = new CSSRuleList();
    for (const rule of rules) list.push(rule);
    return list;
  }
  item(i) { return this[i] === undefined ? null : this[i]; }
}

// A sheet is one light keeps, by its number: its rules are read from
// light the first time a script asks, and again once light read the
// sheet's text again (its version).
const sheetObjects = new Map();
class StyleSheet {}
class CSSStyleSheet extends StyleSheet {
  constructor(options = {}, key, id) {
    super();
    if (key === token) {
      this._id = id;
    } else {
      const media = options.media === undefined ? "" : String(options.media.mediaText || options.media);
      this._id = host("newSheet", media, Boolean(options.disabled));
      this._made = true;
      this._off = Boolean(options.disabled);
      sheetObjects.set(this._id, this);
    }
    this._version = -1;
    this._rules = new CSSRuleList();
  }
  // _state is the sheet as light has it now, and reads its rules again
  // when they are no longer those this object knows.
  _state() {
    const state = host("sheetState", this._id);
    if (!state) return [this._version, 0, true, "", ""];
    if (state[0] !== this._version) {
      this._version = state[0];
      const texts = sheetHost("sheetRules", this._id);
      this._rules.length = 0;
      for (const text of texts) this._rules.push(ruleOf(text, this, null));
    }
    return state;
  }
  get cssRules() { this._state(); return this._rules; }
  get rules() { return this.cssRules; }
  get ownerNode() { return wrap(this._state()[1]); }
  get ownerRule() { return null; }
  get parentStyleSheet() { return null; }
  get type() { return "text/css"; }
  get title() { const owner = this.ownerNode; return owner ? owner.getAttribute("title") : null; }
  get href() { return this._state()[4] || null; }
  get disabled() { return this._made ? this._off : this._state()[2]; }
  set disabled(off) {
    this._off = Boolean(off);
    sheetHost("disableSheet", this._id, this._off);
  }
  get media() {
    const owner = this.ownerNode;
    return MediaList.of(this._state()[3], (text) => {
      if (owner) owner.setAttribute("media", text);
      else sheetHost("setSheetMedia", this._id, text);
    });
  }
  insertRule(text, index = 0) {
    const rules = this.cssRules;
    index = Number(index) || 0;
    if (index < 0 || index > rules.length) throw new DOMException("The index is out of range.", "IndexSizeError");
    text = String(text);
    const written = this._inserted(text, index);
    rules.splice(index, 0, ruleOf(typeof written === "string" ? written : text.trim(), this, null));
    return index;
  }
  // _inserted puts a rule in the sheet, and answers how it is written.
  // One that is refused is tried anew as CSS closes it.
  _inserted(text, index) {
    try {
      return sheetHost("insertRule", this._id, text, index);
    } catch (error) {
      const [part, ...rest] = error.name === "SyntaxError" ? givenParts(text) : [];
      const whole = part && rest.length === 0 && (part.kind === "rule" || endsUnblocked.test(part.text));
      if (!whole || part.text === text) throw error;

      return sheetHost("insertRule", this._id, part.text, index);
    }
  }
  deleteRule(index) {
    const rules = this.cssRules;
    index = Number(index) || 0;
    if (index < 0 || index >= rules.length) throw new DOMException("The index is out of range.", "IndexSizeError");
    sheetHost("deleteRule", this._id, index);
    rules.splice(index, 1);
  }
  addRule(selector, style, index) {
    this.insertRule(`${selector} { ${style || ""} }`, index === undefined ? this.cssRules.length : index);
    return -1;
  }
  removeRule(index = 0) { this.deleteRule(index); }
  replaceSync(text) {
    if (!this._made) throw new DOMException("Only a sheet a script made can be replaced.", "NotAllowedError");
    sheetHost("replaceSheet", this._id, String(text));
  }
  replace(text) {
    try {
      this.replaceSync(text);
      return Promise.resolve(this);
    } catch (error) {
      return Promise.reject(error);
    }
  }
  // _rewrite gives light the text of a top-level rule a script changed,
  // and takes the rule back as light writes it.
  _rewrite(rule) {
    const at = this._rules.indexOf(rule);
    if (at < 0) return;
    const written = sheetHost("setRule", this._id, at, rule.cssText);
    if (typeof written === "string") rule._refresh(written);
  }
}
const sheetOf = (id) => {
  let sheet = sheetObjects.get(id);
  if (!sheet) {
    sheet = new CSSStyleSheet(undefined, token, id);
    sheetObjects.set(id, sheet);
  }
  return sheet;
};
// sheetOfElement is the sheet of a style element or a link, null for
// one that is not in the page or whose sheet has not come yet.
const sheetOfElement = (element) => {
  const found = host("sheet", element[REF]);
  return found ? sheetOf(found[0]) : null;
};

class StyleSheetList extends Array {
  static get [Symbol.species]() { return Array; }
  item(i) { return this[i] === undefined ? null : this[i]; }
}

for (const { prototype } of [HTMLStyleElement, SVGStyleElement]) {
  Object.defineProperty(prototype, "sheet", { get() { return sheetOfElement(this); }, configurable: true });
  Object.defineProperty(prototype, "disabled", {
    get() { const sheet = this.sheet; return sheet ? sheet.disabled : false; },
    set(off) { const sheet = this.sheet; if (sheet) sheet.disabled = off; },
    configurable: true,
  });
}
Object.defineProperty(HTMLLinkElement.prototype, "sheet", { get() { return sheetOfElement(this); }, configurable: true });

let adopted = Object.freeze([]);
Object.defineProperty(Document.prototype, "styleSheets", {
  get() {
    const list = new StyleSheetList();
    if (!this[PAGE]) return list;
    for (const id of host("sheets")) list.push(sheetOf(id));
    return list;
  },
  configurable: true,
});
Object.defineProperty(Document.prototype, "adoptedStyleSheets", {
  get() { return adopted; },
  set(sheets) {
    const list = Array.from(sheets);
    if (list.some((sheet) => !(sheet instanceof CSSStyleSheet) || !sheet._made)) {
      throw new DOMException("Only sheets a script made can be adopted.", "NotAllowedError");
    }
    host("adoptSheets", list.map((sheet) => sheet._id));
    adopted = Object.freeze(list);
  },
  configurable: true,
});

CSS.supports = (property, value) => (value === undefined
  ? host("supportsWhen", String(property)) : host("supports", String(property), String(value)));

// registerProperty reads its PropertyDefinition as WebIDL does, members
// in the order of their names, then has ui register it.
CSS.registerProperty = function registerProperty(definition) {
  if (arguments.length < 1) throw new TypeError("CSS.registerProperty needs a definition.");
  if (definition !== undefined && definition !== null && typeof definition !== "object" && typeof definition !== "function") {
    throw new TypeError("A property definition is a dictionary.");
  }
  const given = definition ?? {};

  const inherits = given.inherits;
  if (inherits === undefined) throw new TypeError("A property definition needs inherits.");
  const initialValue = given.initialValue;
  const name = given.name;
  if (name === undefined) throw new TypeError("A property definition needs a name.");
  const syntax = given.syntax;

  const initial = initialValue === undefined ? null : String(initialValue);
  host("registerProperty", String(name), syntax === undefined ? "*" : String(syntax), Boolean(inherits), initial);
};

define(window, {
  CSSStyleSheet, StyleSheet, StyleSheetList, MediaList, CSSRule, CSSRuleList, CSSStyleRule, CSSGroupingRule, CSSNestedDeclarations,
  CSSConditionRule, CSSMediaRule, CSSSupportsRule, CSSContainerRule, CSSScopeRule, CSSLayerBlockRule, CSSLayerStatementRule,
  CSSKeyframesRule, CSSFontFaceRule, CSSImportRule, CSSNamespaceRule, CSSPositionTryRule, CSSPositionTryDescriptors, CSSPropertyRule,
  CSSFunctionRule, CSSFunctionDeclarations, CSSFunctionDescriptors,
});
