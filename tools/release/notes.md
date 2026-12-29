## light v0.2.19

light is a small web browser written from scratch in Go on the [ember](https://github.com/lantervale/ember) engine.
It fetches a page, builds it, lays it out and draws it with its own HTML and CSS code: there is no WebKit, Blink or
Gecko in it. Scripts run in V8 on macOS, Linux and Windows. It is a demo of how far ember's UI goes on real pages,
not a browser to live in.

## Two faults of v0.2.18, repaired

- **light could close by itself on some pages.** It no longer does. If you use v0.2.18 or an older version, please update.
- **Buttons that did nothing.** On sites that prepare a dialog, a menu or a tab and show it some seconds later, its
  buttons could be dead. They answer now, however long they waited.

## What is new

It is built on ember at commit [f794ff3f](https://github.com/lantervale/ember/commit/f794ff3f9d19).

**The page inside light is made anew.** light kept each page twice, once for its scripts and once for the screen, and
held the two in step. There is one now. You see little of it: what a script changes is what shows, and there is less
to go wrong.

**What you see on pages**

- A carousel no longer slides out of its own box.
- Icons that a page keeps in one place and uses in many are drawn, and so are those a script makes. Icons sized by their box are whole.
- Bootstrap's documentation, and other pages with a grid in a grid, fit the window.
- Old pages, without today's doctype, are read as browsers read them.
- Controls with a border or a background of the page's own, colours that fade, ligatures of the Mac's own fonts and
  many smaller things are as in Chrome.
- A press between the cells of a table lands on the table, as in Chrome.
- A page shows the pictures, the frames and the downloads that its scripts made.

**The keyboard**

- A page has the keyboard as it opens, without a click in it first, and so has a field that asks for it (`autofocus`).
- The arrows and the space bar scroll the page. An arrow jumped to the next link before.
- Tab leaves a text field, and selects what is in the next one.
- Enter and Space click a page's buttons and links, and Escape, ranges, numbers and lists do what they do in Chrome.

**Long pages**

- Long articles show whole: a page is read up to 200,000 elements, where v0.2.18 stopped at 8,000.
- Where the end of a page is missing, a bar says so.

**The Tuning page, `light://tuning`**

- Three presets are new: Quality, Balanced and Speed, with the values they set. So is how long a page may be. Each value
  says what a higher and a lower one does.
- What each cache holds, with a button that empties it.

**For pages with scripts**

- A slider or a map follows the pointer until you let go, also outside of it.
- Shadow trees take slots, events and custom elements, and markup can declare them. **What is in one is not drawn yet.**
- A form with a wrong field is not sent. A field in a table is of the form it was written in.
- A script that selects in a text field gets the selection a browser gives, with its direction.
- `elementFromPoint` answers for the page as it is at that moment, which drag and drop relies on.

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
- No cache but for fonts, no sign-in prompt (401, 407), no AVIF, and `window.open` opens nothing.
- **What is inside a web component's shadow tree is not drawn** (#267). Sites built on them can look empty in places.
- You cannot choose a file in a page's file field by hand yet.
- Of the mouse, a page's scripts do not hear the right and middle buttons or a double click, and there is no touch.
- The text of a page is read up to 4 MB, which `light://tuning` sets. A longer one loses its end, and the bar says so.
- Escape does not close github.com's search (#591), and the button of a form in a dialog (`method="dialog"`) does not
  close it (#590).
- It draws what ember's UI draws: many pages look right, many do not.
- On Linux a copy is text only: its markup does not reach the clipboard.
- A few web platform checks that passed on v0.2.18 fail now, most of them on XML pages or on the look of a drop-down
  list. The [table in the pull request](https://github.com/lantervale/light/pull/589) names each with its reason, and
  [the known losses](https://github.com/lantervale/light/blob/main/tools/wpt/losses.md) say which stay.
- "Show password" on a sign-in page still shows dots.
- A page's scripts hear the letters and Enter in a text field, and no other key: the arrows do not move through a site's
  suggestions and Escape does not close them (#625).
- An svg with only a `viewBox` and a width in percent may not show in a box as wide as its content.
- The macOS app for Apple silicon was built from this code and run by hand before the release: pages, forms, the
  keyboard, a dialog, Back and Forward, a very long page, Tuning and the settings. The archives themselves were built
  and not run.

The reference lists [what it does not do](https://github.com/lantervale/light/blob/main/docs/reference.md#what-it-does-not-do) in full.

## Checking a download

`light_<version>-checksums.txt` lists the SHA-256 of every file of the release and is signed with cosign
(`.sigstore.json` beside it); each archive has its SBOM (`.sbom.json`).
