# Process separation: the facts

This is a draft to decide from, not a decision. It says what light does today, what was measured, what Chrome does,
and three shapes light could take. Nothing of it is built.

Read on `main` of 27 December 2026 (0209f5f, ember 2ddad453). What was measured, where and how is under
[Measures](#measures).

## In short

- **light is one process and draws from one thread.** Script, style, layout, paint and the GPU's commands take turns
  on it. While one of them runs, the window hears no key, does not scroll and draws nothing.
- **Loading is where it hurts.** One frame takes up to 279 ms on Wikipedia (mostly layout) and 237 ms on GitHub
  (mostly script). Once a page is loaded, 95 frames of 100 take under 19 ms on both.
- **Script and the page cannot be apart.** Loading one Wikipedia article makes 24,264 calls from script into light. As
  messages between two processes, waiting for them alone would take about 170 ms.
- **The page and the window can be apart.** What one gives the other is small: the page's drawing one way, the input
  the other. All three shapes below cut there.
- **Speed and safety are two different things to buy.** A thread for each page buys the speed. Only processes buy
  safety: a page that crashes light, or takes it over, gets everything today.

## What runs where today

| Work | Where it runs | What it holds up |
|---|---|---|
| The window, keys, pointer | The main thread; macOS allows no other | – |
| light's own look (tabs, address, tools) | The main thread, in the frame | The frame |
| A page's scripts | A goroutine for each entry into V8. The frame **waits** for it, up to 1 s | The frame, then nothing but the page |
| Style, layout, paint | The main thread; also the script's goroutine, when a script reads a size | The frame |
| GPU commands | The main thread, one device for all windows | The frame |
| Reading HTML, building the page | A goroutine for each load | Nothing |
| Requests | A goroutine each; 32 sheets and scripts at once a page, 6 pictures, 6 fonts | Nothing |
| Reading a sheet, decoding a picture | The goroutine that fetched it, for most | Nothing |
| Cookies, `localStorage` | In memory, under a lock, on the caller's goroutine | The caller |
| IndexedDB | In memory on the script's turn; a goroutine writes the files | The script, then nothing |
| WebDriver, developer tools | Commands wait for a frame and run in it | The frame |
| The language model | **A process of its own**, `light-model`, over its standard input and output | Nothing |

So the network, reading a page and the model are already off the frame. What is left on it is the page itself, once
built, and the window.

light has no system sandbox: a page's scripts are kept in by V8 and by light's own checks alone.

## What they share

- **The tree.** The page the scripts change, the page that is laid out and the page that is drawn are one tree in
  memory (ember's `ui.Document`). A page is a node of the window's own tree. An iframe is a node of its page's.
- **V8.** Documents of one origin in one tab share an engine, as they must: they reach each other's objects. Every
  other document has its own. Two engines could run at once; today they do not, as the frame waits for each.
- **The profile.** Settings, history, cookies, storage, downloads and the HTTP client are one object for all windows,
  each part with its lock.
- **Fonts, pictures, the glyph atlas and the GPU device**, for all windows.
- **light's own features reach into the page.** 18 files of `internal/app` read or change a page's document directly:
  find in page, selection, translation, page categories, the context menu, the tools, WebDriver. Each would have to
  ask by message.

## Where they wait for each other

1. **The frame waits for the script.** Every entry, a click, a timer, a script of the page, is waited for. After 1 s
   the window goes on without it; the late script then gets 8 ms of each frame. After 5 s the user is asked.
2. **The script waits for the frame**, for what only the frame may do: the view's size, the title, a navigation, a
   question. Each time is a hand-over between two goroutines.
3. **The script waits for layout.** It reads a size, so the page is styled and laid out there and then.
4. **All documents of a tab wait** while one of them shows `alert`, `confirm` or `prompt`, as the web asks.
5. **The frame waits for layout and style** of the whole page after a big change: the 211 ms on Wikipedia.

### What a frame spends

On an M4, in ms, mean of each frame. "Longest" is the longest frame of three runs.

| Page | Script | Style | Layout | Paint | GPU | Frames over 50 ms | Longest |
|---|---|---|---|---|---|---|---|
| Wikipedia, load | 8.9 | 5.0 | 9.5 | 0.7 | 1.8 | 10 of 79 | 279, layout 211 |
| GitHub, load | 13.1 | 7.3 | 0.6 | 0.6 | 2.3 | 15 of 156 | 237, script 231 |
| react.dev, load | 6.2 | 2.3 | 3.0 | 1.0 | 2.1 | 12 of 87 | 114, script 82 |
| Wikipedia, scroll | 1.6 | 0.3 | 0.4 | 1.5 | 3.2 | – | – |
| GitHub, scroll | 1.6 | 0.0 | 0.0 | 2.0 | 4.3 | – | – |
| react.dev, scroll | 5.5 | 0.8 | 0.3 | 1.8 | 6.4 | – | 50, script 42 |

Two things need no separation at all:

- The GPU stage is the largest steady cost, 3 to 8 ms a frame.
- About 1 ms of "script" at rest is light asking macOS where its window is, at every frame. That is
  [#355](https://github.com/lantervale/light/issues/355).

## What Chrome separates

| Process | How many | What it does |
|---|---|---|
| Browser | 1 | The window, the tabs, input, what each site may reach |
| Renderer | One for each site, reused past a soft limit | Script, DOM, style, layout, paint; in a sandbox |
| GPU ("Viz") | 1 | Draws for everyone, puts the pages and the window together |
| Network, storage | 1 each, may live in the browser's | Requests; files |
| Utility | As needed | Small or risky work |

- **Script and DOM stay on one thread**, the renderer's main thread. Chrome never separates them.
- **Scrolling is on another thread** of the same process, the compositor's. It keeps the page's last drawing and moves
  it while script runs. That is why a page with a long script still scrolls.
- **The price** of a process for each site, by Chrome's own paper: 9 to 13 % more memory, and pages that load under
  2.25 % slower.

Sources: [RenderingNG architecture](https://developer.chrome.com/docs/chromium/renderingng-architecture), [Process
model and site
isolation](https://chromium.googlesource.com/chromium/src/+/main/docs/process_model_and_site_isolation.md), [Site
Isolation, USENIX Security 2019](https://www.usenix.org/conference/usenixsecurity19/presentation/reis).

## The calls of scripts into light

| Page, load | Calls | Inside them | A call | Called most |
|---|---|---|---|---|
| The article, before | 24,171 | 96 to 118 ms (M1 Max, busy) | 4 to 5 µs | whose document a node is of (half of all) |
| The article, with [#433](https://github.com/lantervale/light/pull/433) | 13,152 | 122 ms (M1 Max, busier) | – | a node's name, `matches`, a node's parent |
| GitHub, before | 38,679 | 69 ms (M4) | 1.8 µs | `contains` (13,204) |
| GitHub, with #433 | 24,670 to 25,605 | 62 to 66 ms (M4) | 2.6 µs | `getAttribute` (3,788), `matches` (3,516) |

- At rest, GitHub makes no call. 20 steps of the wheel make 3,528 on GitHub (3,443 with
  #433) and about 3,700 on the article (3,491).
- [#426](https://github.com/lantervale/light/pull/426) makes each call cross from script to light once, not about six
  times: 11.4 µs before and 3.3 µs after for reading one attribute (M1 Max, busy), and 41 ms less script on the French
  article's language panel (M4).

On GitHub a third of the calls are gone but little of the time: those were the cheapest ones. A load's script takes
29 ms less (M4).

Fewer calls make the first cut below cheaper, but they do not change its nature: a script still waits for each answer.

## What each cut would cost and buy

**Script from the page (DOM).** Buys a frame that never waits for script, but the page still stops for layout. Costs a
message for each call: 24,264 while the article loads, 187 for each step of the wheel. At 7 µs a message, that is 170
ms of waiting on load and 1.3 ms a step; 92 ms on load with #433. The calls answer something, so they cannot be sent without waiting. Chrome
does not do it.

**The page (script, DOM, style, layout) from the window.** Buys a window that always answers: scroll, tabs and stop
work through any long frame above, script or layout. ember is part of the way: a page's drawing is already kept in
pieces, and a scroll moves a piece without painting (decision 0286). Costs:

- The drawing must be handed over whole, once a frame. A long page's scroll frame was 10,000 vertices of 68 bytes,
  about 680 KB, before those pieces were kept; sending 1 MB to another process takes 0.7 to 1.4 ms here.
- Scroll, hover and the caret must work on the last drawing, then agree with the page. A page that cancels the wheel
  (`preventDefault`) must be asked first, or told after.
- The 18 files that reach into the page must ask instead, and wait for an answer or keep a copy.
- The page's document leaves the window's tree: ember needs a node that shows a drawing it did not lay out.

**The GPU from the window.** Buys a window that outlives a driver's crash, and paint that goes on while the GPU's
commands are made. Costs a second copy of every picture and glyph on the way. The device already lives in one place.

**The network and storage.** Buy nothing in speed: they are off the frame already. In a process of their own, they buy
that a page taken over cannot read another site's cookies or files; that is worth something only once pages are in
processes too. Two calls are answered at once by the web's rules, `document.cookie` and `localStorage`: each becomes a
message that a script waits for.

**One site from another.** Buys that a page which crashes takes down its site and not light, and that memory of one
site is out of reach of another. Costs memory: an empty light takes 77 MB before any page, and a page's process would
carry some of it (V8, fonts, light's own script); how much is not measured. Starting one takes 0.1 to 0.3 s, unless
one is kept ready.

## Three shapes

### 1. One process, a thread for each page

The window keeps the main thread. Each group of documents that share an engine gets a goroutine that owns its tree,
its scripts, its style and its layout, and hands the window a finished drawing.

- **Buys:** the window answers during any long frame. Two pages, or a page and another site's iframe, work at once.
- **Does not buy:** safety. A crash or an attack still reaches all of light.
- **Costs:** the cut between page and window, in ember and in light. No messages to define, no copies: a drawing is
  handed over by its address.
- **Already true:** four documents of ember laid out at once, 300 rows each, showed no race under Go's detector.
  Painting, scripts and iframes at once were not tried.
- **Risk:** anything still shared by mistake is a race, found late. The race detector finds only what a test runs.

### 2. Two processes: the window, and the pages

One process for the window, the GPU, the network and storage. One for all pages, in a sandbox, with a thread for each
as in shape 1.

- **Buys:** all of shape 1. A crash of a page closes the pages, not the window, the downloads or the history. A page
  taken over finds no file and no network of the system, only what the window lets it ask.
- **Does not buy:** one site kept from another.
- **Costs:** shape 1, then everything between page and window as messages, a drawing sent each frame, pictures and
  fonts in memory both can read, and a sandbox for each system (macOS, Windows, Linux), which light has never had.
- **Known ground:** `light-model` is a process light starts, talks to and ends.

### 3. A process for each site, as Chrome

Shape 2, with as many page processes as sites, and an iframe of another site in the process of that site.

- **Buys:** all of shape 2, and one site kept from another, in memory and in crashes.
- **Costs:** shape 2, then memory for each site (not measured), a frame put together from the drawings of several
  processes, input and focus that cross them, and rules on which sites share a process when there are too many.
- **What light has:** which documents belong together is already decided, as they share an engine (`pkg/frames`,
  "kin").

The three stack: the cut between page and window is the same in each, and is the larger part of the work in ember.
Shape 1 does not have to lead further, and shapes 2 and 3 do not have to be decided to start it.

## What is not known

- What a drawing weighs today, in bytes a frame, with ember's kept pieces.
- How much memory a page's process would share with the others. The 77 MB is the whole of an empty light.
- What a sandbox would let V8 and ember's page side do on each system. A page side that makes no GPU call helps.
- Whether painting on several threads is safe, and what the glyph atlas needs for it.

## To decide

1. What comes first: a window that always answers, or pages that cannot harm the rest?
2. May a page show its last drawing while its own work is late, as Chrome does? It scrolls at once, and can show an
   old state for a moment.
3. How much memory may an open site cost?
4. Do all three systems have to have the same shape from the start?

## Measures

| What | How | Machine |
|---|---|---|
| Time of a frame | light b63129d on ember cf1b69b6, recorded pages, 3 runs, hidden window at 54 frames a second | M4 |
| Calls of scripts | The article "World War II", recorded; 2 runs, 24,264 and 24,293 calls; 96 to 118 ms inside light. Branch `light-dev/measure-host-calls` | M1 Max |
| Calls, with #433 | The same page; 1 run, 13,152 calls. Branch `light-dev/measure-fewer-calls` | M1 Max |
| Calls on GitHub | The repository page, recorded; 3 runs, 38,667 to 38,679 calls; 92.2, 69.0 and 69.0 ms | M4 |
| Messages | Two Go programs over a Unix socket, 20,000 round trips of 64 bytes: median 7 µs, fastest 3 µs, 99th of 100 56 µs | M1 Max |
| An empty light | `about:blank`, hidden, 2 runs: 77 MB of its own (151 MB with what it shares), answers after 0.11 and 0.27 s | M1 Max |
| The article in light | 540 and 623 MB, what it shares included, after 20 scrolls | M1 Max |

The M1 Max was busy with other work (load 35 to 50), so its times are longer than on a machine at rest. The counts do
not depend on it.
