## light v0.2.21

light is a small web browser written from scratch in Go on the [ember](https://github.com/lantervale/ember) engine.
It fetches a page, builds it, lays it out and draws it with its own HTML and CSS code: there is no WebKit, Blink or
Gecko in it. Scripts run in V8 on macOS, Linux and Windows. It is a demo of how far ember's UI goes on real pages,
not a browser to live in.

## A tab shows its own page

**In v0.2.20, a tab could show what another tab holds.** With two GitHub pages in two tabs, going from one to the other
could show the first page in the second tab, until something had it drawn again. Closing several tabs could leave one
giant icon on white. Both are repaired: if you use tabs, please update.

## What is new

A tab always shows its own page again, emoji and the weight of text are as in Chrome, and a script that a page's
security policy forbids no longer runs. Image buttons work, pages open without waiting for a late stylesheet or icon,
and round borders take a quarter of the memory.

It is built on ember at commit [768ab0c3](https://github.com/lantervale/ember/commit/768ab0c325f0).

**Safety**

- **A page's `Content-Security-Policy` holds its scripts.** One that the policy forbids does not run, and is not
  fetched; the Console says why. `eval`, and the other ways to run a text as code, are refused as in Chrome.
- **A script or a stylesheet that is not what its `integrity` says is refused**, as when a file at another site was
  changed.

**Pages open sooner**

- A page whose stylesheet or script never answers opens without it, once the time that the settings give is over. It
  failed as a whole.
- A page no longer waits for its site's icon: the tab takes it when it comes.
- A page finishes loading when it holds a frame that is hidden or further down, such as a video player with a font of
  its own. In v0.2.20 it could wait for ever, and slack.com did.
- A page with extreme values in its style no longer stalls light.
- Scrolling, and a part that glides over a page, move what is drawn already where they can, and paint less.

**What you see on pages**

- On a Mac, emoji are drawn as in Chrome: flags, families, skin tones, keycaps and hearts. Many were a `?`.
- Text is as heavy as in Chrome: light text on a Mac, which was too thin, and dark text on Windows, which was too bold.
- On Windows, a letter that a page's font lacks is drawn in the font that Chrome takes.
- On Linux so is a letter, and emoji are in colour.
- On a Mac, Thai has no dotted circles any more, and Arabic, Lao, Tibetan and others are drawn right in more fonts.
- Lines of Thai, Lao, Khmer and Burmese break between words.
- Columns, flexible boxes, drop caps, pictures that text flows around, and vertical text stand as in Chrome in more
  cases.
- Icons of an `svg` follow the page's colours and change under the pointer.
- A page without a doctype looks as in Chrome: the titles of Hacker News are at the left again.
- A picture still on its way takes no room, and one that changes stays until the new one is there.
- A page that gives itself another address keeps its icon in the tab.

**Forms, menus and dialogs**

- Image buttons show their picture and take a click.
- A page can read a file by a `FileReader`, to show a picture before it is sent.
- A form in a dialog closes it (`method="dialog"`).
- A press outside a page's menu closes it, and the page is told: its button no longer looks open.
- A number, a date or a colour field takes only a value of its kind, and a colour by its name.
- A text field that a script turns into a search field keeps its caret.
- Escape closes github.com's search.

**Scripts**

- A slide show or a clock that waits by `await` goes on while you touch nothing. It stood still.
- `getAnimations()` lists a transition that has just begun.
- Promises run after each callback, before the next one, and a page hears of one rejected that nobody handles.
- A page follows an `XMLHttpRequest` as it goes, for its loading bar.
- A page left open that renews its content is no longer refused new elements.
- After a script that light stopped, the page's next ones work.
- A script can load a font (`FontFace`), and a page can tell by `document.fonts` which of its fonts have come.
- A page hears that its picture, its stylesheet or its script came, however it was put in.
- A page is told that light plays no video or sound, and can say so, where some showed a wheel that turned for good.
- Scripts, stylesheets and requests read `data:` addresses.

**Memory**

- Round borders and clipped pictures take a quarter of what they did, and a closed tab leaves neither its network log
  nor a page that was cut for its length.
- The Caches tab lists more of what light keeps, such as the network log, the shadows
  kept and what the graphics chip holds.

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

- Of a page's security policy light holds the scripts, and who may show the page in a frame; the rest is not read. Nor
  is a policy that a script adds to the page later.
- 12 web platform checks that passed on v0.2.20 fail now, and 646 that failed pass. Chrome fails ten of the 12 too, and
  the other two passed by luck.
- A GIF in a README on github.com is not shown, as before, and now leaves its place blank (#761).

As before:

- No notarization on macOS, no installer or package on Linux or Windows, no automatic update.
- No cache but for fonts, no sign-in prompt (401, 407), no AVIF, and `window.open` opens nothing.
- **What is inside a web component's shadow tree is not drawn** (#267). Sites built on them can look empty in places.
- You cannot choose a file in a page's file field by hand yet.
- Of the mouse, a page's scripts do not hear the right and middle buttons or a double click, and there is no touch.
- The text of a page is read up to 4 MB, which `light://tuning` sets. A longer one loses its end, and the bar says so.
- It draws what ember's UI draws: many pages look right, many do not.
- On Linux a copy is text only: its markup does not reach the clipboard.
- On macOS a page's scripts do not hear the keys of light's own menus, as Cmd+F, and hear nothing of a word while an
  input method composes it.
- Before the release this code was tested on a Mac with Apple silicon, without a window: all its own tests, and
  many of the web platform's beside v0.2.20. The archives themselves were built and not run.

The reference lists [what it does not do](https://github.com/lantervale/light/blob/main/docs/reference.md#what-it-does-not-do) in full.

## Checking a download

`light_<version>-checksums.txt` lists the SHA-256 of every file of the release and is signed with cosign
(`.sigstore.json` beside it); each archive has its SBOM (`.sbom.json`).
