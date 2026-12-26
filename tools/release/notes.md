## light v0.2.16

light is a small web browser written from scratch in Go on the [ember](https://github.com/lantervale/ember) engine.
It fetches a page, builds it, lays it out and draws it with its own HTML and CSS code: there is no WebKit, Blink or
Gecko in it. Scripts run in V8 on macOS, Linux and Windows. It is a demo of how far ember's UI goes on real pages,
not a browser to live in.

## What is new

This version runs on [ember v0.2.9](https://github.com/lantervale/ember/releases/tag/v0.2.9), commit 3d55a47f.

- **Two pages that took all the memory:** a style sheet could make light run out of memory and stop, with a custom
  function whose default calls itself, or with custom properties that double at each step. light now stops both early.
  v0.2.15 has this fault.
- **Faster scripts:** a script that uses an element by its bare name (`container` for `<div id="container">`) no
  longer waits for the window at each use. A test page that does it 75,000 times takes 3.6 s of processor time, where
  v0.2.15 takes 8.4 s.
- **Symbols shown as "?":** a star, a warning sign or another symbol could be drawn as "?" when a page showed it
  early. It is now drawn.
- **Gradients:** a hard stop between two colours is sharp, without a half-tone line along it.
- **Japanese on macOS 26.6 and later:** kana in a page that names no language is drawn with the font macOS itself
  picks.
- **`<details>`:** its summary shows first, wherever the page writes it.
- **SVG:** text on a path follows `side="right"`.
- **What a script reads back:** `getComputedStyle` gives gradients, `url()` with its options, and custom properties as
  Chrome does in many more cases. `@property` and `@function` rules are followed when a page adds them later.
- **Fonts:** a font a page has used is kept, so the next page that uses it has it at its first layout. The `load`
  event waits for the fonts the page asked for, as in Chrome.
- **Positions a script reads:** `getBoundingClientRect` gives them without rounding to the pixel, and `getClientRects`
  gives one rectangle for each line or column.
- **Inside:** ember's interface engine no longer contains the CSS language, and light now asks for the default look of
  a page itself. Pages are meant to look the same: three test pages are drawn the same, to the pixel, before and after
  light asks for it.

**Time and memory** on two pages of Wikipedia, on an Apple M4, against v0.2.15, five runs of each in turn:

| Page | GPU time a frame | CPU time a second |
|---|---|---|
| Home page, scrolling | 3.00 ms, was 3.00 | 347.9 ms, was 349.9 |
| Article, at rest | 3.29 ms, was 3.30 | 280.9 ms, was 280.4 |
| Article, scrolling | 3.23 ms, was 3.15 | 388.5 ms, was 395.1 |

Memory at rest is level: the middle frame of the article allocates 86 to 89 KB, was 86 to 90. One frame of about 5 MB,
with a garbage collection in it, falls in the five seconds measured more often than before: in about 31 runs of 47,
against 5 of 29. The cause is not known (lantervale/ember#1380).

**What was measured** (web platform tests, against v0.2.15). They ran on ember f82709c9; of the code light uses, only
how gradients are drawn has changed since. `css-images` and `css-backgrounds`, 1,190 tests, were run again before and
after that change: all 8,246 results are the same.

| Tests | Checks won | Lost |
|---|---|---|
| All of `css/`, 34,492 tests | 829 | 254 |
| `html/`, `dom/` and others, 2,930 tests | 93 | 1 |

237 of the 254 are two `shape-outside` files that timed out while the machine was slow, cause not found; both pass
whole in 4 reruns of 4. The figure that stands is 17 lost in `css/`:

- 7 for page cuts that light hid before (lantervale/ember#1322), 1 for a table row not laid out again
  (lantervale/ember#1321), 1 for edges apart by a remainder (#399).
- 4 for a negative corner radius set by a script, which now reads back as 0 (lantervale/ember#1344). A still corner is
  drawn the same; one that then moves in a transition rounds too early.
- The other 4 come and go from one run to the next.

The one lost in `dom/` is an old fault, in v0.2.15 as well: a test page that reads a list of elements in a very long
loop ends in about 25 seconds, or has not ended after 180 (#404).

12 more checks depend on what ran before: a script can now measure before the page's font is there, when no page
before brought it. Chrome does the same in a fresh browser. They pass in this run and were lost in the one before.

**What was not covered:** the tests of `html/rendering`, 827 files on how HTML's own elements and old attributes look,
have never been run on light.

v0.2.15 brought scrolling, sizes and the mouse to a page's scripts:
its [notes](https://github.com/lantervale/light/releases/tag/v0.2.15) say more.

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
- No cache, no sign-in prompt (401, 407), no file upload or `multipart/form-data` form, no AVIF, and
  `window.open` opens nothing.
- Of the mouse, a page's scripts do not hear the right and middle buttons or a double click, and there is no touch.
  Pointer capture does nothing: a slider or a map that counts on it stops following once the pointer leaves it. A page
  is not told that the pointer left the window, nor what comes under a still pointer as the page moves. A `mousedown`
  a script prevents still moves the focus and selects text.
- It draws what ember's UI draws: many pages look right, many do not.
- A repeating gradient (`repeating-linear-gradient`, `repeating-radial-gradient`) and a gradient in `border-image`
  draw nothing. This is not new: v0.2.15 does the same (lantervale/ember#1379).
- On Linux a copy is text only: its markup does not reach the clipboard.
- Only the macOS app (Apple silicon) was run before this release, built from the same source: in a hidden run, with no
  window on screen, it started, loaded a page, ran a script, answered a click and drew it. The other archives were built
  and packed by the release workflow and not run.

The reference lists [what it does not do](https://github.com/lantervale/light/blob/main/docs/reference.md#what-it-does-not-do) in full.

## Checking a download

`light_<version>-checksums.txt` lists the SHA-256 of every file of the release and is signed with cosign
(`.sigstore.json` beside it); each archive has its SBOM (`.sbom.json`).
