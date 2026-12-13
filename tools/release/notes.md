## light v0.2.8

light is a small web browser written from scratch in Go on the [ember](https://github.com/lantervale/ember) engine.
It fetches a page, builds it, lays it out and draws it with its own HTML and CSS code: there is no WebKit, Blink or
Gecko in it. Scripts run in V8 on macOS, Linux and Windows. It is a demo of how far ember's UI goes on real pages,
not a browser to live in.

## What is new

light now runs on [ember v0.2.0](https://github.com/lantervale/ember/releases/tag/v0.2.0). Through light, ember
passed 78.1% of the css web-platform-tests in its last whole run.

- **On macOS:** light's menus show in the menu bar; Open File…, Save Page As and files or links handed over by
  the Finder go through the system's dialogs; Find in page sits in the Edit menu.
- **Notifications:** the Notification API on the system's notifications, with a permission per site asked from
  the address field and answered in the settings.
- **Dialogs:** the dialog element, modal or not, with close requests, `closedby` and light dismiss; a page hears
  its keys first, so Esc reaches its modal dialog.
- **Pictures:** an img tells of its picture by `load` or `error`, `complete` and `decode()`.
- **Fonts:** a page that names no font-family is drawn in Times, as in Chrome.
- **Translation:** page scripts reach the on-device model through the Translator and Language Detector APIs.
- **CSS from scripts:** CSS Typed OM's values and style maps, `CSS.registerProperty` and `@property`,
  `@position-try`, nested style rules in CSSOM, `getComputedStyle` of a pseudo-element, iterable styles, web
  animations, `getAnimations` of transitions, and animation and transition events.
- **Selectors and elements:** `:has()` with `+` and `~`, `:dir()`, `:heading`, shadow-tree and highlight selectors,
  unknown and custom elements, `dir=auto` without a strong character read as ltr.
- **Scrolling and geometry:** an element scrolls by script, `scrollWidth` and `scrollHeight`, DOMMatrix of a
  transform list.
- **Tests:** the flaky app tests now wait on events with a guard, and lint runs from a clean clone and on Linux.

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
- It draws what ember's UI draws: many pages look right, many do not.
- On Linux a copy is text only: its markup does not reach the clipboard.
- Only the macOS app (Apple silicon) was started by hand before this release; the other archives were built and
  packed by the release workflow and not run.

The reference lists [what it does not do](https://github.com/lantervale/light/blob/main/docs/reference.md#what-it-does-not-do) in full.

## Checking a download

`light_<version>-checksums.txt` lists the SHA-256 of every file of the release and is signed with cosign
(`.sigstore.json` beside it); each archive has its SBOM (`.sbom.json`).

## Notes

- The macOS build was made on a Mac, as GitHub's macOS runners started no job on the release day. The checksums
  file is not signed.
