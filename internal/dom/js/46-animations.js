// ---- animations: Web Animations, their effects ui's, their time kept here

// timelineTime is the document timeline's time: the frame's, in
// milliseconds since the page began.
let timelineTime = now();
// liveAnimations are the animations that may still move or show.
const liveAnimations = new Set();

class AnimationTimeline {
  constructor(key) {
    if (key !== token) illegal();
  }
  get currentTime() { return timelineTime; }
}
class DocumentTimeline extends AnimationTimeline {
  constructor(options) {
    super(token);
    this._origin = Number(dictionary(options).originTime) || 0;
  }
  get currentTime() { return timelineTime - this._origin; }
}
const documentTimeline = new DocumentTimeline();

class AnimationPlaybackEvent extends Event {
  constructor(...args) {
    super(...args);
    const given = dictionary(args[1]);
    const state = eventStates.get(this);
    state.currentTime = given.currentTime === undefined ? null : given.currentTime;
    state.timelineTime = given.timelineTime === undefined ? null : given.timelineTime;
  }
  get currentTime() { return eventState(this).currentTime; }
  get timelineTime() { return eventState(this).timelineTime; }
}

// cssName is the CSS name of a property as a keyframe names it.
const cssName = (key) => {
  if (key.startsWith("--")) return key;
  if (key === "cssFloat") return "float";
  if (key === "cssOffset") return "offset";

  return key.replace(/[A-Z]/g, (c) => "-" + c.toLowerCase());
};
const KEYFRAME_KEYS = new Set(["offset", "easing", "composite"]);

// keyframeList is the keyframes a script gave, as a list of objects
// whether it gave a list or an object of lists by property.
const keyframeList = (given) => {
  if (given === null || given === undefined) return [];
  if (typeof given !== "object") throw new TypeError("Keyframes are an object or a list of objects.");
  if (typeof given[Symbol.iterator] === "function") {
    return Array.from(given, (frame) => ({ ...dictionary(frame) }));
  }

  const longest = Math.max(0, ...Object.values(given).map((values) => (Array.isArray(values) ? values.length : 1)));
  const frames = Array.from({ length: longest }, () => ({}));
  for (const [key, values] of Object.entries(given)) {
    const list = Array.isArray(values) ? values : [values];
    list.forEach((value, i) => {
      const at = list.length === 1 ? longest - 1 : i;
      frames[at][key] = value;
    });
  }

  return frames;
};

// spacedOffsets fills the offsets keyframes lack, evenly between those
// they have, the first at 0 and the last at 1.
const spacedOffsets = (frames) => {
  const offsets = frames.map((frame) => (frame.offset === undefined || frame.offset === null ? null : Number(frame.offset)));
  for (const offset of offsets) {
    if (offset !== null && !(offset >= 0 && offset <= 1)) throw new TypeError("A keyframe's offset is from 0 to 1.");
  }
  if (offsets.length > 1 && offsets[0] === null) offsets[0] = 0;
  if (offsets.length && offsets[offsets.length - 1] === null) offsets[offsets.length - 1] = 1;

  let known = 0;
  for (let i = 1; i < offsets.length; i++) {
    if (offsets[i] === null) continue;
    const step = (offsets[i] - offsets[known]) / (i - known);
    for (let j = known + 1; j < i; j++) offsets[j] = offsets[known] + step * (j - known);
    if (offsets[i] < offsets[known]) throw new TypeError("Keyframes' offsets do not go down.");
    known = i;
  }

  return offsets;
};

// processedKeyframes are a script's keyframes as KeyframeEffect keeps
// them: offset, computedOffset, easing, composite and each property's
// value as text.
const processedKeyframes = (given) => {
  const frames = keyframeList(given);
  const offsets = spacedOffsets(frames);

  return frames.map((frame, i) => {
    const kept = {
      offset: frame.offset === undefined ? null : frame.offset,
      computedOffset: offsets[i],
      easing: frame.easing === undefined ? "linear" : String(frame.easing),
      composite: frame.composite === undefined ? "auto" : String(frame.composite),
    };
    for (const key of Object.keys(frame)) {
      if (!KEYFRAME_KEYS.has(key) && frame[key] !== undefined) kept[key] = String(frame[key]);
    }

    return kept;
  });
};

// keyframesSent are an effect's keyframes as ui takes them.
const keyframesSent = (frames) => frames.map((frame) => {
  const declarations = Object.keys(frame)
    .filter((key) => !KEYFRAME_KEYS.has(key) && key !== "computedOffset")
    .map((key) => `${cssName(key)}: ${frame[key]}`)
    .join("; ");

  return {
    offset: frame.computedOffset,
    easing: frame.easing,
    composite: frame.composite === "auto" ? "" : frame.composite,
    declarations,
  };
});

const PLAY_DIRECTIONS = ["normal", "reverse", "alternate", "alternate-reverse"];
const PLAY_FILLS = ["none", "forwards", "backwards", "both", "auto"];

// timingOf is a script's timing, a number of milliseconds or an object,
// over the defaults.
const timingOf = (options, base) => {
  const given = typeof options === "number" || options === undefined && base === undefined
    ? { duration: options === undefined ? "auto" : options }
    : dictionary(options);
  const timing = { ...(base || {
    delay: 0, endDelay: 0, fill: "auto", iterationStart: 0, iterations: 1, duration: "auto", direction: "normal",
    easing: "linear",
  }) };

  for (const key of ["delay", "endDelay", "iterationStart"]) {
    if (given[key] !== undefined) timing[key] = finite(given[key]);
  }
  if (given.iterations !== undefined) {
    const iterations = Number(given.iterations);
    if (Number.isNaN(iterations) || iterations < 0) throw new TypeError("An animation's iterations are a number not below 0.");
    timing.iterations = iterations;
  }
  if (given.duration !== undefined && given.duration !== "auto") {
    const duration = Number(given.duration);
    if (Number.isNaN(duration) || duration < 0 || typeof given.duration === "string") {
      throw new TypeError("An animation's duration is a number not below 0, or auto.");
    }
    timing.duration = duration;
  }
  if (given.direction !== undefined) {
    if (!PLAY_DIRECTIONS.includes(String(given.direction))) throw new TypeError("Not a direction of an animation.");
    timing.direction = String(given.direction);
  }
  if (given.fill !== undefined) {
    if (!PLAY_FILLS.includes(String(given.fill))) throw new TypeError("Not a fill of an animation.");
    timing.fill = String(given.fill);
  }
  if (given.easing !== undefined) {
    const easing = String(given.easing);
    if (!host("supports", "animation-timing-function", easing)) throw new TypeError(`'${easing}' is not an easing.`);
    timing.easing = easing;
  }

  return timing;
};

// lengths are how long an effect's timing runs: its duration, active
// duration and end time.
const lengthsOf = (timing) => {
  const duration = timing.duration === "auto" ? 0 : timing.duration;
  const active = duration === 0 || timing.iterations === 0 ? 0 : duration * timing.iterations;
  const end = Math.max(timing.delay + active + timing.endDelay, 0);

  return { duration, active, end };
};

class AnimationEffect {
  constructor(key) {
    if (key !== token) illegal();
  }
  getTiming() {
    if (this._animation) this._animation._follow();
    return { ...this._timing };
  }
  getComputedTiming() {
    if (this._animation) this._animation._follow();
    const { duration, active, end } = lengthsOf(this._timing);
    const local = this._animation ? this._animation.currentTime : null;
    const fill = this._timing.fill === "auto" ? "none" : this._timing.fill;

    return {
      ...this._timing, fill, duration, activeDuration: active, endTime: end, localTime: local,
      ...progressAt(this._timing, local),
    };
  }
  updateTiming(options) {
    this._timing = timingOf(options === undefined ? {} : options, this._timing);
    if (this._animation) this._animation._resend();
  }
}

// progressAt is an effect's progress and current iteration at a local
// time, both null where it has no effect.
const progressAt = (timing, local) => {
  const none = { progress: null, currentIteration: null };
  if (local === null) return none;

  const { duration, active } = lengthsOf(timing);
  const fill = timing.fill === "auto" ? "none" : timing.fill;
  const activeTime = local - timing.delay;
  let overall;
  if (activeTime < 0) {
    if (fill !== "backwards" && fill !== "both") return none;
    overall = timing.iterationStart;
  } else if (activeTime >= active) {
    if (fill !== "forwards" && fill !== "both") return none;
    overall = timing.iterationStart + timing.iterations;
  } else {
    overall = timing.iterationStart + (duration === 0 ? 0 : activeTime / duration);
  }

  let iteration = Math.floor(overall);
  let simple = overall - iteration;
  if (simple === 0 && activeTime >= active && overall !== 0) {
    simple = 1;
    iteration -= 1;
  }

  return { progress: simple, currentIteration: iteration };
};

class KeyframeEffect extends AnimationEffect {
  constructor(target, keyframes, options) {
    super(token);
    if (target instanceof KeyframeEffect) {
      this._target = target._target;
      this._frames = target._frames.map((frame) => ({ ...frame }));
      this._timing = { ...target._timing };
      this._composite = target._composite;
    } else {
      if (target !== null && !(target instanceof Element)) throw new TypeError("An effect's target is an element or null.");
      this._target = target;
      this._frames = processedKeyframes(keyframes);
      this._timing = timingOf(options);
      this._composite = typeof options === "object" && options && options.composite !== undefined
        ? String(options.composite) : "replace";
    }
    this._animation = null;
  }
  get target() { return this._target; }
  set target(element) {
    this._target = element;
    if (this._animation) this._animation._resend();
  }
  get pseudoElement() { return null; }
  get composite() { return this._composite; }
  set composite(value) {
    this._composite = String(value);
    if (this._animation) this._animation._resend();
  }
  getKeyframes() {
    return this._frames.map((frame) => ({ ...frame }));
  }
  setKeyframes(keyframes) {
    this._frames = processedKeyframes(keyframes);
    if (this._animation) this._animation._resend();
  }
}

const settled = () => {
  let resolve, reject;
  const promise = new Promise((yes, no) => { resolve = yes; reject = no; });
  promise.catch(() => {});

  return { promise, resolve, reject };
};

class Animation extends EventTarget {
  constructor(effect = null, timeline = documentTimeline) {
    super();
    this._effect = null;
    this._timeline = timeline;
    this._start = null;
    this._hold = null;
    this._rate = 1;
    this._paused = false;
    this._sent = 0;
    this._wasFinished = false;
    this._ready = settled();
    this._ready.resolve(this);
    this._finished = settled();
    this.id = "";
    this.onfinish = null;
    this.oncancel = null;
    this.onremove = null;
    this.effect = effect;
  }
  get effect() { return this._effect; }
  set effect(effect) {
    if (this._effect) this._effect._animation = null;
    this._effect = effect;
    if (effect) {
      if (effect._animation) effect._animation.effect = null;
      effect._animation = this;
    }
    this._resend();
  }
  get timeline() { return this._timeline; }
  get ready() { return this._ready.promise; }
  get finished() { return this._finished.promise; }
  get playbackRate() { return this._rate; }
  set playbackRate(rate) {
    const current = this.currentTime;
    this._rate = Number(rate);
    if (current !== null) this.currentTime = current;
  }
  updatePlaybackRate(rate) { this.playbackRate = rate; }
  get startTime() { return this._start; }
  set startTime(time) {
    this._start = time === null ? null : Number(time);
    if (this._start !== null) {
      this._hold = null;
      this._paused = false;
    }
    this._update();
  }
  get currentTime() {
    if (this._hold !== null) return this._hold;
    if (this._start === null || !this._timeline || this._timeline.currentTime === null) return null;

    return (this._timeline.currentTime - this._start) * this._rate;
  }
  set currentTime(time) {
    if (time === null) {
      if (this.currentTime !== null) throw new TypeError("An animation's current time cannot be unset.");
      return;
    }
    const at = Number(time);
    if (this._paused || this._start === null || this._rate === 0) {
      this._hold = at;
    } else {
      this._start = this._timeline.currentTime - at / this._rate;
    }
    this._update();
  }
  get playState() {
    const current = this.currentTime;
    if (current === null) return "idle";
    if (this._paused) return "paused";
    if (this._ended(current)) return "finished";

    return "running";
  }
  get pending() { return false; }
  get replaceState() { return "active"; }
  persist() {}
  commitStyles() {}
  play() {
    const current = this.currentTime;
    const end = this._end();
    if (this._rate > 0 && (current === null || current < 0 || current >= end)) this._hold = 0;
    else if (this._rate < 0 && (current === null || current <= 0 || current > end)) this._hold = end;
    else if (current === null) this._hold = 0;
    else this._hold = current;
    this._paused = false;
    this._start = this._timeline.currentTime - this._hold / (this._rate || 1);
    this._hold = this._rate === 0 ? this._hold : null;
    if (this._wasFinished) {
      this._finished = settled();
      this._wasFinished = false;
    }
    liveAnimations.add(this);
    this._update();
  }
  pause() {
    if (this._paused) return;
    let current = this.currentTime;
    if (current === null) current = this._rate < 0 ? this._end() : 0;
    this._hold = current;
    this._start = null;
    this._paused = true;
    liveAnimations.add(this);
    this._update();
  }
  finish() {
    if (this._rate === 0 || this._rate > 0 && this._end() === Infinity) {
      throw new DOMException("The animation cannot finish.", "InvalidStateError");
    }
    this._paused = false;
    this._hold = null;
    this._start = this._timeline.currentTime - (this._rate > 0 ? this._end() : 0) / this._rate;
    this._update();
  }
  reverse() {
    this._rate = -this._rate;
    this.play();
  }
  cancel() {
    if (this.playState === "idle") return;
    this._finished.reject(new DOMException("The animation was cancelled.", "AbortError"));
    this._finished = settled();
    this._ready = settled();
    this._ready.resolve(this);
    this._start = null;
    this._hold = null;
    this._paused = false;
    this._wasFinished = false;
    this._withdraw();
    liveAnimations.delete(this);
    this._tell("cancel", null);
  }
  // _follow has the effect say what the animation's style now does.
  _follow() {}
  _end() {
    return this._effect ? lengthsOf(this._effect._timing).end : 0;
  }
  _ended(current) {
    return this._rate > 0 && current >= this._end() || this._rate < 0 && current <= 0;
  }
  _tell(type, current) {
    const event = new AnimationPlaybackEvent(type, { currentTime: current, timelineTime: this._timeline.currentTime });
    const handler = this["on" + type];
    queueMicrotask(() => {
      dispatch(this, trusted(event));
      if (typeof handler === "function") handler.call(this, event);
    });
  }
  // _update shows the effect where the animation is now, and tells of
  // its finish once it reaches it.
  _update() {
    const current = this.currentTime;
    this._show(current);
    const done = current !== null && !this._paused && this._ended(current);
    if (done && !this._wasFinished) {
      this._wasFinished = true;
      this._finished.resolve(this);
      this._tell("finish", current);
    }
    if (!done && this._wasFinished) {
      this._wasFinished = false;
      this._finished = settled();
    }
  }
  _show(current) {
    const effect = this._effect;
    if (!effect || !effect._target) return;
    if (!this._sent) {
      const timing = { ...effect._timing };
      const sent = {
        duration: lengthsOf(timing).duration, delay: timing.delay, iterations: timing.iterations === Infinity ? 0 : timing.iterations,
        infinite: timing.iterations === Infinity, direction: timing.direction, fill: timing.fill === "auto" ? "none" : timing.fill,
        easing: timing.easing, composite: effect._composite,
      };
      this._sent = host("animate", effect._target[REF], JSON.stringify(keyframesSent(effect._frames)), JSON.stringify(sent));
    }
    host("seekAnimation", this._sent, current);
  }
  _withdraw() {
    if (this._sent) host("removeAnimation", this._sent);
    this._sent = 0;
  }
  // _resend gives ui the effect again, after a change of it.
  _resend() {
    this._withdraw();
    if (this.currentTime !== null) this._show(this.currentTime);
  }
  // _shows reports whether the animation still shows on its target.
  _shows() {
    const current = this.currentTime;
    if (current === null || !this._effect) return false;
    if (!this._ended(current)) return true;

    return progressAt(this._effect._timing, current).progress !== null;
  }
}

// restyled has the styles follow the page before element is asked what runs on it. While the
// animations step they followed already: each step changes a style, and no step which ones run.
let stepping = false;
afterStop(() => { stepping = false; });
const restyled = (element) => {
  if (!stepping) host("restyled", element[REF]);
};
const followStyles = () => {
  for (const animation of liveAnimations) {
    const ofStyle = animation instanceof CSSAnimation || animation instanceof CSSTransition;
    if (!ofStyle || !animation._target) continue;

    restyled(animation._target);
    return;
  }
};

// stepAnimations moves the running animations to the frame's time.
const stepAnimations = (time) => {
  timelineTime = time;
  followStyles();
  stepping = true;
  try {
    stepEach();
  } finally {
    stepping = false;
  }
};
const stepEach = () => {
  for (const animation of liveAnimations) {
    if (animation.playState === "idle") {
      if (animation instanceof CSSAnimation && !animation._running()) animation._leave();
      liveAnimations.delete(animation);
      continue;
    }
    if (!animation._paused) animation._update();
    if (animation instanceof CSSAnimation && animation._wasFinished) liveAnimations.delete(animation);
  }
};

// animateElement is element.animate(): an animation of a new effect on
// element, playing.
const animateElement = (element, keyframes, options) => {
  const effect = new KeyframeEffect(element, keyframes, options);
  const animation = new Animation(effect, documentTimeline);
  if (options && typeof options === "object" && options.id !== undefined) animation.id = String(options.id);
  animation.play();

  return animation;
};

// CSSTransition is a transition of a longhand of an element, as
// getAnimations() lists it: ui runs it, and setting its current time
// seeks it there. It is over once the page is told so (transitionOver).
class CSSTransition extends Animation {
  constructor(target, property) {
    super(null, documentTimeline);
    this._target = target;
    this._property = property;
    this._over = "";
    this._at = 0;
    this._till = null;
    this._cssEffect = new KeyframeEffect(target, null, { duration: 0, fill: "backwards" });
    this._cssEffect._animation = this;
    this._running();
    liveAnimations.add(this);
  }
  get transitionProperty() { return this._property; }
  get effect() { return this._cssEffect; }
  set effect(_) {}
  get playState() {
    if (this._over) return this._over;
    return this._running() && this._at < this._till ? "running" : this._ends();
  }
  get currentTime() {
    if (this._over) return this._over === "finished" ? this._at : null;
    return this._running() || this._ends() === "finished" ? this._at : null;
  }
  set currentTime(time) {
    if (this._over) return;
    this._at = Number(time);
    host("seekTransition", this._target[REF], this._property, this._at);
  }
  finish() {
    if (this._over || !this._running()) return;
    this.currentTime = this._till;
    this._ended("finished")();
  }
  // _running is the transition as ui has it, undefined once it has it no more
  // or has begun another of the same longhand.
  _running() {
    restyled(this._target);
    const running = host("transitionsOf", this._target[REF]).find(([property]) => property === this._property);
    if (!running) return undefined;

    const [, elapsed, delay, duration] = running;
    // ui holds a time a little less finely than a script gives it.
    if (elapsed < this._at - 1 || this._till !== null && delay + duration !== this._till) return undefined;
    this._at = elapsed;
    this._till = delay + duration;
    this._cssEffect._timing = { ...this._cssEffect._timing, delay, duration };
    return running;
  }
  // _ends is how a transition ended that ui has no more, before the page is told.
  _ends() { return this._at >= this._till ? "finished" : "idle"; }
  _follow() { if (!this._over) this._running(); }
  // _ended notes how the transition ended, and gives what then tells it.
  _ended(how) {
    if (this._over) return () => {};
    this._over = how;
    liveAnimations.delete(this);
    if (how === "finished") this._at = Math.max(this._at, this._till);

    return () => {
      if (how === "finished") {
        this._finished.resolve(this);
        this._tell("finish", this._at);
      } else {
        this._finished.reject(new DOMException("The transition was cancelled.", "AbortError"));
        this._tell("cancel", null);
      }
    };
  }
  // _update follows ui each frame, so that one that took this one's place shows by
  // its time.
  _update() { this._running(); }
  _resend() {}
}

// cssTransitions are the transitions objects of each element, kept so a
// script lists the same object for a transition each time.
const cssTransitions = new WeakMap();
// leavingTransitions are those whose place another took, until the page is told
// how they ended: by element, those of each longhand in their order.
const leavingTransitions = new WeakMap();
const leaves = (element, transition) => {
  if (!leavingTransitions.has(element)) leavingTransitions.set(element, new Map());
  const all = leavingTransitions.get(element), property = transition._property;
  all.set(property, [...(all.get(property) || []), transition]);
};

// transitionsOf are the running transitions of element, by property.
const transitionsOf = (element) => {
  const running = host("transitionsOf", element[REF]);
  if (running.length === 0) return [];
  if (!cssTransitions.has(element)) cssTransitions.set(element, new Map());
  const known = cssTransitions.get(element);
  return running.map(([property]) => {
    const held = known.get(property);
    if (held && !held._over && held._running()) return held;

    if (held && !held._over) leaves(element, held);
    known.set(property, new CSSTransition(element, property));
    return known.get(property);
  }).filter((transition) => transition.playState === "running");
};

// transitionOver notes that the transition element lists is over, if a script ever
// asked for it, before the page is told of it: a handler may begin the next one.
// It gives what settles it once the page was told. One that ui still runs is not
// the one told of, which is that of a pseudo-element, and one of another length
// took its place.
const transitionOver = (element, { propertyName, elapsedTime }, type) => {
  const left = leavingTransitions.get(element), leaving = left && left.get(propertyName);
  const known = cssTransitions.get(element), first = leaving && leaving.shift();
  const held = first || known && known.get(propertyName);
  if (!held || held._over || !first && held._running()) return () => {};

  const same = Math.abs(elapsedTime * 1000 - held._cssEffect._timing.duration) < 1;
  return held._ended(type === "transitionend" && same ? "finished" : "idle");
};

// CSSAnimation is an animation of @keyframes that an element's style gives it,
// the nth of that name. ui runs it until a script moves it: from then on its
// time is kept here, as that of any Animation.
class CSSAnimation extends Animation {
  constructor(target, name, nth) {
    super(null, documentTimeline);
    this._target = target;
    this._name = name;
    this._nth = nth;
    this.effect = new KeyframeEffect(target, null);
    liveAnimations.add(this);
  }
  get animationName() { return this._name; }
  get currentTime() {
    const running = this._running();
    if (!running) return null;
    return this._taken ? super.currentTime : running.elapsed;
  }
  set currentTime(time) {
    this._take();
    super.currentTime = time;
  }
  get startTime() {
    if (this._taken) return super.startTime;
    const current = this.currentTime;
    return current === null || this._paused ? null : this._timeline.currentTime - current;
  }
  set startTime(time) {
    this._take();
    super.startTime = time;
  }
  get playbackRate() { return super.playbackRate; }
  set playbackRate(rate) {
    this._take();
    super.playbackRate = rate;
  }
  play() {
    this._take();
    super.play();
  }
  pause() {
    this._take();
    super.pause();
  }
  finish() {
    this._take();
    super.finish();
  }
  cancel() {
    this._take();
    super.cancel();
  }
  // _running is the animation as ui has it, its place among its element's with
  // it; undefined once its name has left the style.
  _running() {
    if (!this._target) return undefined;
    restyled(this._target);
    const named = keyframesOn(this._target).filter(({ name }) => name === this._name);
    const running = named[this._nth];
    if (!running) return undefined;

    if (!this._taken) this._paused = running.paused;
    if (this._effect) this._effect._timing = { ...this._effect._timing, ...running.timing };
    return running;
  }
  _follow() { this._running(); }
  // _take has ui leave the animation's time to this object, at where it is.
  _take() {
    liveAnimations.add(this);
    const running = this._taken ? undefined : this._running();
    if (!running) return;
    this._sent = host("takeAnimation", this._target[REF], running.at);
    this._taken = true;
    if (running.paused) this._hold = running.elapsed;
    else this._start = this._timeline.currentTime - running.elapsed;
  }
  _show(current) { if (this._taken) host("seekAnimation", this._sent, current); }
  _withdraw() { this._show(null); }
  _resend() {}
  // _leave tells that the name has left the style.
  _leave() {
    this._target = null;
    if (!this._wasFinished) this._finished.reject(new DOMException("The animation was cancelled.", "AbortError"));
    liveAnimations.delete(this);
    this._tell("cancel", null);
  }
}

// keyframesOn are the animations of @keyframes ui runs on element, in their
// order.
const keyframesOn = (element) => host("animationsOf", element[REF])
  .map(([name, elapsed, delay, duration, iterations, direction, fill, paused], at) => ({
    name, elapsed, paused, at,
    timing: { delay, duration, iterations: iterations < 0 ? Infinity : iterations, direction, fill },
  }));

// cssAnimations are the objects of each element's, by name, in the order of
// those of one name, so a script lists the same object each time.
const cssAnimations = new WeakMap();
const cssAnimationsOf = (element) => {
  const running = keyframesOn(element);
  const known = cssAnimations.get(element);
  if (running.length === 0 && !known) return [];

  const before = known || new Map(), now = new Map();
  const listed = running.map(({ name }) => {
    const nth = (now.get(name) || []).length;
    const held = (before.get(name) || [])[nth];
    const animation = held && held._target ? held : new CSSAnimation(element, name, nth);
    if (!animation._wasFinished) liveAnimations.add(animation);
    now.set(name, [...(now.get(name) || []), animation]);
    return animation;
  });
  for (const [name, all] of before) {
    for (const animation of all.slice((now.get(name) || []).length)) if (animation._target) animation._leave();
  }
  cssAnimations.set(element, now);
  return listed.filter((animation) => animation._shows());
};

// animationOver settles the animations of a name that a script asked for, before the
// page is told that one is over: a handler often takes the element out.
const animationOver = (element, { animationName }) => {
  const known = cssAnimations.get(element);
  const held = known && known.get(animationName) || [];
  for (const animation of held) if (animation._target && !animation._paused) animation._update();
};

// animationsOf are the transitions, the animations of @keyframes and the script
// animations showing on element, or on every element of the document for null.
const animationsOf = (element) => {
  const elements = element === null ? Array.from(document.querySelectorAll("*")) : [element];
  if (elements.length > 0) host("restyled", elements[0][REF]);
  const transitions = elements.flatMap((each) => transitionsOf(each));
  const styled = elements.flatMap((each) => cssAnimationsOf(each));
  const ofStyle = (animation) => animation instanceof CSSTransition || animation instanceof CSSAnimation;
  const scripted = Array.from(liveAnimations).filter((animation) => !ofStyle(animation) && animation._shows()
    && (element === null || animation._effect._target === element));

  return transitions.concat(styled, scripted);
};
