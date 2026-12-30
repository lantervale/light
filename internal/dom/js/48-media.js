// ---- audio and video

// light plays neither, and says so as Chrome does of a source it cannot
// play: a page then shows what it has for that case, and does not wait for
// a video that never comes. Nothing is fetched.
const NETWORK_EMPTY = 0, NETWORK_IDLE = 1, NETWORK_LOADING = 2, NETWORK_NO_SOURCE = 3;
const mediaConstants = {
  NETWORK_EMPTY, NETWORK_IDLE, NETWORK_LOADING, NETWORK_NO_SOURCE,
  HAVE_NOTHING: 0, HAVE_METADATA: 1, HAVE_CURRENT_DATA: 2, HAVE_FUTURE_DATA: 3, HAVE_ENOUGH_DATA: 4,
};
const mediaErrors = {
  MEDIA_ERR_ABORTED: 1, MEDIA_ERR_NETWORK: 2, MEDIA_ERR_DECODE: 3, MEDIA_ERR_SRC_NOT_SUPPORTED: 4,
};
const constants = (interfaceOf, values) => {
  for (const target of [interfaceOf, interfaceOf.prototype]) {
    for (const [name, value] of Object.entries(values)) {
      Object.defineProperty(target, name, { value, enumerable: true });
    }
  }
};

class MediaError {
  constructor(key) { if (key !== token) illegal(); }
  get code() { return mediaErrors.MEDIA_ERR_SRC_NOT_SUPPORTED; }
  get message() { return "MEDIA_ELEMENT_ERROR: Format error"; }
}
constants(MediaError, mediaErrors);
// TimeRanges are what of a media is there, or was played: none.
class TimeRanges {
  constructor(key) { if (key !== token) illegal(); }
  get length() { return 0; }
  start() { throw new DOMException("The index is out of range.", "IndexSizeError"); }
  end() { throw new DOMException("The index is out of range.", "IndexSizeError"); }
}

// A media's state besides its attributes. turn counts the times it chose
// its source: what an earlier one left to tell is told no more. idle is set
// while preload="none" has it wait for play(), and asked are the promises
// of play() not settled yet. far is set while loading="lazy" has it wait to
// be near the view.
const mediaStates = new WeakMap();
const mediaState = (media) => {
  let state = mediaStates.get(media);
  if (state) return state;

  state = {
    turn: 0, network: NETWORK_EMPTY, address: "", error: null, idle: false, far: false, wanted: false, paused: true,
    asked: [],
    time: 0, volume: 1, muted: ownAttr(media, "muted") !== null, rate: 1, usualRate: 1, pitch: true, stream: null,
  };
  mediaStates.set(media, state);
  if (namesMedia(media)) chooseMedia(media, false);

  return state;
};
const sourcesOf = (media) => kidsOf(media).filter((child) => child instanceof HTMLSourceElement);
const namesMedia = (media) => ownAttr(media, "src") !== null || sourcesOf(media).length > 0;

// inTurn runs act in a later task, unless the media chose its source anew
// since.
const inTurn = (media, act) => {
  const { turn } = mediaState(media);
  setTimeout(() => {
    if (mediaState(media).turn === turn) act();
  }, 0);
};
const mediaEvent = (target, type) => dispatch(target, trusted(new Event(type, { cancelable: true })));
const mediaTells = (media, type) => inTurn(media, () => mediaEvent(media, type));
const refusePlays = (state, name, why) => {
  const { asked } = state;
  state.asked = [];
  for (const refuse of asked) refuse(new DOMException(why, name));
};

// chooseMedia is HTML's load algorithm for a media that plays nothing.
// loads is set where a script asked by load() or play(), which
// preload="none" does not hold back.
const chooseMedia = (media, loads) => {
  const state = mediaState(media);
  state.turn++;
  refusePlays(state, "AbortError", "The play() request was interrupted by a new load request.");
  if (state.network !== NETWORK_EMPTY) {
    mediaTells(media, "emptied");
    state.paused = true;
  }

  state.network = NETWORK_NO_SOURCE;
  state.error = null;
  state.idle = false;
  state.far = false;
  state.wanted = loads || ownAttr(media, "autoplay") !== null;

  // What is named by the end of the script counts: a src that it takes away again leaves no trace.
  const { turn } = state;
  queueMicrotask(() => {
    if (state.turn === turn) sourceChosen(media, state);
  });
};
const sourceChosen = (media, state) => {
  if (!namesMedia(media)) {
    state.network = NETWORK_EMPTY;
  } else if (media.loading === "lazy") {
    state.network = NETWORK_IDLE;
    state.far = true;
    loadsWhenNear(media);
  } else {
    sourceLoads(media, state);
  }
};
const sourceLoads = (media, state) => {
  state.network = NETWORK_LOADING;
  inTurn(media, () => {
    mediaEvent(media, "loadstart");
    const src = ownAttr(media, "src");
    if (src === null) {
      inTurn(media, () => sourcesFail(media, state));
      return;
    }

    if (src !== "") state.address = resolved(media, src);
    if (src !== "" && media.preload === "none" && !state.wanted) {
      state.network = NETWORK_IDLE;
      state.idle = true;
      mediaEvent(media, "suspend");
      return;
    }
    inTurn(media, () => mediaFails(media, state));
  });
};

// A media with loading="lazy" waits until it is this near to the view, or is
// lazy no more. light shows none, so that a media has no box: the element
// it is in stands for it.
const nearness = "1250px";
let nearView = null;
const loadsWhenNear = (media) => {
  const around = media.parentElement;
  if (!around) return;

  nearView = nearView || new IntersectionObserver((entries) => {
    for (const { isIntersecting, target } of entries) {
      if (isIntersecting) nearAround(target);
    }
  }, { rootMargin: nearness });
  nearView.observe(around);
};
const nearAround = (around) => {
  nearView.unobserve(around);
  for (const child of kidsOf(around)) {
    if (child instanceof HTMLMediaElement) mediaIsNear(child);
  }
};
const mediaIsNear = (media) => {
  const state = mediaState(media);
  if (!state.far) return;

  state.far = false;
  sourceLoads(media, state);
};
// mediaMet takes up a media that entered the page.
const mediaMet = (media) => {
  if (mediaState(media).far) loadsWhenNear(media);
};
const mediaFails = (media, state) => {
  state.error = new MediaError(token);
  state.network = NETWORK_NO_SOURCE;
  mediaEvent(media, "error");
  refusePlays(state, "NotSupportedError", "Failed to load because no supported source was found.");
};
// playedElsewhere finds a type that browsers play. A source of any other is
// passed over without being asked for.
const playedElsewhere = /^\s*(audio|video|application)\/(3gpp2?|aac|flac|mp3|mp4|mpeg|ogg|wav|webm|x-m4[av]|x-wav)\s*(;|$)/i;
// sourcesFail tells each source in turn. A play() then goes on waiting, for
// a source to come.
const sourcesFail = (media, state) => {
  const { turn } = state;
  for (const source of sourcesOf(media)) {
    if (state.turn !== turn) return;
    const src = ownAttr(source, "src");
    const type = ownAttr(source, "type");
    const known = type === null || playedElsewhere.test(type);
    if (src && known) state.address = resolved(source, src);
    mediaEvent(source, "error");
  }
  state.network = NETWORK_NO_SOURCE;
};

// mediaNamed has a media choose anew where a script gave it a src, and one
// without any source where it was given one.
const mediaNamed = (media) => {
  if (mediaStates.has(media)) chooseMedia(media, false);
  else mediaState(media);
};
const sourceEntered = (parent) => {
  if (!(parent instanceof HTMLMediaElement)) return;
  const waits = mediaState(parent).network === NETWORK_EMPTY && ownAttr(parent, "src") === null;
  if (waits) chooseMedia(parent, false);
};

const mediaNumber = (value) => {
  const number = Number(value);
  if (!Number.isFinite(number)) throw new TypeError("The provided double value is non-finite.");
  return number;
};
const mediaRate = (name) => ({
  get() { return mediaState(this)[name]; },
  set(value) {
    mediaState(this)[name] = mediaNumber(value);
    mediaTells(this, "ratechange");
  },
});
const mediaReads = (read) => ({ get() { return read(mediaState(this)); } });
constants(HTMLMediaElement, mediaConstants);
define(HTMLMediaElement.prototype, {
  load() { chooseMedia(this, true); },
  play() {
    const state = mediaState(this);
    if (state.error) {
      return Promise.reject(new DOMException("The element has no supported sources.", "NotSupportedError"));
    }

    if (state.network === NETWORK_EMPTY) chooseMedia(this, true);
    state.wanted = true;
    const played = new Promise((_, refuse) => { state.asked.push(refuse); });
    if (state.paused) {
      state.paused = false;
      mediaTells(this, "play");
      mediaTells(this, "waiting");
    }
    if (state.idle) {
      state.idle = false;
      state.network = NETWORK_LOADING;
      inTurn(this, () => mediaFails(this, state));
    }

    return played;
  },
  pause() {
    const state = mediaState(this);
    if (state.paused) return;

    state.paused = true;
    mediaTells(this, "timeupdate");
    mediaTells(this, "pause");
    inTurn(this, () => {
      if (state.paused) refusePlays(state, "AbortError", "The play() request was interrupted by a call to pause().");
    });
  },
  canPlayType() { return ""; },
});
accessors(HTMLMediaElement.prototype, {
  networkState: mediaReads((state) => state.network),
  readyState: { get() { return mediaConstants.HAVE_NOTHING; } },
  error: mediaReads((state) => state.error),
  currentSrc: mediaReads((state) => state.address),
  paused: mediaReads((state) => state.paused),
  ended: { get() { return false; } },
  seeking: { get() { return false; } },
  duration: { get() { return NaN; } },
  buffered: { get() { return new TimeRanges(token); } },
  played: { get() { return new TimeRanges(token); } },
  seekable: { get() { return new TimeRanges(token); } },
  currentTime: {
    get() { return mediaState(this).time; },
    set(value) { mediaState(this).time = mediaNumber(value); },
  },
  volume: {
    get() { return mediaState(this).volume; },
    set(value) {
      const volume = mediaNumber(value);
      if (volume < 0 || volume > 1) {
        throw new DOMException(`The volume provided (${volume}) is outside the range [0, 1].`, "IndexSizeError");
      }
      const state = mediaState(this);
      if (state.volume === volume) return;
      state.volume = volume;
      mediaTells(this, "volumechange");
    },
  },
  muted: {
    get() { return mediaState(this).muted; },
    set(on) {
      const state = mediaState(this);
      if (state.muted === Boolean(on)) return;
      state.muted = Boolean(on);
      mediaTells(this, "volumechange");
    },
  },
  playbackRate: mediaRate("rate"),
  defaultPlaybackRate: mediaRate("usualRate"),
  preservesPitch: {
    get() { return mediaState(this).pitch; },
    set(on) { mediaState(this).pitch = Boolean(on); },
  },
  srcObject: {
    get() { return mediaState(this).stream; },
    set(stream) { mediaState(this).stream = stream === undefined ? null : stream; },
  },
});
accessors(HTMLVideoElement.prototype, {
  videoWidth: { get() { return 0; } },
  videoHeight: { get() { return 0; } },
});
for (const Class of [HTMLMediaElement, HTMLVideoElement, HTMLAudioElement, MediaError, TimeRanges]) {
  Object.defineProperty(Class.prototype, Symbol.toStringTag, { value: Class.name, configurable: true });
}
