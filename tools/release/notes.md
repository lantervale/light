## light v0.2.20

light is a small web browser written from scratch in Go on the [ember](https://github.com/lantervale/ember) engine.
It fetches a page, builds it, lays it out and draws it with its own HTML and CSS code: there is no WebKit, Blink or
Gecko in it. Scripts run in V8 on macOS, Linux and Windows. It is a demo of how far ember's UI goes on real pages,
not a browser to live in.

## Leave it open

**In v0.2.19 and before, light could take more and more memory for as long as it was open.** On a Mac it could come to
many gigabytes. If you keep light open for long, please update. Three faults are repaired:

- **Pictures of a page waited in line** when the graphics chip was slower than light, and the line had no end.
- **A light behind other windows used a whole processor core** on a Mac when its page had something moving. It keeps
  the screen's pace now, as it does in front.
- **What light handed to a page's scripts was kept** until the page was closed. It is let go of at once.

With the three repaired, a light left open on a page where v0.2.19 had come to 14 GB stayed level at 485 MB for an hour
and a half. That was a build made during the work, in a window on a Mac; the released code has the same three repairs.

All these figures are from Macs. On Windows, light no longer queues frames without end where the graphics chip falls
behind; its memory was not measured on a PC.

**Closing tabs gives their memory back**, about a second later. With six long Wikipedia articles open and five of them
closed, light went from about 1,370 MB to 540 on a Mac with an M4.

## What is new

It is built on ember at commit [2de3944f](https://github.com/lantervale/ember/commit/2de3944f2186).

**The Caches tab, in the developer tools**

- It shows what light keeps in memory so as to draw faster: how much each cache holds, its limit, how often it was of
  use and what it dropped. The pages you left, kept for Back and Forward, are in it too.
- The bin at the end of a line empties that cache. A click on a line tells more of it, and Record draws its last minute.
- It takes the place of the list in `light://tuning`, where the limits stay.

**Forms**

- A page can write in a field while you type in it, and puts an emoji or a bold mark where your caret is.
- A "select all" box shows a dash when only some of its list is ticked.
- A box you ticked stays ticked when a script sets its `checked` attribute again, as some frameworks do.
- A page hears your click on a box or a button before it takes effect, and can refuse it.
- In a list where you can choose several, a page knows and sets each choice.
- "Show password" shows it.

**Back and Forward**

- Back gives you what you had typed in a page's fields, passwords left out.
- Back to the answer of a form shows that answer again. light never sends a form a second time without asking you.
- The pages your tabs left take about 256 MB together at most, and `light://tuning` sets it.

**Menus and dialogs**

- A page's button can open a dialog or a menu without a script.
- Escape closes one menu or dialog at a time, the newest first, and the page is told. It closed the dialog
  around a menu too.

**The keyboard**

- A page hears every key before light acts on it, also in a text field, and can prevent it: the arrows can walk a
  site's list of suggestions. A few keys stay light's own, as those for a new tab or to quit.
- Space clicks a button as it comes up, as in Chrome, and not if you moved away while you held it.
- On a Mac, Home, End and the page keys scroll the page from a text field.
- Tab stops at a list that scrolls, and the arrows scroll it.

**What you see on pages**

- Icons and charts that a script writes as text into an `svg` are drawn. Their place was empty.
- A `style` inside an `svg` counts for the page, though not yet for the shapes of another `svg`.
- A very long paragraph is laid out in about half a second where it took sixteen (1.5 MB of text, on a Mac).
- An `svg` keeps its proportions when the page fits it to a width, and so do pictures in a row.
- Pages whose scripts freeze their elements, as some libraries that keep a page's state do, work. Their scripts stopped
  with an error.
- A page without a title is no longer named after its first icon.
- How much of a very long page's text is read is a value of `light://tuning` now.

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

New in this version, or found while checking it:

- When a script turns a text field into a search field, or back, the caret jumps to the end of the text (#686).
- What a script writes into a `template` that stands inside an `svg` is lost (#687).
- A press outside a page's menu closes it, but the page is not told: its menu button can still look open (#677).
- A number or date field keeps a text that a script gives it and that is no number or date, where Chrome empties it. A
  colour field reads `#ff0000` and not `red`, which it takes for black (#669).
- 21 web platform checks that passed on v0.2.19 fail now. Most are the first two lines here, and fields that a script
  turns into a colour field or a radio button.

As before:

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
- On macOS a page's scripts do not hear the keys of light's own menus, as Cmd+F, and hear nothing of a word while an
  input method composes it.
- Before the release this code was tested on a Mac with Apple silicon, without a window: all its own tests, and
  many of the web platform's beside v0.2.19. The archives themselves were built and not run.

The reference lists [what it does not do](https://github.com/lantervale/light/blob/main/docs/reference.md#what-it-does-not-do) in full.

## Checking a download

`light_<version>-checksums.txt` lists the SHA-256 of every file of the release and is signed with cosign
(`.sigstore.json` beside it); each archive has its SBOM (`.sbom.json`).
