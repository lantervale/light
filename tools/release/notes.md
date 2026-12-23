## light v0.2.15

light is a small web browser written from scratch in Go on the [ember](https://github.com/lantervale/ember) engine.
It fetches a page, builds it, lays it out and draws it with its own HTML and CSS code: there is no WebKit, Blink or
Gecko in it. Scripts run in V8 on macOS, Linux and Windows. It is a demo of how far ember's UI goes on real pages,
not a browser to live in.

## What is new

This version runs on [ember v0.2.8](https://github.com/lantervale/ember/releases/tag/v0.2.8).

- **A click that closed light:** a page could make light quit on one click. It took a label whose `for` names itself
  (`<label id="a" for="a">`), or labels that name each other. Such a label now names nothing and the click does
  nothing, as in Chrome. v0.2.11 and v0.2.14 both have this crash.
- **A style sheet that closed light:** a page could make light quit as it loaded, with a rule whose `:has()` holds only
  selectors with a namespace, such as `section:has(svg|p)`. v0.2.13 and v0.2.14 both have this crash.
- **A label that names another label** did what a click on that other label does. It now does nothing, as in Chrome.
- **Scrolling and sizes, for scripts:** a page reads where it is scrolled, scrolls itself with `scrollTo`, `scroll` and
  `scrollBy`, and hears `scroll`, `scrollend` and `resize`. An element that scrolls hears its own `scroll` and
  `scrollend`. `window.visualViewport`, `IntersectionObserver` and `ResizeObserver` are there.
- **The mouse, for scripts:** a page hears the left button go down and come up, each when it happens, where it heard
  both at the release. It hears the pointer move, and what it comes over and leaves. Menus a script opens on hover
  work, and so do sliders a script drags.
- **Media queries, for scripts:** `matchMedia` answers as the page's style sheets do, and a page hears `change` when an
  answer changes.
- **`<base href>`:** sheets, scripts, pictures, fonts, links, forms and frames are read from the page's base, and a
  script that changes it is followed.
- **Measures that were wrong:** a mouse event's `offsetX` and `offsetY` are from its target, and its `pageX` and
  `pageY` follow the scroll. A script that measures a zoomed page gets the sizes drawn. On Windows,
  `performance.now()` moves in steps of 0.1 ms.
- **The page menu on macOS:** a right click on selected text also has Look Up, Translate, Share and Services.
- **Developer tools:** the Inspector rests while the page scrolls, and gives an element's place in the page. The
  Performance tab shows the GPU time of a frame drawn in one pass, names functions that were already busy when the
  recording began, and on Windows no longer shows a short frame as 0 ms.
- **Crash log:** a light given a folder with `--dir` writes its `crash.log` there, and no longer over the one of the
  light you have installed.
- **Faster:** scripts that look up elements or unknown names no longer walk the whole page. Long preformatted text is
  laid out faster. A very long line shows at once, where light could stand still on it for a long time.
- **Drawing:** a box of vertical text keeps its width and height as the window changes size, and boxes stay in place as
  CSS columns come and go. What is scrolled into view stops clear of the scrollbars.

v0.2.14 brought the connection and certificate panel and the system's right-click menu:
its [notes](https://github.com/lantervale/light/releases/tag/v0.2.14) say more.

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
- On Linux a copy is text only: its markup does not reach the clipboard.
- Only the macOS app (Apple silicon) was run before this release, built from the same source: in a hidden run, with no
  window on screen, it started, loaded a page, followed a click to another and drew it. The other archives were built
  and packed by the release workflow and not run.

The reference lists [what it does not do](https://github.com/lantervale/light/blob/main/docs/reference.md#what-it-does-not-do) in full.

## Checking a download

`light_<version>-checksums.txt` lists the SHA-256 of every file of the release and is signed with cosign
(`.sigstore.json` beside it); each archive has its SBOM (`.sbom.json`).
