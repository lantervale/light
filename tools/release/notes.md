## light v0.2.17

light is a small web browser written from scratch in Go on the [ember](https://github.com/lantervale/ember) engine.
It fetches a page, builds it, lays it out and draws it with its own HTML and CSS code: there is no WebKit, Blink or
Gecko in it. Scripts run in V8 on macOS, Linux and Windows. It is a demo of how far ember's UI goes on real pages,
not a browser to live in.

## What is new

This version runs on [ember v0.2.10](https://github.com/lantervale/ember/releases/tag/v0.2.10), commit 32f71a2c, and
comes from light commit de1c5f5.

- **Much less work at rest and on a hover:** against v0.2.16, on an Apple M4 beside a busy thread, github.com on a
  hover takes 119 ms of processor time a second where it took 235, and the Wikipedia article at rest takes 62 where it
  took 162. The graphics processor's time falls on every page and scenario measured (the table below).
- **Pages that load and resize faster:** github.com's style work on a resize falls from 5.70 to 2.29 ms a frame; the
  slowest 5 % of frames while github.com loads take 101 ms where they took 162, and the Wikipedia article's 75 where
  they took 120.
- **A script's calls into light cross once** (#426): the French Wikipedia page's language panel takes 41 ms less script
  time (165.2 to 123.8 ms). Scripts ask light once for what has not changed (#433): while github.com loads, calls from
  script into light fall by 36 %. The engine reads a static list without calling light (#405): one indexed read of a
  100-item list takes 51 ns of processor time where it took 420. A page at rest is not walked for its stylesheets
  (#429).
- **Forms:** a page hears `formdata` before its form goes and changes what it sends, and `new FormData(form, submitter)`
  gives the same list (#443). A form goes as `multipart/form-data`, files included; a script gives a file field its
  files through a `DataTransfer`. `requestSubmit()` checks the form first. A form a script sends as its button is
  clicked goes once, not twice (#445). A control no one can change misses no value, and a required date, time, week,
  month or number that does not read counts as empty (#446). A form a script sends shows in the frame it names (#436).
- **Frames:** an `iframe` a script puts in the page with no address loads at once, before the script goes on (#441), and
  a frame that left the page no longer takes a form meant for the next frame of the same name. A script reads a frame it
  just resized at its new size (#422).
- **What a page hears and can do:** it hears the pointer leave the window (#412) and what comes under a still pointer
  (#413); it hears `selectionchange` (#438); a script selects the page's text (#434); `document.fonts` sees a sheet the
  script just added (#420); a page's scripts wait for the sheets an `@import` names (#435); light's own script is none
  of the page's time budget (#437), which on a busy machine could leave a page with no scripts at all.
- **What a script reads back:** an `@function` rule reads as a `CSSFunctionRule`, with its test arguments (#423, #428);
  a radius a script sets below zero reads back as set (#406); an invalid custom property reads as empty (#418); edges
  that touch read as one (#419); computed inline and block sizes are those of the box (#430).
- **Inside:** the elements come from `ember/html` (#407). light follows ember's moving pins (#408, #410, #421, #432,
  #439, #442, #447). A sampled run lasts until V8 has sampled it enough (#409), and the rendering bench reports a
  frame's median allocation beside the mean (#411).

ember's own changes since v0.2.9 reach light through this version: repeating gradients and a gradient in `border-image`
are drawn, `image-set()` works wherever an image goes, a container a script names restyles what it holds, kept layouts
hold among floats and absolute boxes, and a long list of differences with Chrome in what a script reads back are
closed. The [ember v0.2.10 notes](https://github.com/lantervale/ember/releases/tag/v0.2.10) list them.

**Time on two pages**, on an Apple M4 (macOS 26.4), against v0.2.16 as tagged, both beside a busy thread, five
interleaved runs of each, hidden at 60 fps; medians, v0.2.16 to this version:

| Page, scenario | CPU time a second | GPU time a frame | Slowest 5 % of frames |
|---|---|---|---|
| github.com, hover | 235 ms, now 119 | 7.05 ms, now 2.79 | level |
| github.com, at rest | 14 ms, now 10 | 10.62 ms, now 3.27 | 1,944 ms, now 1,654 |
| github.com, resize | 709 ms, now 492 | 5.62 ms, now 3.13 | 34.5 ms, now 28.6 |
| github.com, load | 998 ms, now 904 | 2.33 ms, now 2.02 | 162 ms, now 101 |
| github.com, scroll | 200 ms, now 184 | 4.09 ms, now 3.54 | level |
| Wikipedia article, at rest | 162 ms, now 62 | 3.32 ms, now 2.40 | level |
| Wikipedia article, hover | 166 ms, now 74 | 3.29 ms, now 2.50 | level |
| Wikipedia article, scroll | 352 ms, now 289 | 3.11 ms, now 2.26 | level |
| Wikipedia article, resize | 407 ms, now 358 | 2.65 ms, now 2.19 | level |
| Wikipedia article, load | 994 ms, now 958 | 1.58 ms, now 1.44 | 120 ms, now 75 |

Processor time a second is the figure to read: on a machine with nothing else to do, the cores slow down when light does
less, and the same work then shows as more milliseconds in one stage. The Wikipedia article's load shows more style
work a frame in the recording (17,777 restyled elements, now 24,493), because it now ends sooner and a burst of restyling
now falls inside the recording; the page is the same work, reached about 60 ms sooner (lantervale/ember#1625).
No stage of any other row rises by more than 0.1 ms. Memory was not measured for this version.

**What was measured** (web platform tests, against v0.2.16, on the same 37,422 files): **333,943 checks pass, where
330,522 passed on v0.2.16 (3,421 more)**, with no crash. The eight checks that passed on v0.2.16 and fail now
are listed under Known limits.
v0.2.16's [notes](https://github.com/lantervale/light/releases/tag/v0.2.16) say what that version brought.

## What to download

| System | Archive | Scripts |
|---|---|---|
| macOS 13 or later, Apple silicon | `light_<version>_darwin_arm64.dmg` | yes (V8) |
| macOS 13 or later, Intel | `light_<version>_darwin_amd64.dmg` | yes (V8) |
| Linux, x86-64 (glibc 2.35 or later) | `light_<version>_linux_amd64.tar.gz` | yes (V8) |
| Linux, arm64 (glibc 2.35 or later) | `light_<version>_linux_arm64.tar.gz` | yes (V8) |
| Windows 10 or later, x86-64 | `light_<version>_windows_amd64.zip` | yes (V8) |

On macOS, Homebrew installs it too: `brew install --cask lantervale/tap/light`.

## What is in an archive

- **macOS**: a disk image holding `light.app` and a link to Applications. Inside the app: `Contents/MacOS/light`
  (the browser), `Contents/Frameworks/libwgpu_native.dylib` (the wgpu-native library it draws with),
  `Contents/Helpers/light-model` (see the model below), and the icon, the licences and the README in
  `Contents/Resources`.
- **Linux**: one folder holding `light`, `libwgpu_native.so`, `light-model`, `light.desktop`, `light.png`, the
  licences and the README.
- **Windows**: one folder holding `light.exe`, `wgpu_native.dll`, `light-model.exe`, the licences and the README.

## How to run it

- **macOS**: open the disk image and drag `light.app` onto Applications. **The app is not notarized by Apple**:
  there is no Apple Developer identity behind it, and it is only signed ad hoc. macOS therefore refuses to open it
  the first time. Either right-click (or Control-click) `light.app` and choose **Open**, and where macOS 15 or later
  still refuses, open System Settings → Privacy & Security and choose **Open Anyway**; or run this once in a
  terminal: `xattr -dr com.apple.quarantine /Applications/light.app`. Installed with
  `brew install --cask lantervale/tap/light`, it opens at once: the cask runs that command for you.
  From a terminal, light is `/Applications/light.app/Contents/MacOS/light` (`--help` lists what it takes).
- **Linux**: unpack and run `./light` from its folder; `libwgpu_native.so` and `light-model` must stay beside it. It
  needs a Vulkan driver with the Vulkan loader, X11 (or XWayland) and ALSA; on Debian and Ubuntu:
  `sudo apt install libvulkan1 libx11-6 libxrandr2 libxinerama1 libxcursor1 libxi6 libxxf86vm1 libasound2`.
  `light.desktop` and `light.png` are there for a menu entry: they name `light`, so they work once `light` is on
  your `PATH` and you copy them to `~/.local/share/applications/` and `~/.local/share/icons/`.
- **Windows**: unzip and run `light.exe`; `wgpu_native.dll` and `light-model.exe` must stay beside it. It opens no
  console, so `light --version` prints nothing there.

## The model on this device

light can run a small language model on your machine, through `light-model`, a separate program in the archive. It
is **off by default**. Until you turn it on in the settings, under Experimental, and accept a model, nothing of it is downloaded, started
or written. Once you do, light downloads the llama.cpp libraries from `github.com/ggml-org/llama.cpp` and the model
from `huggingface.co` (1.1 or 2.5 GB), checks both against the sizes and SHA-256 this version was built with, and
runs them on your machine only.
[A model on this device](https://github.com/lantervale/light/blob/main/docs/model.md) says the rest.

## Known limits

- No notarization on macOS, no installer or package on Linux or Windows, no automatic update.
- No cache, no sign-in prompt (401, 407), no AVIF, and `window.open` opens nothing. A form goes as
  `multipart/form-data`, with the files a script gives its file field; whether a person can choose a file is not
  covered here.
- Of the mouse, a page's scripts do not hear the right and middle buttons or a double click, and there is no touch.
  Pointer capture does nothing: a slider or a map that counts on it stops following once the pointer leaves it. A `mousedown`
  a script prevents still moves the focus and selects text.
- It draws what ember's UI draws: many pages look right, many do not.
- Repeating gradients are missing inside `image-set()` and `filter()` (lantervale/ember#1562). Elsewhere they are
  drawn now, and so is a gradient in `border-image`.
- Eight web platform checks that passed on v0.2.16 fail now, in five files, none of them holding the release: a
  quirks-mode table with an image in it (lantervale/ember#1628), text with breaks under `nowrap` measured too wide (#1629), Thai text under `auto-phrase`
  with no line breaking (#1630), `steps(sibling-index(), jump-none)` refused in a transition (#1631), and an `image-set()`
  picture that `cross-origin(anonymous)` should block drawn (#1632). Three more faults are open: selected text with an
  `ß` shown as `SS` (#1563), an initial letter beside a ruby (#1558) and a masked inline split across columns
  (#1557).
- github.com's load restyles more elements than in v0.2.16, and not the same count each load: 9,194 to 11,750 where
  v0.2.16 restyled 9,065, in ten loads of each. It is the same work cut into more frames (lantervale/ember#1635):
  each frame in which the page's scripts change it restyles the same 1,400 elements or so, and shorter frames spread
  those changes over 8 or 9 frames where v0.2.16 piled them into 7. The load takes less processor time and has
  shorter slow frames than in v0.2.16 (the table above).
- On Linux a copy is text only: its markup does not reach the clipboard.
- Only the macOS app (Apple silicon) was run before this release, built from the same source: in a hidden run, with no
  window on screen, it started, loaded a page, ran a script, answered a click and drew it. The other archives were built
  and packed by the release workflow and not run.

The reference lists [what it does not do](https://github.com/lantervale/light/blob/main/docs/reference.md#what-it-does-not-do) in full.

## Checking a download

`light_<version>-checksums.txt` lists the SHA-256 of every file of the release and is signed with cosign
(`.sigstore.json` beside it); each archive has its SBOM (`.sbom.json`).
