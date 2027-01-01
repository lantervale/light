<div align="center">

# <img src="logo.svg" width="36" align="absmiddle" alt=""> light

**A web browser written from scratch in Go.**<br>
No WebKit. No Chromium. No Gecko. No system web view.

[![Go 1.27](https://img.shields.io/badge/go-1.27-00ADD8?logo=go&logoColor=white)](go.mod)
[![MIT](https://img.shields.io/badge/licence-MIT-green)](LICENSE)
[![Made with ember](https://img.shields.io/badge/made%20with-ember-orange)](https://github.com/lantervale/ember)

<img src=".github/readme/tour.gif" width="720" alt="light in use: a search from the start page, a Wikipedia article, a card on selected text that explains, sums up and translates it, and the translation page">

<sub>A search, Wikipedia, and the model on the device explaining and translating a selection. Sped up 2.5 times.</sub>

**[lantervale.github.io/light](https://lantervale.github.io/light/)** · **[Download](https://github.com/lantervale/light/releases)** · [Reference](docs/reference.md) ·
[The model](docs/model.md) · [Build it](docs/development.md)

</div>

> [!WARNING]
> **A very early preview, not even an alpha.** Its security is not hardened yet: do not open sensitive pages with
> it, and do not type a password, a card number or any other secret anywhere in it. light says so itself at its
> first start.

## Why

Almost every browser is one of three engines. light is none of them: it parses the CSS, lays out the page, shapes
the text and paints it with its own code, on [ember](https://github.com/lantervale/ember), a game engine in Go.
It exists to see how far that goes on the real web.

| Part | Whose |
|---|---|
| CSS | **ours**, in ember's `css`, checked against headless Chrome |
| Layout, text, painting | **ours**, in ember's `ui`, checked against headless Chrome |
| DOM and web APIs (`fetch`, storage, IndexedDB, frames, modules…) | **ours**, in Go |
| Cookies, CORS, mixed content, request headers | **ours** |
| Tabs, windows, history, bookmarks, downloads, developer tools | **ours**, drawn like the page, on the GPU |
| JavaScript | V8, through [lantervale/v8go-tommie](https://github.com/lantervale/v8go-tommie), our fork of [tommie/v8go](https://github.com/tommie/v8go) |
| HTML parsing | [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html) |
| Network | Go's standard library |

Everything borrowed is listed in the [reference](docs/reference.md#under-the-hood).

| | |
|---|---|
| <img src=".github/readme/home.png" width="400" alt="light's start page: its logo, a search field and the pages to continue"> | <img src=".github/readme/developer-tools.png" width="400" alt="The developer tools under CSS Zen Garden: the requests of the tab and the details of one"> |
| <img src=".github/readme/zen-garden.png" width="400" alt="light showing CSS Zen Garden: tabs in the title bar, a navigation row, the page below"> | <img src=".github/readme/context-menu.png" width="400" alt="The menu of a right click on a link"> |

## What you get

- **A browser around the page**: tabs, windows, bookmarks, history, downloads, find in page, zoom, view source.
- **Developer tools**: Inspector, Console, Network with HAR export, Performance, Warnings, Caches, and Storage with
  IndexedDB; every table sorts by its headers, and every column and pane is sized by dragging its edge.
- **It rests**: a window draws only when something changed, so a still page draws no frame and takes next to no
  CPU, and `light://tuning` trades memory for speed where you choose.
- **Privacy by default**: nothing is sent while you type, no telemetry, no update check, third-party cookies
  blocked, an honest User-Agent, and a page of the Internet cannot reach your local network.
- **It follows your system**: dark mode and languages, each of which the settings override.
- **An optional model on your device** (experimental, off by default): ask a question of the page, translate it,
  explain a selection, find by meaning, sort pages into categories of your own. Nothing leaves the machine.
  [More](docs/model.md).
- **WebDriver**: `light drive` lets a test runner drive it, on this machine only.

## Install

Take the archive of your system from the [releases](https://github.com/lantervale/light/releases):

| System | JavaScript |
|---|---|
| macOS 13+, Apple silicon or Intel | yes |
| Linux x86-64 or arm64 (glibc 2.35+) | yes |
| Windows 10+, x86-64 | yes |

- **macOS**: `brew install --cask lantervale/tap/light`, or open the `.dmg` and drag `light.app` onto
  Applications. It is not notarized, so from the `.dmg` the first launch is refused: choose **Open Anyway** in
  System Settings → Privacy & Security, or run `xattr -dr com.apple.quarantine /Applications/light.app` once
  (the cask does that for you).
- **Linux**: run `./light` from its folder. It needs Vulkan, X11 and ALSA:
  `sudo apt install libvulkan1 libx11-6 libxrandr2 libxinerama1 libxcursor1 libxi6 libxxf86vm1 libasound2`.
- **Windows**: run `light.exe` from its folder.

Checksums are signed with cosign and each archive has its SBOM. From source: [Build it](docs/development.md).

## What does not work yet

Plenty. Many pages show well, many do not.

- No canvas, audio or video; no workers, WebSockets or service workers.
- Shadow trees are kept for a page's scripts but not drawn; custom elements are built, but neither
  `attachInternals` nor customized built-ins; CSS is a [subset](https://github.com/lantervale/ember/blob/main/docs/05-ui/10-missing.md).
- No HTTP cache, no file upload, no HTTP sign-in, Content Security Policy for scripts alone.
- No extensions, sync, private window, password manager or printing.
- One process: V8 isolates are the only wall between sites.

The honest, full list is in the reference: [what works and what does not](docs/reference.md#what-works-and-what-does-not).

## Web platform tests

light runs a subset of the [web-platform-tests](https://web-platform-tests.org): parts of `dom`, `html`, `css`,
`url`, `encoding`, `fetch`, `IndexedDB` and a few more ([what and why](docs/reference.md#web-platform-tests)).
Here it is beside other engines, area by area. `task wpt:table` rebuilds this table from light's latest dated result,
its runs of a whole area (`tools/wpt/results/whole`, whose rows replace the subset's) and the other engines' latest
runs on [wpt.fyi](https://wpt.fyi).

<!-- wpt table: task wpt:table -->
| | Chrome | Firefox | Safari | Ladybird | Servo | **light** |
|---|---|---|---|---|---|---|
| **Total** | 93.9%<br>1,096,532 / 1,167,618 | 89.4%<br>1,043,559 / 1,167,618 | 87.7%<br>1,024,152 / 1,167,618 | 92.0%<br>1,074,226 / 1,167,618 | 76.8%<br>897,261 / 1,167,618 | **27.6%**<br>**322,365 / 1,167,618** |
| encoding | 100.0%<br>1,152,197 / 1,152,472 | 100.0%<br>1,152,207 / 1,152,472 | 100.0%<br>1,152,444 / 1,152,472 | 100.0%<br>1,152,472 / 1,152,472 | 100.0%<br>1,151,896 / 1,152,472 | **0.3%**<br>**3,612 / 1,152,472** |
| css | 92.4%<br>211,758 / 229,156 | 85.0%<br>194,705 / 229,156 | 87.5%<br>200,587 / 229,156 | 90.9%<br>208,349 / 229,156 | 53.8%<br>123,351 / 229,156 | **80.7%**<br>**184,945 / 229,156** |
| wasm | 99.4%<br>192,985 / 194,066 | 99.5%<br>193,082 / 194,066 | 99.4%<br>192,857 / 194,066 | 99.3%<br>192,717 / 194,066 | 99.3%<br>192,657 / 194,066 | **0.0%**<br>**0 / 194,066** |
| html | 96.0%<br>156,815 / 163,387 | 93.4%<br>152,591 / 163,387 | 93.3%<br>152,437 / 163,387 | 94.3%<br>154,066 / 163,387 | 87.5%<br>142,996 / 163,387 | **42.1%**<br>**68,866 / 163,387** |
| editing | 92.6%<br>108,708 / 117,429 | 95.3%<br>111,861 / 117,429 | 89.9%<br>105,569 / 117,429 | 98.1%<br>115,237 / 117,429 | 80.4%<br>94,458 / 117,429 | **0.0%**<br>**0 / 117,429** |
| WebCryptoAPI | 78.9%<br>56,012 / 70,994 | 74.0%<br>52,502 / 70,994 | 67.4%<br>47,878 / 70,994 | 99.2%<br>70,416 / 70,994 | 97.1%<br>68,941 / 70,994 | **0.0%**<br>**0 / 70,994** |
| dom | 99.3%<br>66,851 / 67,350 | 97.1%<br>65,419 / 67,350 | 96.8%<br>65,205 / 67,350 | 97.2%<br>65,496 / 67,350 | 96.4%<br>64,921 / 67,350 | **90.9%**<br>**61,213 / 67,350** |
| third_party | 97.3%<br>52,585 / 54,042 | 97.9%<br>52,885 / 54,042 | 98.0%<br>52,988 / 54,042 | 97.9%<br>52,881 / 54,042 | 97.2%<br>52,518 / 54,042 | **0.0%**<br>**0 / 54,042** |
| selection | 99.7%<br>34,550 / 34,658 | 97.4%<br>33,766 / 34,658 | 99.4%<br>34,463 / 34,658 | 99.1%<br>34,338 / 34,658 | 98.7%<br>34,221 / 34,658 | **0.0%**<br>**0 / 34,658** |
| svg | 94.7%<br>15,996 / 16,891 | 96.8%<br>16,350 / 16,891 | 91.0%<br>15,366 / 16,891 | 93.4%<br>15,782 / 16,891 | 33.9%<br>5,728 / 16,891 | **0.0%**<br>**0 / 16,891** |
| shadow-dom | 93.2%<br>14,458 / 15,507 | 97.6%<br>15,141 / 15,507 | 97.7%<br>15,153 / 15,507 | 97.7%<br>15,146 / 15,507 | 62.1%<br>9,628 / 15,507 | **0.0%**<br>**0 / 15,507** |
| webnn | 97.3%<br>14,149 / 14,544 | 3.3%<br>480 / 14,544 | 3.3%<br>477 / 14,544 | 3.3%<br>480 / 14,544 | 3.3%<br>480 / 14,544 | **0.0%**<br>**0 / 14,544** |
| fetch | 93.4%<br>12,510 / 13,393 | 92.4%<br>12,377 / 13,393 | 87.3%<br>11,688 / 13,393 | 90.5%<br>12,121 / 13,393 | 72.8%<br>9,755 / 13,393 | **6.4%**<br>**856 / 13,393** |
| url | 93.0%<br>12,451 / 13,390 | 88.5%<br>11,847 / 13,390 | 98.4%<br>13,173 / 13,390 | 98.4%<br>13,176 / 13,390 | 90.9%<br>12,175 / 13,390 | **25.0%**<br>**3,341 / 13,390** |
| webdriver | 93.8%<br>10,046 / 10,712 | 90.4%<br>9,686 / 10,712 | 26.3%<br>2,820 / 10,712 | 71.0%<br>7,608 / 10,712 | 29.4%<br>3,151 / 10,712 | **0.0%**<br>**0 / 10,712** |
| referrer-policy | 96.1%<br>8,476 / 8,816 | 93.1%<br>8,208 / 8,816 | 92.7%<br>8,173 / 8,816 | 99.3%<br>8,756 / 8,816 | 95.3%<br>8,398 / 8,816 | **0.0%**<br>**0 / 8,816** |
| quirks | 99.9%<br>7,029 / 7,036 | 99.7%<br>7,018 / 7,036 | 99.6%<br>7,010 / 7,036 | 99.4%<br>6,993 / 7,036 | 99.7%<br>7,017 / 7,036 | **0.0%**<br>**0 / 7,036** |
| IndexedDB | 99.9%<br>5,922 / 5,930 | 99.6%<br>5,909 / 5,930 | 99.7%<br>5,914 / 5,930 | 99.7%<br>5,911 / 5,930 | 56.9%<br>3,375 / 5,930 | **21.0%**<br>**1,245 / 5,930** |
| webaudio | 98.2%<br>5,786 / 5,893 | 83.8%<br>4,940 / 5,893 | 95.0%<br>5,601 / 5,893 | 94.6%<br>5,572 / 5,893 | 78.0%<br>4,595 / 5,893 | **0.0%**<br>**0 / 5,893** |
| streams | 95.2%<br>5,539 / 5,817 | 97.7%<br>5,685 / 5,817 | 97.9%<br>5,697 / 5,817 | 98.9%<br>5,752 / 5,817 | 70.4%<br>4,096 / 5,817 | **0.0%**<br>**0 / 5,817** |
| mathml | 97.4%<br>4,959 / 5,089 | 76.4%<br>3,886 / 5,089 | 82.7%<br>4,209 / 5,089 | 98.3%<br>5,005 / 5,089 | 21.7%<br>1,105 / 5,089 | **0.0%**<br>**0 / 5,089** |
| custom-elements | 96.2%<br>4,844 / 5,037 | 97.0%<br>4,885 / 5,037 | 79.6%<br>4,007 / 5,037 | 97.4%<br>4,905 / 5,037 | 85.6%<br>4,312 / 5,037 | **0.0%**<br>**0 / 5,037** |
| content-security-policy | 84.9%<br>4,160 / 4,900 | 77.0%<br>3,771 / 4,900 | 74.3%<br>3,640 / 4,900 | 78.0%<br>3,823 / 4,900 | 71.3%<br>3,494 / 4,900 | **0.0%**<br>**0 / 4,900** |
| webcodecs | 91.7%<br>4,384 / 4,782 | 68.2%<br>3,262 / 4,782 | 47.0%<br>2,249 / 4,782 | 0.3%<br>16 / 4,782 | 0.4%<br>17 / 4,782 | **0.0%**<br>**0 / 4,782** |
| web-animations | 95.3%<br>4,149 / 4,354 | 95.3%<br>4,148 / 4,354 | 94.9%<br>4,131 / 4,354 | 90.7%<br>3,950 / 4,354 | 3.7%<br>162 / 4,354 | **0.0%**<br>**0 / 4,354** |
| webgl | 99.6%<br>4,282 / 4,300 | 98.0%<br>4,216 / 4,300 | 97.9%<br>4,210 / 4,300 | 99.1%<br>4,261 / 4,300 | 99.3%<br>4,270 / 4,300 | **0.0%**<br>**0 / 4,300** |
| domparsing | 95.5%<br>3,733 / 3,907 | 26.0%<br>1,016 / 3,907 | 23.1%<br>901 / 3,907 | 55.6%<br>2,174 / 3,907 | 23.9%<br>935 / 3,907 | **10.8%**<br>**422 / 3,907** |
| mimesniff | 38.8%<br>1,511 / 3,891 | 55.4%<br>2,155 / 3,891 | 37.9%<br>1,473 / 3,891 | 68.9%<br>2,679 / 3,891 | 50.3%<br>1,959 / 3,891 | **0.0%**<br>**0 / 3,891** |
| sanitizer-api | 97.7%<br>3,758 / 3,845 | 69.9%<br>2,687 / 3,845 | 7.9%<br>303 / 3,845 | 97.9%<br>3,763 / 3,845 | 67.6%<br>2,601 / 3,845 | **0.0%**<br>**0 / 3,845** |
| trusted-types | 96.2%<br>3,692 / 3,839 | 99.0%<br>3,799 / 3,839 | 94.8%<br>3,640 / 3,839 | 95.5%<br>3,667 / 3,839 | 92.4%<br>3,546 / 3,839 | **0.0%**<br>**0 / 3,839** |
| input-events | 74.1%<br>2,504 / 3,379 | 61.3%<br>2,071 / 3,379 | 73.1%<br>2,469 / 3,379 | 70.2%<br>2,371 / 3,379 | 31.7%<br>1,072 / 3,379 | **0.0%**<br>**0 / 3,379** |
| service-workers | 92.3%<br>3,097 / 3,356 | 90.0%<br>3,022 / 3,356 | 91.7%<br>3,076 / 3,356 | 91.0%<br>3,055 / 3,356 | 6.9%<br>230 / 3,356 | **0.0%**<br>**0 / 3,356** |
| urlpattern | 92.8%<br>3,030 / 3,266 | 92.8%<br>3,030 / 3,266 | 92.8%<br>3,030 / 3,266 | 92.8%<br>3,030 / 3,266 | 66.3%<br>2,166 / 3,266 | **0.0%**<br>**0 / 3,266** |
| pointerevents | 91.6%<br>2,577 / 2,812 | 80.1%<br>2,253 / 2,812 | 82.7%<br>2,326 / 2,812 | 89.7%<br>2,523 / 2,812 | 40.0%<br>1,125 / 2,812 | **0.0%**<br>**0 / 2,812** |
| websockets | 82.2%<br>2,158 / 2,626 | 64.2%<br>1,686 / 2,626 | 63.8%<br>1,676 / 2,626 | 51.7%<br>1,358 / 2,626 | 58.3%<br>1,530 / 2,626 | **0.0%**<br>**0 / 2,626** |
| webrtc | 87.9%<br>2,137 / 2,431 | 97.0%<br>2,357 / 2,431 | 86.9%<br>2,112 / 2,431 | 41.3%<br>1,004 / 2,431 | 1.2%<br>28 / 2,431 | **0.0%**<br>**0 / 2,431** |
| xhr | 96.4%<br>2,302 / 2,389 | 98.1%<br>2,344 / 2,389 | 98.1%<br>2,344 / 2,389 | 98.8%<br>2,361 / 2,389 | 92.0%<br>2,198 / 2,389 | **0.0%**<br>**0 / 2,389** |
| mixed-content | 94.8%<br>2,165 / 2,284 | 95.4%<br>2,179 / 2,284 | 89.3%<br>2,040 / 2,284 | 89.2%<br>2,037 / 2,284 | 88.9%<br>2,031 / 2,284 | **0.0%**<br>**0 / 2,284** |
| scroll-animations | 96.2%<br>2,188 / 2,275 | 62.5%<br>1,422 / 2,275 | 62.0%<br>1,411 / 2,275 | 58.3%<br>1,326 / 2,275 | 13.9%<br>317 / 2,275 | **0.0%**<br>**0 / 2,275** |
| FileAPI | 99.0%<br>1,637 / 1,653 | 96.4%<br>1,594 / 1,653 | 95.6%<br>1,581 / 1,653 | 98.7%<br>1,632 / 1,653 | 97.0%<br>1,603 / 1,653 | **0.0%**<br>**0 / 1,653** |
| workers | 91.0%<br>1,491 / 1,638 | 97.6%<br>1,598 / 1,638 | 96.9%<br>1,588 / 1,638 | 98.7%<br>1,617 / 1,638 | 94.4%<br>1,547 / 1,638 | **0.0%**<br>**0 / 1,638** |
| webtransport | 91.2%<br>1,342 / 1,471 | 89.7%<br>1,320 / 1,471 | 91.3%<br>1,343 / 1,471 | 0.8%<br>12 / 1,471 | 0.6%<br>9 / 1,471 | **0.0%**<br>**0 / 1,471** |
| webxr | 89.5%<br>1,227 / 1,371 | 10.4%<br>142 / 1,371 | 10.4%<br>142 / 1,371 | 10.4%<br>142 / 1,371 | 53.6%<br>735 / 1,371 | **0.0%**<br>**0 / 1,371** |
| compression | 77.5%<br>1,020 / 1,316 | 99.7%<br>1,312 / 1,316 | 100.0%<br>1,316 / 1,316 | 99.7%<br>1,312 / 1,316 | 67.3%<br>886 / 1,316 | **0.0%**<br>**0 / 1,316** |
| webstorage | 98.9%<br>1,297 / 1,311 | 99.4%<br>1,303 / 1,311 | 99.3%<br>1,302 / 1,311 | 99.8%<br>1,308 / 1,311 | 98.2%<br>1,287 / 1,311 | **0.0%**<br>**0 / 1,311** |
| cookies | 96.5%<br>1,253 / 1,299 | 93.2%<br>1,211 / 1,299 | 80.4%<br>1,044 / 1,299 | 97.2%<br>1,263 / 1,299 | 84.9%<br>1,103 / 1,299 | **0.0%**<br>**0 / 1,299** |
| resource-timing | 91.7%<br>1,133 / 1,236 | 81.3%<br>1,005 / 1,236 | 35.4%<br>437 / 1,236 | 63.6%<br>786 / 1,236 | 22.1%<br>273 / 1,236 | **0.0%**<br>**0 / 1,236** |
| domxpath | 99.0%<br>1,161 / 1,173 | 98.1%<br>1,151 / 1,173 | 99.1%<br>1,162 / 1,173 | 99.9%<br>1,172 / 1,173 | 98.5%<br>1,155 / 1,173 | **98.7%**<br>**1,158 / 1,173** |
| fs | 93.1%<br>1,045 / 1,123 | 80.9%<br>909 / 1,123 | 71.1%<br>799 / 1,123 | 89.0%<br>999 / 1,123 | 1.3%<br>15 / 1,123 | **0.0%**<br>**0 / 1,123** |
| html-aam | 85.6%<br>870 / 1,016 | 85.6%<br>870 / 1,016 | 82.7%<br>840 / 1,016 | 81.2%<br>825 / 1,016 | 24.7%<br>251 / 1,016 | **0.0%**<br>**0 / 1,016** |
| touch-events | 93.6%<br>946 / 1,011 | 76.7%<br>775 / 1,011 | 6.3%<br>64 / 1,011 | 95.2%<br>962 / 1,011 | 66.2%<br>669 / 1,011 | **0.0%**<br>**0 / 1,011** |
| upgrade-insecure-requests | 85.3%<br>846 / 992 | 52.9%<br>525 / 992 | 73.1%<br>725 / 992 | 84.7%<br>840 / 992 | 71.9%<br>713 / 992 | **0.0%**<br>**0 / 992** |
| preload | 95.3%<br>917 / 962 | 90.1%<br>867 / 962 | 57.4%<br>552 / 962 | 95.2%<br>916 / 962 | 93.1%<br>896 / 962 | **0.0%**<br>**0 / 962** |
| webusb | 81.0%<br>701 / 865 | 9.2%<br>80 / 865 | 9.2%<br>80 / 865 | 9.2%<br>80 / 865 | 8.9%<br>77 / 865 | **0.0%**<br>**0 / 865** |
| user-timing | 99.9%<br>861 / 862 | 100.0%<br>862 / 862 | 100.0%<br>862 / 862 | 100.0%<br>862 / 862 | 94.9%<br>818 / 862 | **0.0%**<br>**0 / 862** |
| webidl | 93.8%<br>786 / 838 | 96.5%<br>809 / 838 | 98.1%<br>822 / 838 | 99.4%<br>833 / 838 | 94.4%<br>791 / 838 | **0.0%**<br>**0 / 838** |
| media-source | 79.9%<br>620 / 776 | 64.6%<br>501 / 776 | 93.8%<br>728 / 776 | 72.9%<br>566 / 776 | 3.0%<br>23 / 776 | **0.0%**<br>**0 / 776** |
| mediacapture-record | 92.6%<br>704 / 760 | 91.6%<br>696 / 760 | 84.5%<br>642 / 760 | 0.3%<br>2 / 760 | 0.3%<br>2 / 760 | **0.0%**<br>**0 / 760** |
| speculation-rules | 74.1%<br>552 / 745 | 2.7%<br>20 / 745 | 31.7%<br>236 / 745 | 2.7%<br>20 / 745 | 2.7%<br>20 / 745 | **0.0%**<br>**0 / 745** |
| permissions-policy | 24.4%<br>158 / 647 | 11.4%<br>74 / 647 | 12.2%<br>79 / 647 | 10.8%<br>70 / 647 | 8.8%<br>57 / 647 | **0.0%**<br>**0 / 647** |
| navigation-api | 94.4%<br>602 / 638 | 93.7%<br>598 / 638 | 88.9%<br>567 / 638 | 82.0%<br>523 / 638 | 0.9%<br>6 / 638 | **0.0%**<br>**0 / 638** |
| cookiestore | 95.3%<br>607 / 637 | 98.1%<br>625 / 637 | 78.5%<br>500 / 637 | 84.9%<br>541 / 637 | 50.9%<br>324 / 637 | **0.0%**<br>**0 / 637** |
| wai-aria | 96.2%<br>609 / 633 | 94.9%<br>601 / 633 | 88.8%<br>562 / 633 | 88.5%<br>560 / 633 | 43.3%<br>274 / 633 | **0.0%**<br>**0 / 633** |
| ai | 6.6%<br>37 / 561 | 0.4%<br>2 / 561 | 0.4%<br>2 / 561 | 0.4%<br>2 / 561 | 0.4%<br>2 / 561 | **0.0%**<br>**0 / 561** |
| server-timing | 100.0%<br>540 / 540 | 95.9%<br>518 / 540 | 95.6%<br>516 / 540 | 95.9%<br>518 / 540 | 0.6%<br>3 / 540 | **0.0%**<br>**0 / 540** |
| web-locks | 98.3%<br>513 / 522 | 97.5%<br>509 / 522 | 87.4%<br>456 / 522 | 95.6%<br>499 / 522 | 10.7%<br>56 / 522 | **0.0%**<br>**0 / 522** |
| accname | 95.9%<br>494 / 515 | 95.0%<br>489 / 515 | 94.4%<br>486 / 515 | 93.8%<br>483 / 515 | 19.8%<br>102 / 515 | **0.0%**<br>**0 / 515** |
| webvtt | 65.0%<br>328 / 505 | 62.2%<br>314 / 505 | 69.3%<br>350 / 505 | 47.5%<br>240 / 505 | 48.7%<br>246 / 505 | **0.0%**<br>**0 / 505** |
| mediacapture-streams | 88.2%<br>443 / 502 | 66.1%<br>332 / 502 | 74.5%<br>374 / 502 | 41.6%<br>209 / 502 | 12.2%<br>61 / 502 | **0.0%**<br>**0 / 502** |
| uievents | 91.4%<br>459 / 502 | 96.6%<br>485 / 502 | 84.1%<br>422 / 502 | 89.8%<br>451 / 502 | 59.6%<br>299 / 502 | **0.0%**<br>**0 / 502** |
| subresource-integrity | 96.8%<br>479 / 495 | 67.5%<br>334 / 495 | 67.5%<br>334 / 495 | 62.6%<br>310 / 495 | 64.2%<br>318 / 495 | **0.0%**<br>**0 / 495** |
| storage | 97.5%<br>476 / 488 | 33.8%<br>165 / 488 | 33.4%<br>163 / 488 | 32.2%<br>157 / 488 | 30.3%<br>148 / 488 | **0.0%**<br>**0 / 488** |
| navigation-timing | 98.3%<br>462 / 470 | 92.6%<br>435 / 470 | 93.8%<br>441 / 470 | 91.3%<br>429 / 470 | 83.0%<br>390 / 470 | **0.0%**<br>**0 / 470** |
| cors | 100.0%<br>463 / 463 | 99.1%<br>459 / 463 | 99.1%<br>459 / 463 | 99.1%<br>459 / 463 | 90.9%<br>421 / 463 | **54.9%**<br>**254 / 463** |
| intersection-observer | 90.1%<br>417 / 463 | 73.9%<br>342 / 463 | 77.5%<br>359 / 463 | 70.4%<br>326 / 463 | 70.0%<br>324 / 463 | **0.0%**<br>**0 / 463** |
| webauthn | 99.1%<br>434 / 438 | 90.0%<br>394 / 438 | 69.4%<br>304 / 438 | 47.5%<br>208 / 438 | 15.8%<br>69 / 438 | **0.0%**<br>**0 / 438** |
| connection-allowlist | 89.9%<br>358 / 398 | 30.7%<br>122 / 398 | 33.4%<br>133 / 398 | 29.9%<br>119 / 398 | 25.1%<br>100 / 398 | **0.0%**<br>**0 / 398** |
| import-maps | 100.0%<br>396 / 396 | 99.2%<br>393 / 396 | 98.7%<br>391 / 396 | 99.2%<br>393 / 396 | 99.5%<br>394 / 396 | **0.0%**<br>**0 / 396** |
| bluetooth | 6.3%<br>24 / 380 | 6.3%<br>24 / 380 | 6.3%<br>24 / 380 | 6.3%<br>24 / 380 | 6.3%<br>24 / 380 | **0.0%**<br>**0 / 380** |
| notifications | 82.3%<br>306 / 372 | 71.8%<br>267 / 372 | 50.5%<br>188 / 372 | 69.6%<br>259 / 372 | 57.0%<br>212 / 372 | **0.0%**<br>**0 / 372** |
| infrastructure | 80.6%<br>295 / 366 | 73.2%<br>268 / 366 | 65.8%<br>241 / 366 | 67.8%<br>248 / 366 | 60.9%<br>223 / 366 | **0.0%**<br>**0 / 366** |
| encrypted-media | 96.7%<br>351 / 363 | 78.5%<br>285 / 363 | 57.3%<br>208 / 363 | 41.9%<br>152 / 363 | 6.9%<br>25 / 363 | **0.0%**<br>**0 / 363** |
| media-capabilities | 89.7%<br>315 / 351 | 94.0%<br>330 / 351 | 78.6%<br>276 / 351 | 52.7%<br>185 / 351 | 12.5%<br>44 / 351 | **0.0%**<br>**0 / 351** |
| performance-timeline | 97.7%<br>340 / 348 | 89.4%<br>311 / 348 | 89.4%<br>311 / 348 | 90.5%<br>315 / 348 | 71.6%<br>249 / 348 | **0.0%**<br>**0 / 348** |
| scheduler | 100.0%<br>343 / 343 | 99.4%<br>341 / 343 | 0.6%<br>2 / 343 | 0.6%<br>2 / 343 | 0.6%<br>2 / 343 | **0.0%**<br>**0 / 343** |
| webrtc-stats | 86.7%<br>293 / 338 | 76.0%<br>257 / 338 | 79.0%<br>267 / 338 | 0.6%<br>2 / 338 | 0.6%<br>2 / 338 | **0.0%**<br>**0 / 338** |
| webmcp | 4.8%<br>16 / 334 | 4.8%<br>16 / 334 | 4.8%<br>16 / 334 | 4.8%<br>16 / 334 | 4.8%<br>16 / 334 | **0.0%**<br>**0 / 334** |
| webmessaging | 93.1%<br>308 / 331 | 98.2%<br>325 / 331 | 94.3%<br>312 / 331 | 97.0%<br>321 / 331 | 84.9%<br>281 / 331 | **0.0%**<br>**0 / 331** |
| speech-api | 83.4%<br>266 / 319 | 95.0%<br>303 / 319 | 61.4%<br>196 / 319 | 66.1%<br>211 / 319 | 8.2%<br>26 / 319 | **0.0%**<br>**0 / 319** |
| webrtc-encoded-transform | 61.2%<br>186 / 304 | 62.5%<br>190 / 304 | 48.7%<br>148 / 304 | 28.6%<br>87 / 304 | 7.6%<br>23 / 304 | **0.0%**<br>**0 / 304** |
| push-api | 92.1%<br>267 / 290 | 91.0%<br>264 / 290 | 88.6%<br>257 / 290 | 24.5%<br>71 / 290 | 19.0%<br>55 / 290 | **0.0%**<br>**0 / 290** |
| xml | 24.2%<br>70 / 289 | 96.2%<br>278 / 289 | 96.5%<br>279 / 289 | 24.9%<br>72 / 289 | 12.1%<br>35 / 289 | **0.0%**<br>**0 / 289** |
| worklets | 49.7%<br>142 / 286 | 23.4%<br>67 / 286 | 24.8%<br>71 / 286 | 24.1%<br>69 / 286 | 0.0%<br>0 / 286 | **0.0%**<br>**0 / 286** |
| fullscreen | 90.1%<br>236 / 262 | 90.8%<br>238 / 262 | 71.0%<br>186 / 262 | 87.0%<br>228 / 262 | 89.3%<br>234 / 262 | **0.0%**<br>**0 / 262** |
| background-fetch | 81.8%<br>211 / 258 | 13.2%<br>34 / 258 | 13.2%<br>34 / 258 | 13.2%<br>34 / 258 | 10.5%<br>27 / 258 | **0.0%**<br>**0 / 258** |
| clipboard-apis | 93.8%<br>241 / 257 | 79.0%<br>203 / 257 | 72.8%<br>187 / 257 | 73.5%<br>189 / 257 | 44.7%<br>115 / 257 | **0.0%**<br>**0 / 257** |
| shape-detection | 3.2%<br>8 / 250 | 3.2%<br>8 / 250 | 3.2%<br>8 / 250 | 3.2%<br>8 / 250 | 2.4%<br>6 / 250 | **0.0%**<br>**0 / 250** |
| payment-request | 81.7%<br>183 / 224 | 2.7%<br>6 / 224 | 96.9%<br>217 / 224 | 2.7%<br>6 / 224 | 2.7%<br>6 / 224 | **0.0%**<br>**0 / 224** |
| permissions | 92.9%<br>197 / 212 | 92.0%<br>195 / 212 | 73.6%<br>156 / 212 | 91.0%<br>193 / 212 | 77.4%<br>164 / 212 | **0.0%**<br>**0 / 212** |
| client-hints | 94.3%<br>197 / 209 | 56.5%<br>118 / 209 | 56.5%<br>118 / 209 | 59.3%<br>124 / 209 | 50.2%<br>105 / 209 | **0.0%**<br>**0 / 209** |
| scroll-to-text-fragment | 76.8%<br>159 / 207 | 98.1%<br>203 / 207 | 86.5%<br>179 / 207 | 95.2%<br>197 / 207 | 29.0%<br>60 / 207 | **0.0%**<br>**0 / 207** |
| core-aam | 91.2%<br>187 / 205 | 94.6%<br>194 / 205 | 3.9%<br>8 / 205 | 3.9%<br>8 / 205 | 1.5%<br>3 / 205 | **0.0%**<br>**0 / 205** |
| digital-credentials | 59.6%<br>121 / 203 | 9.4%<br>19 / 203 | 45.3%<br>92 / 203 | 8.4%<br>17 / 203 | 11.3%<br>23 / 203 | **0.0%**<br>**0 / 203** |
| file-system-access | 81.4%<br>158 / 194 | 38.7%<br>75 / 194 | 28.9%<br>56 / 194 | 38.7%<br>75 / 194 | 16.5%<br>32 / 194 | **0.0%**<br>**0 / 194** |
| screen-capture | 96.3%<br>184 / 191 | 53.9%<br>103 / 191 | 13.1%<br>25 / 191 | 9.4%<br>18 / 191 | 8.4%<br>16 / 191 | **0.0%**<br>**0 / 191** |
| compute-pressure | 99.5%<br>186 / 187 | 6.4%<br>12 / 187 | 6.4%<br>12 / 187 | 6.4%<br>12 / 187 | 4.3%<br>8 / 187 | **0.0%**<br>**0 / 187** |
| event-timing | 95.1%<br>175 / 184 | 94.6%<br>174 / 184 | 94.0%<br>173 / 184 | 95.1%<br>175 / 184 | 24.5%<br>45 / 184 | **0.0%**<br>**0 / 184** |
| fedcm | 72.8%<br>131 / 180 | 2.8%<br>5 / 180 | 1.1%<br>2 / 180 | 0.0%<br>0 / 180 | 0.6%<br>1 / 180 | **0.0%**<br>**0 / 180** |
| long-animation-frame | 74.4%<br>134 / 180 | 0.0%<br>0 / 180 | 0.0%<br>0 / 180 | 0.0%<br>0 / 180 | 0.0%<br>0 / 180 | **0.0%**<br>**0 / 180** |
| compat | 92.1%<br>163 / 177 | 92.1%<br>163 / 177 | 93.2%<br>165 / 177 | 92.7%<br>164 / 177 | 52.0%<br>92 / 177 | **0.0%**<br>**0 / 177** |
| web-nfc | 1.7%<br>3 / 174 | 1.7%<br>3 / 174 | 1.7%<br>3 / 174 | 1.7%<br>3 / 174 | 1.7%<br>3 / 174 | **0.0%**<br>**0 / 174** |
| hr-time | 92.2%<br>154 / 167 | 89.8%<br>150 / 167 | 91.0%<br>152 / 167 | 92.2%<br>154 / 167 | 68.3%<br>114 / 167 | **16.2%**<br>**27 / 167** |
| mediacapture-image | 99.4%<br>164 / 165 | 33.9%<br>56 / 165 | 54.5%<br>90 / 165 | 35.8%<br>59 / 165 | 32.7%<br>54 / 165 | **0.0%**<br>**0 / 165** |
| x-frame-options | 97.6%<br>160 / 164 | 100.0%<br>164 / 164 | 100.0%<br>164 / 164 | 100.0%<br>164 / 164 | 93.3%<br>153 / 164 | **0.0%**<br>**0 / 164** |
| webhid | 98.8%<br>160 / 162 | 26.5%<br>43 / 162 | 26.5%<br>43 / 162 | 26.5%<br>43 / 162 | 25.9%<br>42 / 162 | **0.0%**<br>**0 / 162** |
| credential-management | 88.8%<br>143 / 161 | 49.1%<br>79 / 161 | 49.7%<br>80 / 161 | 77.0%<br>124 / 161 | 19.9%<br>32 / 161 | **0.0%**<br>**0 / 161** |
| js | 71.9%<br>115 / 160 | 78.8%<br>126 / 160 | 71.2%<br>114 / 160 | 78.1%<br>125 / 160 | 70.6%<br>113 / 160 | **0.0%**<br>**0 / 160** |
| eventsource | 96.2%<br>153 / 159 | 100.0%<br>159 / 159 | 96.2%<br>153 / 159 | 89.9%<br>143 / 159 | 98.1%<br>156 / 159 | **0.0%**<br>**0 / 159** |
| storage-access-api | 85.8%<br>133 / 155 | 80.0%<br>124 / 155 | 79.4%<br>123 / 155 | 6.5%<br>10 / 155 | 5.8%<br>9 / 155 | **0.0%**<br>**0 / 155** |
| accelerometer | 99.3%<br>152 / 153 | 5.2%<br>8 / 153 | 5.2%<br>8 / 153 | 5.2%<br>8 / 153 | 5.2%<br>8 / 153 | **0.0%**<br>**0 / 153** |
| web-based-payment-handler | 75.2%<br>109 / 145 | 35.9%<br>52 / 145 | 36.6%<br>53 / 145 | 35.9%<br>52 / 145 | 26.2%<br>38 / 145 | **0.0%**<br>**0 / 145** |
| orientation-event | 98.6%<br>141 / 143 | 50.3%<br>72 / 143 | 26.6%<br>38 / 143 | 11.2%<br>16 / 143 | 10.5%<br>15 / 143 | **0.0%**<br>**0 / 143** |
| resize-observer | 96.4%<br>134 / 139 | 95.7%<br>133 / 139 | 88.5%<br>123 / 139 | 85.6%<br>119 / 139 | 77.0%<br>107 / 139 | **0.0%**<br>**0 / 139** |
| serial | 99.3%<br>138 / 139 | 95.7%<br>133 / 139 | 30.2%<br>42 / 139 | 30.2%<br>42 / 139 | 30.2%<br>42 / 139 | **0.0%**<br>**0 / 139** |
| geolocation | 94.8%<br>127 / 134 | 79.9%<br>107 / 134 | 70.1%<br>94 / 134 | 82.1%<br>110 / 134 | 20.1%<br>27 / 134 | **0.0%**<br>**0 / 134** |
| mediasession | 95.4%<br>124 / 130 | 70.0%<br>91 / 130 | 81.5%<br>106 / 130 | 91.5%<br>119 / 130 | 59.2%<br>77 / 130 | **0.0%**<br>**0 / 130** |
| soft-navigation-heuristics | 95.3%<br>122 / 128 | 3.9%<br>5 / 128 | 3.9%<br>5 / 128 | 4.7%<br>6 / 128 | 1.6%<br>2 / 128 | **0.0%**<br>**0 / 128** |
| largest-contentful-paint | 91.2%<br>114 / 125 | 87.2%<br>109 / 125 | 83.2%<br>104 / 125 | 82.4%<br>103 / 125 | 5.6%<br>7 / 125 | **0.0%**<br>**0 / 125** |
| layout-instability | 99.2%<br>117 / 118 | 1.7%<br>2 / 118 | 1.7%<br>2 / 118 | 1.7%<br>2 / 118 | 1.7%<br>2 / 118 | **0.0%**<br>**0 / 118** |
| mediacapture-extensions | 27.1%<br>32 / 118 | 5.9%<br>7 / 118 | 53.4%<br>63 / 118 | 3.4%<br>4 / 118 | 0.0%<br>0 / 118 | **0.0%**<br>**0 / 118** |
| presentation-api | 100.0%<br>115 / 115 | 13.9%<br>16 / 115 | 13.9%<br>16 / 115 | 13.9%<br>16 / 115 | 13.9%<br>16 / 115 | **0.0%**<br>**0 / 115** |
| inert | 99.1%<br>112 / 113 | 97.3%<br>110 / 113 | 83.2%<br>94 / 113 | 93.8%<br>106 / 113 | 65.5%<br>74 / 113 | **0.0%**<br>**0 / 113** |
| magnetometer | 49.6%<br>56 / 113 | 5.3%<br>6 / 113 | 5.3%<br>6 / 113 | 5.3%<br>6 / 113 | 5.3%<br>6 / 113 | **0.0%**<br>**0 / 113** |
| webrtc-extensions | 72.6%<br>82 / 113 | 31.9%<br>36 / 113 | 24.8%<br>28 / 113 | 9.7%<br>11 / 113 | 0.0%<br>0 / 113 | **0.0%**<br>**0 / 113** |
| reporting | 83.9%<br>94 / 112 | 77.7%<br>87 / 112 | 67.0%<br>75 / 112 | 42.0%<br>47 / 112 | 51.8%<br>58 / 112 | **0.0%**<br>**0 / 112** |
| orientation-sensor | 100.0%<br>109 / 109 | 5.5%<br>6 / 109 | 5.5%<br>6 / 109 | 5.5%<br>6 / 109 | 5.5%<br>6 / 109 | **0.0%**<br>**0 / 109** |
| picture-in-picture | 95.4%<br>104 / 109 | 98.2%<br>107 / 109 | 89.9%<br>98 / 109 | 95.4%<br>104 / 109 | 23.9%<br>26 / 109 | **0.0%**<br>**0 / 109** |
| console | 100.0%<br>107 / 107 | 95.3%<br>102 / 107 | 95.3%<br>102 / 107 | 95.3%<br>102 / 107 | 87.9%<br>94 / 107 | **35.5%**<br>**38 / 107** |
| content-index | 29.5%<br>31 / 105 | 29.5%<br>31 / 105 | 29.5%<br>31 / 105 | 29.5%<br>31 / 105 | 21.9%<br>23 / 105 | **0.0%**<br>**0 / 105** |
| acid | 100.0%<br>102 / 102 | 99.0%<br>101 / 102 | 100.0%<br>102 / 102 | 99.0%<br>101 / 102 | 86.3%<br>88 / 102 | **0.0%**<br>**0 / 102** |
| beacon | 97.1%<br>99 / 102 | 92.2%<br>94 / 102 | 100.0%<br>102 / 102 | 89.2%<br>91 / 102 | 94.1%<br>96 / 102 | **0.0%**<br>**0 / 102** |
| gpc | 100.0%<br>101 / 101 | 100.0%<br>101 / 101 | 75.2%<br>76 / 101 | 69.3%<br>70 / 101 | 50.5%<br>51 / 101 | **0.0%**<br>**0 / 101** |
| close-watcher | 100.0%<br>100 / 100 | 100.0%<br>100 / 100 | 60.0%<br>60 / 100 | 100.0%<br>100 / 100 | 100.0%<br>100 / 100 | **0.0%**<br>**0 / 100** |
| entries-api | 26.0%<br>26 / 100 | 80.0%<br>80 / 100 | 91.0%<br>91 / 100 | 38.0%<br>38 / 100 | 100.0%<br>100 / 100 | **0.0%**<br>**0 / 100** |
| forced-colors-mode | 35.1%<br>34 / 97 | 30.9%<br>30 / 97 | 36.1%<br>35 / 97 | 28.9%<br>28 / 97 | 18.6%<br>18 / 97 | **0.0%**<br>**0 / 97** |
| mediacapture-insertable-streams | 23.4%<br>22 / 94 | 5.3%<br>5 / 94 | 47.9%<br>45 / 94 | 5.3%<br>5 / 94 | 4.3%<br>4 / 94 | **0.0%**<br>**0 / 94** |
| signed-exchange | 60.6%<br>57 / 94 | 5.3%<br>5 / 94 | 3.2%<br>3 / 94 | 3.2%<br>3 / 94 | 5.3%<br>5 / 94 | **0.0%**<br>**0 / 94** |
| ua-client-hints | 100.0%<br>94 / 94 | 36.2%<br>34 / 94 | 36.2%<br>34 / 94 | 36.2%<br>34 / 94 | 36.2%<br>34 / 94 | **0.0%**<br>**0 / 94** |
| idle-detection | 100.0%<br>93 / 93 | 1.1%<br>1 / 93 | 1.1%<br>1 / 93 | 1.1%<br>1 / 93 | 1.1%<br>1 / 93 | **0.0%**<br>**0 / 93** |
| gamepad | 92.3%<br>84 / 91 | 90.1%<br>82 / 91 | 92.3%<br>84 / 91 | 94.5%<br>86 / 91 | 94.5%<br>86 / 91 | **0.0%**<br>**0 / 91** |
| webmidi | 97.8%<br>87 / 89 | 98.9%<br>88 / 89 | 13.5%<br>12 / 89 | 13.5%<br>12 / 89 | 13.5%<br>12 / 89 | **0.0%**<br>**0 / 89** |
| animation-worklet | 20.5%<br>18 / 88 | 20.5%<br>18 / 88 | 20.5%<br>18 / 88 | 20.5%<br>18 / 88 | 20.5%<br>18 / 88 | **0.0%**<br>**0 / 88** |
| secure-contexts | 83.7%<br>72 / 86 | 95.3%<br>82 / 86 | 91.9%<br>79 / 86 | 100.0%<br>86 / 86 | 93.0%<br>80 / 86 | **0.0%**<br>**0 / 86** |
| web-bundle | 46.5%<br>40 / 86 | 1.2%<br>1 / 86 | 1.2%<br>1 / 86 | 1.2%<br>1 / 86 | 1.2%<br>1 / 86 | **0.0%**<br>**0 / 86** |
| html-ruby-extensions | 31.0%<br>26 / 84 | 100.0%<br>84 / 84 | 31.0%<br>26 / 84 | 98.8%<br>83 / 84 | 4.8%<br>4 / 84 | **0.0%**<br>**0 / 84** |
| netinfo | 88.1%<br>74 / 84 | 40.5%<br>34 / 84 | 40.5%<br>34 / 84 | 40.5%<br>34 / 84 | 40.5%<br>34 / 84 | **0.0%**<br>**0 / 84** |
| longtask-timing | 86.2%<br>69 / 80 | 1.2%<br>1 / 80 | 1.2%<br>1 / 80 | 1.2%<br>1 / 80 | 1.2%<br>1 / 80 | **0.0%**<br>**0 / 80** |
| paint-timing | 92.4%<br>73 / 79 | 72.2%<br>57 / 79 | 57.0%<br>45 / 79 | 89.9%<br>71 / 79 | 87.3%<br>69 / 79 | **0.0%**<br>**0 / 79** |
| encoding-detection | 80.0%<br>60 / 75 | 100.0%<br>75 / 75 | 33.3%<br>25 / 75 | 66.7%<br>50 / 75 | 96.0%<br>72 / 75 | **0.0%**<br>**0 / 75** |
| device-bound-session-credentials | 81.1%<br>60 / 74 | 2.7%<br>2 / 74 | 2.7%<br>2 / 74 | 2.7%<br>2 / 74 | 2.7%<br>2 / 74 | **0.0%**<br>**0 / 74** |
| screen-wake-lock | 90.5%<br>67 / 74 | 83.8%<br>62 / 74 | 52.7%<br>39 / 74 | 18.9%<br>14 / 74 | 20.3%<br>15 / 74 | **0.0%**<br>**0 / 74** |
| pointerlock | 91.7%<br>66 / 72 | 90.3%<br>65 / 72 | 86.1%<br>62 / 72 | 93.1%<br>67 / 72 | 45.8%<br>33 / 72 | **0.0%**<br>**0 / 72** |
| secure-payment-confirmation | 95.8%<br>68 / 71 | 9.9%<br>7 / 71 | 14.1%<br>10 / 71 | 7.0%<br>5 / 71 | 4.2%<br>3 / 71 | **0.0%**<br>**0 / 71** |
| jpegxl | 97.1%<br>68 / 70 | 97.1%<br>68 / 70 | 57.1%<br>40 / 70 | 75.7%<br>53 / 70 | 4.3%<br>3 / 70 | **0.0%**<br>**0 / 70** |
| mediacapture-fromelement | 84.1%<br>58 / 69 | 79.7%<br>55 / 69 | 56.5%<br>39 / 69 | 56.5%<br>39 / 69 | 34.8%<br>24 / 69 | **0.0%**<br>**0 / 69** |
| periodic-background-sync | 61.8%<br>42 / 68 | 29.4%<br>20 / 68 | 29.4%<br>20 / 68 | 29.4%<br>20 / 68 | 29.4%<br>20 / 68 | **0.0%**<br>**0 / 68** |
| web-share | 23.5%<br>16 / 68 | 23.5%<br>16 / 68 | 91.2%<br>62 / 68 | 23.5%<br>16 / 68 | 23.5%<br>16 / 68 | **0.0%**<br>**0 / 68** |
| webrtc-identity | 32.4%<br>22 / 68 | 55.9%<br>38 / 68 | 30.9%<br>21 / 68 | 30.9%<br>21 / 68 | 30.9%<br>21 / 68 | **0.0%**<br>**0 / 68** |
| badging | 68.7%<br>46 / 67 | 50.7%<br>34 / 67 | 50.7%<br>34 / 67 | 50.7%<br>34 / 67 | 50.7%<br>34 / 67 | **0.0%**<br>**0 / 67** |
| webrtc-svc | 100.0%<br>67 / 67 | 3.0%<br>2 / 67 | 3.0%<br>2 / 67 | 3.0%<br>2 / 67 | 0.0%<br>0 / 67 | **0.0%**<br>**0 / 67** |
| mathml-aam | 93.9%<br>62 / 66 | 97.0%<br>64 / 66 | 0.0%<br>0 / 66 | 0.0%<br>0 / 66 | 0.0%<br>0 / 66 | **0.0%**<br>**0 / 66** |
| battery-status | 90.8%<br>59 / 65 | 18.5%<br>12 / 65 | 18.5%<br>12 / 65 | 32.3%<br>21 / 65 | 18.5%<br>12 / 65 | **0.0%**<br>**0 / 65** |
| png | 100.0%<br>65 / 65 | 98.5%<br>64 / 65 | 47.7%<br>31 / 65 | 100.0%<br>65 / 65 | 46.2%<br>30 / 65 | **0.0%**<br>**0 / 65** |
| js-self-profiling | 57.8%<br>37 / 64 | 3.1%<br>2 / 64 | 3.1%<br>2 / 64 | 3.1%<br>2 / 64 | 3.1%<br>2 / 64 | **0.0%**<br>**0 / 64** |
| screen-orientation | 59.4%<br>38 / 64 | 65.6%<br>42 / 64 | 35.9%<br>23 / 64 | 56.2%<br>36 / 64 | 9.4%<br>6 / 64 | **0.0%**<br>**0 / 64** |
| accessibility | 100.0%<br>60 / 60 | 100.0%<br>60 / 60 | 100.0%<br>60 / 60 | 100.0%<br>60 / 60 | 96.7%<br>58 / 60 | **0.0%**<br>**0 / 60** |
| clear-site-data | 83.1%<br>49 / 59 | 89.8%<br>53 / 59 | 64.4%<br>38 / 59 | 39.0%<br>23 / 59 | 33.9%<br>20 / 59 | **0.0%**<br>**0 / 59** |
| focus | 100.0%<br>59 / 59 | 93.2%<br>55 / 59 | 59.3%<br>35 / 59 | 55.9%<br>33 / 59 | 50.8%<br>30 / 59 | **0.0%**<br>**0 / 59** |
| requestidlecallback | 96.6%<br>57 / 59 | 98.3%<br>58 / 59 | 16.9%<br>10 / 59 | 96.6%<br>57 / 59 | 16.9%<br>10 / 59 | **0.0%**<br>**0 / 59** |
| container-timing | 0.0%<br>0 / 58 | 0.0%<br>0 / 58 | 0.0%<br>0 / 58 | 0.0%<br>0 / 58 | 0.0%<br>0 / 58 | **0.0%**<br>**0 / 58** |
| loading | 98.2%<br>56 / 57 | 91.2%<br>52 / 57 | 47.4%<br>27 / 57 | 36.8%<br>21 / 57 | 35.1%<br>20 / 57 | **0.0%**<br>**0 / 57** |
| element-timing | 89.3%<br>50 / 56 | 5.4%<br>3 / 56 | 5.4%<br>3 / 56 | 5.4%<br>3 / 56 | 5.4%<br>3 / 56 | **0.0%**<br>**0 / 56** |
| gyroscope | 98.2%<br>54 / 55 | 7.3%<br>4 / 55 | 7.3%<br>4 / 55 | 7.3%<br>4 / 55 | 7.3%<br>4 / 55 | **0.0%**<br>**0 / 55** |
| svg-aam | 90.7%<br>49 / 54 | 90.7%<br>49 / 54 | 88.9%<br>48 / 54 | 88.9%<br>48 / 54 | 29.6%<br>16 / 54 | **0.0%**<br>**0 / 54** |
| web-extensions | 100.0%<br>53 / 53 | 86.8%<br>46 / 53 | 49.1%<br>26 / 53 | 0.0%<br>0 / 53 | 0.0%<br>0 / 53 | **0.0%**<br>**0 / 53** |
| imagebitmap-renderingcontext | 55.8%<br>29 / 52 | 100.0%<br>52 / 52 | 100.0%<br>52 / 52 | 19.2%<br>10 / 52 | 48.1%<br>25 / 52 | **0.0%**<br>**0 / 52** |
| subapps | 21.6%<br>11 / 51 | 21.6%<br>11 / 51 | 21.6%<br>11 / 51 | 21.6%<br>11 / 51 | 21.6%<br>11 / 51 | **0.0%**<br>**0 / 51** |
| ambient-light | 98.0%<br>49 / 50 | 8.0%<br>4 / 50 | 8.0%<br>4 / 50 | 8.0%<br>4 / 50 | 8.0%<br>4 / 50 | **0.0%**<br>**0 / 50** |
| payment-method-manifest | 96.0%<br>48 / 50 | 0.0%<br>0 / 50 | 0.0%<br>0 / 50 | 0.0%<br>0 / 50 | 0.0%<br>0 / 50 | **0.0%**<br>**0 / 50** |
| remote-playback | 100.0%<br>47 / 47 | 25.5%<br>12 / 47 | 97.9%<br>46 / 47 | 25.5%<br>12 / 47 | 25.5%<br>12 / 47 | **0.0%**<br>**0 / 47** |
| generic-sensor | 100.0%<br>46 / 46 | 4.3%<br>2 / 46 | 4.3%<br>2 / 46 | 4.3%<br>2 / 46 | 4.3%<br>2 / 46 | **0.0%**<br>**0 / 46** |
| audio-output | 44.4%<br>20 / 45 | 100.0%<br>45 / 45 | 48.9%<br>22 / 45 | 42.2%<br>19 / 45 | 37.8%<br>17 / 45 | **0.0%**<br>**0 / 45** |
| virtual-keyboard | 100.0%<br>43 / 43 | 34.9%<br>15 / 43 | 34.9%<br>15 / 43 | 34.9%<br>15 / 43 | 34.9%<br>15 / 43 | **0.0%**<br>**0 / 43** |
| is-input-pending | 92.7%<br>38 / 41 | 31.7%<br>13 / 41 | 31.7%<br>13 / 41 | 31.7%<br>13 / 41 | 31.7%<br>13 / 41 | **0.0%**<br>**0 / 41** |
| page-visibility | 100.0%<br>41 / 41 | 90.2%<br>37 / 41 | 87.8%<br>36 / 41 | 100.0%<br>41 / 41 | 70.7%<br>29 / 41 | **0.0%**<br>**0 / 41** |
| audio-session | 35.0%<br>14 / 40 | 35.0%<br>14 / 40 | 87.5%<br>35 / 40 | 35.0%<br>14 / 40 | 35.0%<br>14 / 40 | **0.0%**<br>**0 / 40** |
| device-memory | 100.0%<br>40 / 40 | 85.0%<br>34 / 40 | 85.0%<br>34 / 40 | 100.0%<br>40 / 40 | 85.0%<br>34 / 40 | **0.0%**<br>**0 / 40** |
| document-picture-in-picture | 97.5%<br>39 / 40 | 97.5%<br>39 / 40 | 2.5%<br>1 / 40 | 2.5%<br>1 / 40 | 2.5%<br>1 / 40 | **0.0%**<br>**0 / 40** |
| dpub-aam | 100.0%<br>39 / 39 | 100.0%<br>39 / 39 | 0.0%<br>0 / 39 | 0.0%<br>0 / 39 | 0.0%<br>0 / 39 | **0.0%**<br>**0 / 39** |
| old-tests | 97.4%<br>38 / 39 | 97.4%<br>38 / 39 | 48.7%<br>19 / 39 | 89.7%<br>35 / 39 | 87.2%<br>34 / 39 | **0.0%**<br>**0 / 39** |
| font-access | 81.6%<br>31 / 38 | 13.2%<br>5 / 38 | 13.2%<br>5 / 38 | 13.2%<br>5 / 38 | 2.6%<br>1 / 38 | **0.0%**<br>**0 / 38** |
| keyboard-lock | 94.7%<br>36 / 38 | 36.8%<br>14 / 38 | 36.8%<br>14 / 38 | 36.8%<br>14 / 38 | 36.8%<br>14 / 38 | **0.0%**<br>**0 / 38** |
| video-rvfc | 100.0%<br>37 / 37 | 83.8%<br>31 / 37 | 83.8%<br>31 / 37 | 81.1%<br>30 / 37 | 32.4%<br>12 / 37 | **0.0%**<br>**0 / 37** |
| visual-viewport | 97.3%<br>36 / 37 | 94.6%<br>35 / 37 | 94.6%<br>35 / 37 | 89.2%<br>33 / 37 | 0.0%<br>0 / 37 | **0.0%**<br>**0 / 37** |
| background-sync | 100.0%<br>35 / 35 | 48.6%<br>17 / 35 | 48.6%<br>17 / 35 | 48.6%<br>17 / 35 | 45.7%<br>16 / 35 | **0.0%**<br>**0 / 35** |
| device-posture | 100.0%<br>31 / 31 | 45.2%<br>14 / 31 | 45.2%<br>14 / 31 | 45.2%<br>14 / 31 | 45.2%<br>14 / 31 | **0.0%**<br>**0 / 31** |
| webrtc-ice | 0.0%<br>0 / 31 | 0.0%<br>0 / 31 | 0.0%<br>0 / 31 | 0.0%<br>0 / 31 | 0.0%<br>0 / 31 | **0.0%**<br>**0 / 31** |
| media-playback-quality | 100.0%<br>30 / 30 | 93.3%<br>28 / 30 | 100.0%<br>30 / 30 | 100.0%<br>30 / 30 | 36.7%<br>11 / 30 | **0.0%**<br>**0 / 30** |
| input-device-capabilities | 78.6%<br>22 / 28 | 32.1%<br>9 / 28 | 32.1%<br>9 / 28 | 32.1%<br>9 / 28 | 32.1%<br>9 / 28 | **0.0%**<br>**0 / 28** |
| window-management | 21.4%<br>6 / 28 | 0.0%<br>0 / 28 | 0.0%<br>0 / 28 | 0.0%<br>0 / 28 | 0.0%<br>0 / 28 | **0.0%**<br>**0 / 28** |
| keyboard-map | 92.6%<br>25 / 27 | 14.8%<br>4 / 27 | 14.8%<br>4 / 27 | 14.8%<br>4 / 27 | 14.8%<br>4 / 27 | **0.0%**<br>**0 / 27** |
| captured-mouse-events | 34.6%<br>9 / 26 | 7.7%<br>2 / 26 | 7.7%<br>2 / 26 | 7.7%<br>2 / 26 | 7.7%<br>2 / 26 | **0.0%**<br>**0 / 26** |
| density-size-correction | 61.5%<br>16 / 26 | 84.6%<br>22 / 26 | 80.8%<br>21 / 26 | 15.4%<br>4 / 26 | 26.9%<br>7 / 26 | **0.0%**<br>**0 / 26** |
| vibration | 100.0%<br>26 / 26 | 50.0%<br>13 / 26 | 50.0%<br>13 / 26 | 50.0%<br>13 / 26 | 50.0%<br>13 / 26 | **0.0%**<br>**0 / 26** |
| page-lifecycle | 83.3%<br>20 / 24 | 58.3%<br>14 / 24 | 58.3%<br>14 / 24 | 58.3%<br>14 / 24 | 58.3%<br>14 / 24 | **0.0%**<br>**0 / 24** |
| mst-content-hint | 100.0%<br>23 / 23 | 56.5%<br>13 / 23 | 87.0%<br>20 / 23 | 43.5%<br>10 / 23 | 26.1%<br>6 / 23 | **0.0%**<br>**0 / 23** |
| autoplay-policy-detection | 63.6%<br>14 / 22 | 100.0%<br>22 / 22 | 63.6%<br>14 / 22 | 63.6%<br>14 / 22 | 63.6%<br>14 / 22 | **0.0%**<br>**0 / 22** |
| html-media-capture | 63.6%<br>14 / 22 | 63.6%<br>14 / 22 | 63.6%<br>14 / 22 | 63.6%<br>14 / 22 | 63.6%<br>14 / 22 | **0.0%**<br>**0 / 22** |
| ecmascript | 100.0%<br>21 / 21 | 100.0%<br>21 / 21 | 100.0%<br>21 / 21 | 100.0%<br>21 / 21 | 100.0%<br>21 / 21 | **0.0%**<br>**0 / 21** |
| measure-memory | 75.0%<br>15 / 20 | 20.0%<br>4 / 20 | 20.0%<br>4 / 20 | 20.0%<br>4 / 20 | 20.0%<br>4 / 20 | **0.0%**<br>**0 / 20** |
| document-policy | 15.8%<br>3 / 19 | 15.8%<br>3 / 19 | 15.8%<br>3 / 19 | 15.8%<br>3 / 19 | 15.8%<br>3 / 19 | **0.0%**<br>**0 / 19** |
| fenced-frame | 31.6%<br>6 / 19 | 31.6%<br>6 / 19 | 26.3%<br>5 / 19 | 31.6%<br>6 / 19 | 31.6%<br>6 / 19 | **0.0%**<br>**0 / 19** |
| proximity | 15.8%<br>3 / 19 | 15.8%<br>3 / 19 | 15.8%<br>3 / 19 | 15.8%<br>3 / 19 | 15.8%<br>3 / 19 | **0.0%**<br>**0 / 19** |
| web-install | 100.0%<br>19 / 19 | 10.5%<br>2 / 19 | 10.5%<br>2 / 19 | 10.5%<br>2 / 19 | 10.5%<br>2 / 19 | **0.0%**<br>**0 / 19** |
| installedapp | 100.0%<br>18 / 18 | 77.8%<br>14 / 18 | 77.8%<br>14 / 18 | 77.8%<br>14 / 18 | 77.8%<br>14 / 18 | **0.0%**<br>**0 / 18** |
| merchant-validation | 5.9%<br>1 / 17 | 5.9%<br>1 / 17 | 100.0%<br>17 / 17 | 5.9%<br>1 / 17 | 5.9%<br>1 / 17 | **0.0%**<br>**0 / 17** |
| private-click-measurement | 88.2%<br>15 / 17 | 88.2%<br>15 / 17 | 100.0%<br>17 / 17 | 88.2%<br>15 / 17 | 88.2%<br>15 / 17 | **0.0%**<br>**0 / 17** |
| trust-tokens | 100.0%<br>15 / 15 | 40.0%<br>6 / 15 | 40.0%<br>6 / 15 | 40.0%<br>6 / 15 | 40.0%<br>6 / 15 | **0.0%**<br>**0 / 15** |
| delegated-ink | 100.0%<br>14 / 14 | 0.0%<br>0 / 14 | 0.0%<br>0 / 14 | 0.0%<br>0 / 14 | 0.0%<br>0 / 14 | **0.0%**<br>**0 / 14** |
| permissions-request | 57.1%<br>8 / 14 | 57.1%<br>8 / 14 | 57.1%<br>8 / 14 | 57.1%<br>8 / 14 | 100.0%<br>14 / 14 | **0.0%**<br>**0 / 14** |
| permissions-revoke | 57.1%<br>8 / 14 | 57.1%<br>8 / 14 | 57.1%<br>8 / 14 | 57.1%<br>8 / 14 | 100.0%<br>14 / 14 | **0.0%**<br>**0 / 14** |
| web-otp | 100.0%<br>13 / 13 | 46.2%<br>6 / 13 | 46.2%<br>6 / 13 | 46.2%<br>6 / 13 | 46.2%<br>6 / 13 | **0.0%**<br>**0 / 13** |
| network-error-logging | 83.3%<br>10 / 12 | 0.0%<br>0 / 12 | 0.0%<br>0 / 12 | 0.0%<br>0 / 12 | 0.0%<br>0 / 12 | **0.0%**<br>**0 / 12** |
| timing-entrytypes-registry | 100.0%<br>12 / 12 | 91.7%<br>11 / 12 | 91.7%<br>11 / 12 | 91.7%<br>11 / 12 | 91.7%<br>11 / 12 | **0.0%**<br>**0 / 12** |
| eyedropper | 100.0%<br>11 / 11 | 36.4%<br>4 / 11 | 36.4%<br>4 / 11 | 36.4%<br>4 / 11 | 36.4%<br>4 / 11 | **0.0%**<br>**0 / 11** |
| contenteditable | 80.0%<br>8 / 10 | 100.0%<br>10 / 10 | 100.0%<br>10 / 10 | 100.0%<br>10 / 10 | 80.0%<br>8 / 10 | **0.0%**<br>**0 / 10** |
| savedata | 100.0%<br>10 / 10 | 60.0%<br>6 / 10 | 60.0%<br>6 / 10 | 60.0%<br>6 / 10 | 60.0%<br>6 / 10 | **0.0%**<br>**0 / 10** |
| contacts | 22.2%<br>2 / 9 | 0.0%<br>0 / 9 | 0.0%<br>0 / 9 | 0.0%<br>0 / 9 | 0.0%<br>0 / 9 | **0.0%**<br>**0 / 9** |
| direct-sockets | 11.1%<br>1 / 9 | 11.1%<br>1 / 9 | 11.1%<br>1 / 9 | 11.1%<br>1 / 9 | 0.0%<br>0 / 9 | **0.0%**<br>**0 / 9** |
| managed | 33.3%<br>3 / 9 | 0.0%<br>0 / 9 | 0.0%<br>0 / 9 | 0.0%<br>0 / 9 | 0.0%<br>0 / 9 | **0.0%**<br>**0 / 9** |
| screen-details | 77.8%<br>7 / 9 | 0.0%<br>0 / 9 | 0.0%<br>0 / 9 | 22.2%<br>2 / 9 | 0.0%<br>0 / 9 | **0.0%**<br>**0 / 9** |
| webrtc-priority | 77.8%<br>7 / 9 | 44.4%<br>4 / 9 | 88.9%<br>8 / 9 | 0.0%<br>0 / 9 | 0.0%<br>0 / 9 | **0.0%**<br>**0 / 9** |
| content-dpr | 83.3%<br>5 / 6 | 16.7%<br>1 / 6 | 16.7%<br>1 / 6 | 16.7%<br>1 / 6 | 16.7%<br>1 / 6 | **0.0%**<br>**0 / 6** |
| https-upgrades | 16.7%<br>1 / 6 | 16.7%<br>1 / 6 | 16.7%<br>1 / 6 | 16.7%<br>1 / 6 | 16.7%<br>1 / 6 | **0.0%**<br>**0 / 6** |
| mediacapture-region | 100.0%<br>6 / 6 | 0.0%<br>0 / 6 | 0.0%<br>0 / 6 | 0.0%<br>0 / 6 | 0.0%<br>0 / 6 | **0.0%**<br>**0 / 6** |
| payment-method-basic-card | 33.3%<br>2 / 6 | 0.0%<br>0 / 6 | 33.3%<br>2 / 6 | 0.0%<br>0 / 6 | 0.0%<br>0 / 6 | **0.0%**<br>**0 / 6** |
| mediacapture-handle | 100.0%<br>5 / 5 | 0.0%<br>0 / 5 | 0.0%<br>0 / 5 | 0.0%<br>0 / 5 | 0.0%<br>0 / 5 | **0.0%**<br>**0 / 5** |
| web-monetization | 60.0%<br>3 / 5 | 60.0%<br>3 / 5 | 60.0%<br>3 / 5 | 60.0%<br>3 / 5 | 60.0%<br>3 / 5 | **0.0%**<br>**0 / 5** |
| aria | 100.0%<br>4 / 4 | 100.0%<br>4 / 4 | 0.0%<br>0 / 4 | 0.0%<br>0 / 4 | 0.0%<br>0 / 4 | **0.0%**<br>**0 / 4** |
| deprecation-reporting | 100.0%<br>4 / 4 | 100.0%<br>4 / 4 | 100.0%<br>4 / 4 | 100.0%<br>4 / 4 | 100.0%<br>4 / 4 | **0.0%**<br>**0 / 4** |
| intervention-reporting | 100.0%<br>4 / 4 | 100.0%<br>4 / 4 | 100.0%<br>4 / 4 | 100.0%<br>4 / 4 | 100.0%<br>4 / 4 | **0.0%**<br>**0 / 4** |
| payment-method-id | 0.0%<br>0 / 4 | 0.0%<br>0 / 4 | 100.0%<br>4 / 4 | 0.0%<br>0 / 4 | 0.0%<br>0 / 4 | **0.0%**<br>**0 / 4** |
| graphics-aria | 100.0%<br>3 / 3 | 0.0%<br>0 / 3 | 100.0%<br>3 / 3 | 100.0%<br>3 / 3 | 0.0%<br>0 / 3 | **0.0%**<br>**0 / 3** |
| viewport-segments | 100.0%<br>3 / 3 | 0.0%<br>0 / 3 | 0.0%<br>0 / 3 | 0.0%<br>0 / 3 | 0.0%<br>0 / 3 | **0.0%**<br>**0 / 3** |
| apng | 100.0%<br>2 / 2 | 100.0%<br>2 / 2 | 100.0%<br>2 / 2 | 100.0%<br>2 / 2 | 100.0%<br>2 / 2 | **0.0%**<br>**0 / 2** |
| avif | 100.0%<br>2 / 2 | 100.0%<br>2 / 2 | 100.0%<br>2 / 2 | 100.0%<br>2 / 2 | 0.0%<br>0 / 2 | **0.0%**<br>**0 / 2** |
| cssom | 100.0%<br>2 / 2 | 100.0%<br>2 / 2 | 100.0%<br>2 / 2 | 100.0%<br>2 / 2 | 100.0%<br>2 / 2 | **0.0%**<br>**0 / 2** |
| nav-tracking-mitigations | 100.0%<br>2 / 2 | 0.0%<br>0 / 2 | 0.0%<br>0 / 2 | 0.0%<br>0 / 2 | 100.0%<br>2 / 2 | **0.0%**<br>**0 / 2** |
| scroll-performance-timing | 0.0%<br>0 / 2 | 0.0%<br>0 / 2 | 0.0%<br>0 / 2 | 0.0%<br>0 / 2 | 0.0%<br>0 / 2 | **0.0%**<br>**0 / 2** |
| cpu-performance | 100.0%<br>1 / 1 | 0.0%<br>0 / 1 | 0.0%<br>0 / 1 | 0.0%<br>0 / 1 | 0.0%<br>0 / 1 | **0.0%**<br>**0 / 1** |
| geolocation-sensor | 100.0%<br>1 / 1 | 100.0%<br>1 / 1 | 100.0%<br>1 / 1 | 100.0%<br>1 / 1 | 100.0%<br>1 / 1 | **0.0%**<br>**0 / 1** |
| gif | 100.0%<br>1 / 1 | 100.0%<br>1 / 1 | 0.0%<br>0 / 1 | 100.0%<br>1 / 1 | 0.0%<br>0 / 1 | **0.0%**<br>**0 / 1** |
| hsts | 0.0%<br>0 / 1 | 100.0%<br>1 / 1 | 100.0%<br>1 / 1 | 0.0%<br>0 / 1 | 0.0%<br>0 / 1 | **0.0%**<br>**0 / 1** |
| print | 0.0%<br>0 / 1 | 0.0%<br>0 / 1 | 100.0%<br>1 / 1 | 0.0%<br>0 / 1 | 100.0%<br>1 / 1 | **0.0%**<br>**0 / 1** |
| viewport | 100.0%<br>1 / 1 | 0.0%<br>0 / 1 | 0.0%<br>0 / 1 | 0.0%<br>0 / 1 | 0.0%<br>0 / 1 | **0.0%**<br>**0 / 1** |

Runs: Chrome 159.0.8154.112, Firefox 162.0.1, Safari 27.3 (22626.1.17.11.6), Ladybird 1.0-8fef7d87513 and Servo
0.9.0-e6a7c8e27 on wpt `378208eb`, 18 December 2026
([wpt.fyi](https://wpt.fyi/results/?run_id=5894267609022464&run_id=6233913085919232&run_id=5932233467363328&run_id=5955704121458688&run_id=5352057515802624));
light v0.2.7 on wpt `d6179d36`, 30 November 2026, its `css` row from all of `css`, 27 December 2026. Ladybird and
Servo have no releases: nightly builds.

Scored as [Blitz](https://blitz.is/wpt) is: a row's total is the whole suite's subtests there (the most any of these
runs counts, a test without subtests counting as one), so what light does not run counts as failed; light's runs cover
385,761 of the 1,167,618 subtests of the Total. The Total leaves out `encoding`, as Blitz's page does: its 1,152,472
subtests, most of them one a character of the Japanese, Korean and Chinese legacy encodings, are as many as all the
other areas together.
<!-- end of wpt table -->

## Go further

- [Reference](docs/reference.md): the address field, shortcuts, settings, what light tells a site, frames,
  downloads, WebDriver, web-platform-tests, under the hood.
- [The model on this device](docs/model.md): what it does, what it downloads, how it is kept apart.
- [Building, testing and releasing](docs/development.md).

## Licence

Code under [MIT](LICENSE). The pages in the screenshots belong to their authors. V8, wgpu-native, llama.cpp,
the models and the lists of words that light breaks lines by have their own licences; the archives carry those of what
they ship.
