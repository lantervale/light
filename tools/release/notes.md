## light v0.2.18

light is a small web browser written from scratch in Go on the [ember](https://github.com/lantervale/ember) engine.
It fetches a page, builds it, lays it out and draws it with its own HTML and CSS code: there is no WebKit, Blink or
Gecko in it. Scripts run in V8 on macOS, Linux and Windows. It is a demo of how far ember's UI goes on real pages,
not a browser to live in.

## What is new

Files light saves are now marked as downloaded, so the system warns before opening them.

This version is v0.2.17 with that change alone, on the same ember (v0.2.10). v0.2.17's
[notes](https://github.com/lantervale/light/releases/tag/v0.2.17) say what that version brought.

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
- Eight web platform checks that passed on v0.2.16 fail since v0.2.17, in five files, none of them holding the release: a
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
