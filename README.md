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
- **Developer tools**: Inspector, Console, Network with HAR export, Performance, Warnings, and Storage with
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
- No HTTP cache, no file upload, no HTTP sign-in, no Content Security Policy.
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
| **Total** | 94.0%<br>1,094,128 / 1,163,432 | 89.5%<br>1,041,118 / 1,163,432 | 85.8%<br>998,327 / 1,163,432 | 91.7%<br>1,067,295 / 1,163,432 | 76.9%<br>894,417 / 1,163,432 | **27.3%**<br>**318,140 / 1,163,432** |
| encoding | 100.0%<br>1,152,169 / 1,152,444 | 100.0%<br>1,152,179 / 1,152,444 | 100.0%<br>1,152,426 / 1,152,444 | 100.0%<br>1,152,444 / 1,152,444 | 100.0%<br>1,151,868 / 1,152,444 | **0.3%**<br>**3,612 / 1,152,444** |
| css | 92.5%<br>211,477 / 228,597 | 85.1%<br>194,450 / 228,597 | 85.1%<br>194,533 / 228,597 | 90.5%<br>206,962 / 228,597 | 53.7%<br>122,784 / 228,597 | **79.1%**<br>**180,720 / 228,597** |
| wasm | 99.8%<br>192,172 / 192,594 | 99.8%<br>192,267 / 192,594 | 97.7%<br>188,178 / 192,594 | 99.6%<br>191,908 / 192,594 | 99.6%<br>191,842 / 192,594 | **0.0%**<br>**0 / 192,594** |
| html | 96.2%<br>156,097 / 162,342 | 93.7%<br>152,097 / 162,342 | 92.6%<br>150,278 / 162,342 | 94.6%<br>153,539 / 162,342 | 87.7%<br>142,395 / 162,342 | **42.4%**<br>**68,866 / 162,342** |
| editing | 92.6%<br>108,701 / 117,418 | 95.3%<br>111,856 / 117,418 | 90.0%<br>105,687 / 117,418 | 98.1%<br>115,228 / 117,418 | 80.4%<br>94,455 / 117,418 | **0.0%**<br>**0 / 117,418** |
| WebCryptoAPI | 78.9%<br>56,012 / 70,994 | 74.0%<br>52,502 / 70,994 | 67.4%<br>47,878 / 70,994 | 94.6%<br>67,146 / 70,994 | 97.1%<br>68,941 / 70,994 | **0.0%**<br>**0 / 70,994** |
| dom | 99.3%<br>66,800 / 67,280 | 97.2%<br>65,407 / 67,280 | 96.9%<br>65,167 / 67,280 | 97.3%<br>65,493 / 67,280 | 96.5%<br>64,899 / 67,280 | **91.0%**<br>**61,213 / 67,280** |
| third_party | 97.4%<br>52,449 / 53,871 | 97.9%<br>52,716 / 53,871 | 84.0%<br>45,275 / 53,871 | 97.8%<br>52,709 / 53,871 | 97.2%<br>52,357 / 53,871 | **0.0%**<br>**0 / 53,871** |
| selection | 99.7%<br>34,534 / 34,633 | 97.4%<br>33,749 / 34,633 | 99.5%<br>34,446 / 34,633 | 99.0%<br>34,302 / 34,633 | 98.8%<br>34,207 / 34,633 | **0.0%**<br>**0 / 34,633** |
| svg | 95.2%<br>15,949 / 16,752 | 96.8%<br>16,221 / 16,752 | 89.6%<br>15,014 / 16,752 | 92.8%<br>15,548 / 16,752 | 34.0%<br>5,702 / 16,752 | **0.0%**<br>**0 / 16,752** |
| shadow-dom | 93.3%<br>14,448 / 15,492 | 97.7%<br>15,129 / 15,492 | 97.7%<br>15,138 / 15,492 | 97.7%<br>15,134 / 15,492 | 62.1%<br>9,617 / 15,492 | **0.0%**<br>**0 / 15,492** |
| webnn | 97.5%<br>14,142 / 14,511 | 3.3%<br>480 / 14,511 | 3.3%<br>477 / 14,511 | 3.3%<br>480 / 14,511 | 3.3%<br>480 / 14,511 | **0.0%**<br>**0 / 14,511** |
| fetch | 93.4%<br>12,513 / 13,393 | 92.4%<br>12,377 / 13,393 | 86.0%<br>11,512 / 13,393 | 90.5%<br>12,117 / 13,393 | 72.8%<br>9,752 / 13,393 | **6.4%**<br>**856 / 13,393** |
| url | 93.0%<br>12,451 / 13,390 | 88.5%<br>11,847 / 13,390 | 98.4%<br>13,173 / 13,390 | 98.4%<br>13,176 / 13,390 | 90.9%<br>12,175 / 13,390 | **25.0%**<br>**3,341 / 13,390** |
| webdriver | 94.4%<br>10,085 / 10,686 | 90.5%<br>9,676 / 10,686 | 5.5%<br>588 / 10,686 | 71.2%<br>7,607 / 10,686 | 30.0%<br>3,202 / 10,686 | **0.0%**<br>**0 / 10,686** |
| referrer-policy | 96.1%<br>8,476 / 8,816 | 93.1%<br>8,208 / 8,816 | 92.4%<br>8,145 / 8,816 | 99.3%<br>8,756 / 8,816 | 91.4%<br>8,062 / 8,816 | **0.0%**<br>**0 / 8,816** |
| quirks | 99.9%<br>7,029 / 7,036 | 99.7%<br>7,018 / 7,036 | 99.6%<br>7,010 / 7,036 | 99.4%<br>6,993 / 7,036 | 99.7%<br>7,017 / 7,036 | **0.0%**<br>**0 / 7,036** |
| IndexedDB | 99.9%<br>5,910 / 5,918 | 99.7%<br>5,901 / 5,918 | 88.4%<br>5,234 / 5,918 | 99.7%<br>5,899 / 5,918 | 56.8%<br>3,364 / 5,918 | **21.0%**<br>**1,245 / 5,918** |
| webaudio | 98.0%<br>5,776 / 5,892 | 83.1%<br>4,894 / 5,892 | 94.2%<br>5,550 / 5,892 | 94.4%<br>5,564 / 5,892 | 78.0%<br>4,594 / 5,892 | **0.0%**<br>**0 / 5,892** |
| streams | 95.1%<br>5,534 / 5,817 | 97.7%<br>5,685 / 5,817 | 97.9%<br>5,696 / 5,817 | 98.9%<br>5,752 / 5,817 | 70.4%<br>4,096 / 5,817 | **0.0%**<br>**0 / 5,817** |
| mathml | 97.4%<br>4,959 / 5,089 | 76.4%<br>3,886 / 5,089 | 80.1%<br>4,076 / 5,089 | 97.8%<br>4,977 / 5,089 | 21.7%<br>1,104 / 5,089 | **0.0%**<br>**0 / 5,089** |
| custom-elements | 96.2%<br>4,836 / 5,028 | 97.0%<br>4,876 / 5,028 | 79.0%<br>3,973 / 5,028 | 96.4%<br>4,848 / 5,028 | 85.7%<br>4,308 / 5,028 | **0.0%**<br>**0 / 5,028** |
| content-security-policy | 85.0%<br>4,144 / 4,875 | 76.9%<br>3,747 / 4,875 | 74.0%<br>3,608 / 4,875 | 78.0%<br>3,804 / 4,875 | 71.4%<br>3,479 / 4,875 | **0.0%**<br>**0 / 4,875** |
| webcodecs | 91.8%<br>4,344 / 4,732 | 68.2%<br>3,226 / 4,732 | 39.1%<br>1,848 / 4,732 | 0.3%<br>16 / 4,732 | 0.4%<br>17 / 4,732 | **0.0%**<br>**0 / 4,732** |
| web-animations | 95.3%<br>4,147 / 4,351 | 95.3%<br>4,148 / 4,351 | 94.6%<br>4,116 / 4,351 | 89.5%<br>3,896 / 4,351 | 3.7%<br>162 / 4,351 | **0.0%**<br>**0 / 4,351** |
| webgl | 99.6%<br>4,280 / 4,298 | 98.0%<br>4,214 / 4,298 | 97.9%<br>4,208 / 4,298 | 99.1%<br>4,260 / 4,298 | 99.3%<br>4,268 / 4,298 | **0.0%**<br>**0 / 4,298** |
| mimesniff | 38.8%<br>1,511 / 3,899 | 55.4%<br>2,159 / 3,899 | 37.8%<br>1,475 / 3,899 | 68.8%<br>2,683 / 3,899 | 50.3%<br>1,963 / 3,899 | **0.0%**<br>**0 / 3,899** |
| sanitizer-api | 97.7%<br>3,752 / 3,839 | 69.9%<br>2,684 / 3,839 | 7.9%<br>304 / 3,839 | 97.9%<br>3,760 / 3,839 | 67.5%<br>2,592 / 3,839 | **0.0%**<br>**0 / 3,839** |
| domparsing | 97.0%<br>3,683 / 3,796 | 23.8%<br>905 / 3,796 | 22.1%<br>838 / 3,796 | 55.7%<br>2,115 / 3,796 | 21.7%<br>824 / 3,796 | **11.1%**<br>**422 / 3,796** |
| trusted-types | 96.2%<br>3,639 / 3,783 | 99.0%<br>3,745 / 3,783 | 95.1%<br>3,599 / 3,783 | 95.4%<br>3,610 / 3,783 | 92.3%<br>3,490 / 3,783 | **0.0%**<br>**0 / 3,783** |
| input-events | 74.1%<br>2,504 / 3,379 | 61.3%<br>2,071 / 3,379 | 73.1%<br>2,469 / 3,379 | 70.2%<br>2,371 / 3,379 | 31.7%<br>1,072 / 3,379 | **0.0%**<br>**0 / 3,379** |
| service-workers | 91.9%<br>3,012 / 3,278 | 90.1%<br>2,955 / 3,278 | 91.6%<br>3,002 / 3,278 | 90.2%<br>2,956 / 3,278 | 5.6%<br>182 / 3,278 | **0.0%**<br>**0 / 3,278** |
| urlpattern | 92.8%<br>3,030 / 3,266 | 92.8%<br>3,030 / 3,266 | 92.7%<br>3,027 / 3,266 | 92.8%<br>3,030 / 3,266 | 66.3%<br>2,166 / 3,266 | **0.0%**<br>**0 / 3,266** |
| pointerevents | 91.6%<br>2,577 / 2,812 | 80.1%<br>2,253 / 2,812 | 82.8%<br>2,327 / 2,812 | 89.6%<br>2,519 / 2,812 | 40.0%<br>1,124 / 2,812 | **0.0%**<br>**0 / 2,812** |
| websockets | 82.2%<br>2,158 / 2,626 | 64.2%<br>1,686 / 2,626 | 63.8%<br>1,676 / 2,626 | 51.7%<br>1,358 / 2,626 | 58.3%<br>1,530 / 2,626 | **0.0%**<br>**0 / 2,626** |
| webrtc | 88.2%<br>2,139 / 2,426 | 95.5%<br>2,316 / 2,426 | 86.5%<br>2,099 / 2,426 | 41.6%<br>1,009 / 2,426 | 1.2%<br>28 / 2,426 | **0.0%**<br>**0 / 2,426** |
| xhr | 96.4%<br>2,301 / 2,388 | 98.1%<br>2,343 / 2,388 | 97.4%<br>2,327 / 2,388 | 98.8%<br>2,360 / 2,388 | 92.0%<br>2,197 / 2,388 | **0.0%**<br>**0 / 2,388** |
| mixed-content | 96.5%<br>2,203 / 2,284 | 95.4%<br>2,178 / 2,284 | 92.7%<br>2,118 / 2,284 | 93.7%<br>2,141 / 2,284 | 88.1%<br>2,013 / 2,284 | **0.0%**<br>**0 / 2,284** |
| scroll-animations | 96.7%<br>2,179 / 2,253 | 62.7%<br>1,412 / 2,253 | 59.9%<br>1,350 / 2,253 | 58.0%<br>1,307 / 2,253 | 14.1%<br>317 / 2,253 | **0.0%**<br>**0 / 2,253** |
| FileAPI | 99.0%<br>1,637 / 1,653 | 96.4%<br>1,594 / 1,653 | 95.5%<br>1,579 / 1,653 | 98.5%<br>1,628 / 1,653 | 97.0%<br>1,603 / 1,653 | **0.0%**<br>**0 / 1,653** |
| workers | 91.5%<br>1,472 / 1,608 | 97.6%<br>1,569 / 1,608 | 96.1%<br>1,546 / 1,608 | 98.8%<br>1,588 / 1,608 | 95.3%<br>1,533 / 1,608 | **0.0%**<br>**0 / 1,608** |
| webtransport | 91.3%<br>1,343 / 1,471 | 89.7%<br>1,320 / 1,471 | 70.2%<br>1,032 / 1,471 | 0.8%<br>12 / 1,471 | 0.6%<br>9 / 1,471 | **0.0%**<br>**0 / 1,471** |
| webxr | 89.1%<br>1,221 / 1,371 | 10.4%<br>142 / 1,371 | 10.4%<br>142 / 1,371 | 10.4%<br>142 / 1,371 | 53.6%<br>735 / 1,371 | **0.0%**<br>**0 / 1,371** |
| compression | 77.5%<br>1,020 / 1,316 | 99.7%<br>1,312 / 1,316 | 99.9%<br>1,315 / 1,316 | 99.7%<br>1,312 / 1,316 | 67.3%<br>886 / 1,316 | **0.0%**<br>**0 / 1,316** |
| webstorage | 98.9%<br>1,297 / 1,311 | 99.4%<br>1,303 / 1,311 | 99.3%<br>1,302 / 1,311 | 99.8%<br>1,308 / 1,311 | 98.2%<br>1,287 / 1,311 | **0.0%**<br>**0 / 1,311** |
| cookies | 96.5%<br>1,253 / 1,299 | 93.2%<br>1,211 / 1,299 | 80.1%<br>1,040 / 1,299 | 97.2%<br>1,263 / 1,299 | 84.9%<br>1,103 / 1,299 | **0.0%**<br>**0 / 1,299** |
| resource-timing | 91.7%<br>1,128 / 1,230 | 80.9%<br>995 / 1,230 | 35.3%<br>434 / 1,230 | 63.7%<br>784 / 1,230 | 21.9%<br>269 / 1,230 | **0.0%**<br>**0 / 1,230** |
| domxpath | 99.0%<br>1,161 / 1,173 | 98.1%<br>1,151 / 1,173 | 99.1%<br>1,162 / 1,173 | 99.9%<br>1,172 / 1,173 | 98.5%<br>1,155 / 1,173 | **98.7%**<br>**1,158 / 1,173** |
| fs | 93.1%<br>1,046 / 1,123 | 80.9%<br>909 / 1,123 | 64.4%<br>723 / 1,123 | 89.0%<br>999 / 1,123 | 1.3%<br>15 / 1,123 | **0.0%**<br>**0 / 1,123** |
| html-aam | 85.3%<br>867 / 1,016 | 85.2%<br>866 / 1,016 | 83.0%<br>843 / 1,016 | 81.2%<br>825 / 1,016 | 24.6%<br>250 / 1,016 | **0.0%**<br>**0 / 1,016** |
| touch-events | 94.9%<br>954 / 1,005 | 76.6%<br>770 / 1,005 | 6.2%<br>62 / 1,005 | 95.3%<br>958 / 1,005 | 66.2%<br>665 / 1,005 | **0.0%**<br>**0 / 1,005** |
| upgrade-insecure-requests | 85.4%<br>840 / 984 | 53.2%<br>523 / 984 | 74.4%<br>732 / 984 | 84.6%<br>832 / 984 | 72.3%<br>711 / 984 | **0.0%**<br>**0 / 984** |
| preload | 95.3%<br>917 / 962 | 90.0%<br>866 / 962 | 56.3%<br>542 / 962 | 95.2%<br>916 / 962 | 93.1%<br>896 / 962 | **0.0%**<br>**0 / 962** |
| webusb | 81.0%<br>701 / 865 | 9.2%<br>80 / 865 | 9.2%<br>80 / 865 | 9.2%<br>80 / 865 | 8.9%<br>77 / 865 | **0.0%**<br>**0 / 865** |
| user-timing | 99.9%<br>861 / 862 | 100.0%<br>862 / 862 | 99.8%<br>860 / 862 | 100.0%<br>862 / 862 | 95.0%<br>819 / 862 | **0.0%**<br>**0 / 862** |
| webidl | 93.8%<br>786 / 838 | 96.5%<br>809 / 838 | 94.2%<br>789 / 838 | 99.4%<br>833 / 838 | 94.4%<br>791 / 838 | **0.0%**<br>**0 / 838** |
| media-source | 79.9%<br>620 / 776 | 64.6%<br>501 / 776 | 92.3%<br>716 / 776 | 72.3%<br>561 / 776 | 3.0%<br>23 / 776 | **0.0%**<br>**0 / 776** |
| mediacapture-record | 92.6%<br>704 / 760 | 91.6%<br>696 / 760 | 84.2%<br>640 / 760 | 0.3%<br>2 / 760 | 0.3%<br>2 / 760 | **0.0%**<br>**0 / 760** |
| speculation-rules | 73.5%<br>529 / 720 | 0.4%<br>3 / 720 | 15.6%<br>112 / 720 | 0.4%<br>3 / 720 | 0.4%<br>3 / 720 | **0.0%**<br>**0 / 720** |
| permissions-policy | 24.4%<br>158 / 647 | 11.4%<br>74 / 647 | 12.2%<br>79 / 647 | 10.8%<br>70 / 647 | 8.8%<br>57 / 647 | **0.0%**<br>**0 / 647** |
| cookiestore | 95.3%<br>606 / 636 | 98.1%<br>624 / 636 | 78.5%<br>499 / 636 | 85.4%<br>543 / 636 | 50.2%<br>319 / 636 | **0.0%**<br>**0 / 636** |
| navigation-api | 93.7%<br>595 / 635 | 93.7%<br>595 / 635 | 73.9%<br>469 / 635 | 81.9%<br>520 / 635 | 0.9%<br>6 / 635 | **0.0%**<br>**0 / 635** |
| wai-aria | 96.2%<br>609 / 633 | 94.9%<br>601 / 633 | 88.8%<br>562 / 633 | 88.5%<br>560 / 633 | 43.3%<br>274 / 633 | **0.0%**<br>**0 / 633** |
| ai | 6.6%<br>37 / 560 | 0.4%<br>2 / 560 | 0.4%<br>2 / 560 | 0.4%<br>2 / 560 | 0.4%<br>2 / 560 | **0.0%**<br>**0 / 560** |
| server-timing | 100.0%<br>540 / 540 | 95.9%<br>518 / 540 | 95.6%<br>516 / 540 | 95.9%<br>518 / 540 | 0.6%<br>3 / 540 | **0.0%**<br>**0 / 540** |
| web-locks | 98.3%<br>513 / 522 | 97.5%<br>509 / 522 | 94.3%<br>492 / 522 | 95.6%<br>499 / 522 | 10.7%<br>56 / 522 | **0.0%**<br>**0 / 522** |
| accname | 96.5%<br>497 / 515 | 95.0%<br>489 / 515 | 93.0%<br>479 / 515 | 93.8%<br>483 / 515 | 19.8%<br>102 / 515 | **0.0%**<br>**0 / 515** |
| webvtt | 65.0%<br>328 / 505 | 62.2%<br>314 / 505 | 67.7%<br>342 / 505 | 47.5%<br>240 / 505 | 48.7%<br>246 / 505 | **0.0%**<br>**0 / 505** |
| mediacapture-streams | 88.2%<br>443 / 502 | 66.1%<br>332 / 502 | 74.5%<br>374 / 502 | 43.2%<br>217 / 502 | 12.2%<br>61 / 502 | **0.0%**<br>**0 / 502** |
| uievents | 91.8%<br>459 / 500 | 97.0%<br>485 / 500 | 84.0%<br>420 / 500 | 89.8%<br>449 / 500 | 59.8%<br>299 / 500 | **0.0%**<br>**0 / 500** |
| subresource-integrity | 96.8%<br>479 / 495 | 67.5%<br>334 / 495 | 67.5%<br>334 / 495 | 62.6%<br>310 / 495 | 64.2%<br>318 / 495 | **0.0%**<br>**0 / 495** |
| storage | 97.5%<br>476 / 488 | 33.8%<br>165 / 488 | 33.4%<br>163 / 488 | 32.2%<br>157 / 488 | 30.3%<br>148 / 488 | **0.0%**<br>**0 / 488** |
| navigation-timing | 98.3%<br>462 / 470 | 92.8%<br>436 / 470 | 92.3%<br>434 / 470 | 91.3%<br>429 / 470 | 83.0%<br>390 / 470 | **0.0%**<br>**0 / 470** |
| cors | 100.0%<br>463 / 463 | 99.1%<br>459 / 463 | 95.2%<br>441 / 463 | 99.1%<br>459 / 463 | 90.9%<br>421 / 463 | **54.9%**<br>**254 / 463** |
| intersection-observer | 90.0%<br>416 / 462 | 73.8%<br>341 / 462 | 77.7%<br>359 / 462 | 69.9%<br>323 / 462 | 69.9%<br>323 / 462 | **0.0%**<br>**0 / 462** |
| webauthn | 99.1%<br>434 / 438 | 90.2%<br>395 / 438 | 69.4%<br>304 / 438 | 47.5%<br>208 / 438 | 15.8%<br>69 / 438 | **0.0%**<br>**0 / 438** |
| import-maps | 100.0%<br>396 / 396 | 99.2%<br>393 / 396 | 98.7%<br>391 / 396 | 99.2%<br>393 / 396 | 99.5%<br>394 / 396 | **0.0%**<br>**0 / 396** |
| bluetooth | 6.3%<br>24 / 380 | 6.3%<br>24 / 380 | 6.3%<br>24 / 380 | 6.3%<br>24 / 380 | 6.3%<br>24 / 380 | **0.0%**<br>**0 / 380** |
| notifications | 82.5%<br>307 / 372 | 71.8%<br>267 / 372 | 50.5%<br>188 / 372 | 69.6%<br>259 / 372 | 57.0%<br>212 / 372 | **0.0%**<br>**0 / 372** |
| connection-allowlist | 93.5%<br>346 / 370 | 31.9%<br>118 / 370 | 33.2%<br>123 / 370 | 31.4%<br>116 / 370 | 27.0%<br>100 / 370 | **0.0%**<br>**0 / 370** |
| encrypted-media | 96.4%<br>350 / 363 | 78.5%<br>285 / 363 | 56.7%<br>206 / 363 | 41.9%<br>152 / 363 | 6.9%<br>25 / 363 | **0.0%**<br>**0 / 363** |
| infrastructure | 81.5%<br>296 / 363 | 73.8%<br>268 / 363 | 65.8%<br>239 / 363 | 68.3%<br>248 / 363 | 61.4%<br>223 / 363 | **0.0%**<br>**0 / 363** |
| media-capabilities | 89.7%<br>315 / 351 | 94.0%<br>330 / 351 | 78.1%<br>274 / 351 | 52.7%<br>185 / 351 | 12.5%<br>44 / 351 | **0.0%**<br>**0 / 351** |
| performance-timeline | 97.7%<br>340 / 348 | 89.4%<br>311 / 348 | 89.4%<br>311 / 348 | 90.5%<br>315 / 348 | 71.6%<br>249 / 348 | **0.0%**<br>**0 / 348** |
| scheduler | 100.0%<br>343 / 343 | 99.1%<br>340 / 343 | 0.6%<br>2 / 343 | 0.6%<br>2 / 343 | 0.6%<br>2 / 343 | **0.0%**<br>**0 / 343** |
| webrtc-stats | 86.7%<br>293 / 338 | 76.0%<br>257 / 338 | 78.4%<br>265 / 338 | 0.6%<br>2 / 338 | 0.6%<br>2 / 338 | **0.0%**<br>**0 / 338** |
| webmessaging | 93.1%<br>308 / 331 | 98.2%<br>325 / 331 | 93.7%<br>310 / 331 | 97.0%<br>321 / 331 | 84.9%<br>281 / 331 | **0.0%**<br>**0 / 331** |
| speech-api | 83.4%<br>266 / 319 | 95.0%<br>303 / 319 | 61.1%<br>195 / 319 | 66.1%<br>211 / 319 | 8.2%<br>26 / 319 | **0.0%**<br>**0 / 319** |
| webrtc-encoded-transform | 61.2%<br>186 / 304 | 62.5%<br>190 / 304 | 48.7%<br>148 / 304 | 28.6%<br>87 / 304 | 7.6%<br>23 / 304 | **0.0%**<br>**0 / 304** |
| webmcp | 5.5%<br>16 / 291 | 5.5%<br>16 / 291 | 5.5%<br>16 / 291 | 5.5%<br>16 / 291 | 5.5%<br>16 / 291 | **0.0%**<br>**0 / 291** |
| push-api | 92.1%<br>267 / 290 | 91.0%<br>264 / 290 | 88.6%<br>257 / 290 | 24.5%<br>71 / 290 | 19.0%<br>55 / 290 | **0.0%**<br>**0 / 290** |
| worklets | 49.7%<br>142 / 286 | 23.4%<br>67 / 286 | 23.1%<br>66 / 286 | 24.1%<br>69 / 286 | 0.0%<br>0 / 286 | **0.0%**<br>**0 / 286** |
| xml | 24.1%<br>68 / 282 | 97.9%<br>276 / 282 | 95.7%<br>270 / 282 | 25.2%<br>71 / 282 | 12.1%<br>34 / 282 | **0.0%**<br>**0 / 282** |
| fullscreen | 89.7%<br>234 / 261 | 90.4%<br>236 / 261 | 72.4%<br>189 / 261 | 87.0%<br>227 / 261 | 89.3%<br>233 / 261 | **0.0%**<br>**0 / 261** |
| background-fetch | 81.8%<br>211 / 258 | 13.2%<br>34 / 258 | 13.2%<br>34 / 258 | 13.2%<br>34 / 258 | 10.5%<br>27 / 258 | **0.0%**<br>**0 / 258** |
| clipboard-apis | 93.8%<br>241 / 257 | 79.0%<br>203 / 257 | 72.8%<br>187 / 257 | 73.2%<br>188 / 257 | 44.7%<br>115 / 257 | **0.0%**<br>**0 / 257** |
| shape-detection | 3.2%<br>8 / 250 | 3.2%<br>8 / 250 | 3.2%<br>8 / 250 | 3.2%<br>8 / 250 | 2.4%<br>6 / 250 | **0.0%**<br>**0 / 250** |
| payment-request | 86.4%<br>191 / 221 | 2.7%<br>6 / 221 | 96.8%<br>214 / 221 | 2.7%<br>6 / 221 | 2.7%<br>6 / 221 | **0.0%**<br>**0 / 221** |
| permissions | 92.9%<br>197 / 212 | 92.0%<br>195 / 212 | 73.6%<br>156 / 212 | 91.0%<br>193 / 212 | 77.4%<br>164 / 212 | **0.0%**<br>**0 / 212** |
| client-hints | 94.3%<br>197 / 209 | 56.5%<br>118 / 209 | 56.5%<br>118 / 209 | 59.3%<br>124 / 209 | 49.3%<br>103 / 209 | **0.0%**<br>**0 / 209** |
| scroll-to-text-fragment | 77.3%<br>160 / 207 | 98.1%<br>203 / 207 | 77.8%<br>161 / 207 | 95.2%<br>197 / 207 | 29.0%<br>60 / 207 | **0.0%**<br>**0 / 207** |
| core-aam | 91.2%<br>187 / 205 | 94.6%<br>194 / 205 | 3.9%<br>8 / 205 | 3.9%<br>8 / 205 | 1.5%<br>3 / 205 | **0.0%**<br>**0 / 205** |
| digital-credentials | 59.6%<br>121 / 203 | 9.4%<br>19 / 203 | 32.0%<br>65 / 203 | 8.4%<br>17 / 203 | 8.9%<br>18 / 203 | **0.0%**<br>**0 / 203** |
| screen-capture | 96.3%<br>184 / 191 | 53.9%<br>103 / 191 | 13.1%<br>25 / 191 | 9.4%<br>18 / 191 | 8.4%<br>16 / 191 | **0.0%**<br>**0 / 191** |
| compute-pressure | 99.5%<br>186 / 187 | 6.4%<br>12 / 187 | 6.4%<br>12 / 187 | 6.4%<br>12 / 187 | 4.3%<br>8 / 187 | **0.0%**<br>**0 / 187** |
| event-timing | 95.1%<br>175 / 184 | 94.6%<br>174 / 184 | 93.5%<br>172 / 184 | 95.1%<br>175 / 184 | 24.5%<br>45 / 184 | **0.0%**<br>**0 / 184** |
| fedcm | 72.8%<br>131 / 180 | 2.8%<br>5 / 180 | 1.1%<br>2 / 180 | 0.0%<br>0 / 180 | 0.6%<br>1 / 180 | **0.0%**<br>**0 / 180** |
| long-animation-frame | 75.3%<br>134 / 178 | 0.0%<br>0 / 178 | 0.0%<br>0 / 178 | 0.0%<br>0 / 178 | 0.0%<br>0 / 178 | **0.0%**<br>**0 / 178** |
| compat | 92.1%<br>163 / 177 | 92.1%<br>163 / 177 | 93.2%<br>165 / 177 | 92.7%<br>164 / 177 | 52.0%<br>92 / 177 | **0.0%**<br>**0 / 177** |
| web-nfc | 1.7%<br>3 / 174 | 1.7%<br>3 / 174 | 1.7%<br>3 / 174 | 1.7%<br>3 / 174 | 1.7%<br>3 / 174 | **0.0%**<br>**0 / 174** |
| hr-time | 92.2%<br>154 / 167 | 89.8%<br>150 / 167 | 91.0%<br>152 / 167 | 92.2%<br>154 / 167 | 68.3%<br>114 / 167 | **16.2%**<br>**27 / 167** |
| mediacapture-image | 99.4%<br>164 / 165 | 33.9%<br>56 / 165 | 54.5%<br>90 / 165 | 35.8%<br>59 / 165 | 32.7%<br>54 / 165 | **0.0%**<br>**0 / 165** |
| x-frame-options | 97.6%<br>160 / 164 | 100.0%<br>164 / 164 | 100.0%<br>164 / 164 | 100.0%<br>164 / 164 | 93.3%<br>153 / 164 | **0.0%**<br>**0 / 164** |
| file-system-access | 82.8%<br>135 / 163 | 46.0%<br>75 / 163 | 34.4%<br>56 / 163 | 46.0%<br>75 / 163 | 19.6%<br>32 / 163 | **0.0%**<br>**0 / 163** |
| webhid | 98.8%<br>160 / 162 | 26.5%<br>43 / 162 | 26.5%<br>43 / 162 | 26.5%<br>43 / 162 | 25.9%<br>42 / 162 | **0.0%**<br>**0 / 162** |
| credential-management | 88.8%<br>143 / 161 | 49.1%<br>79 / 161 | 49.7%<br>80 / 161 | 77.0%<br>124 / 161 | 19.9%<br>32 / 161 | **0.0%**<br>**0 / 161** |
| js | 71.9%<br>115 / 160 | 78.8%<br>126 / 160 | 71.2%<br>114 / 160 | 78.1%<br>125 / 160 | 70.6%<br>113 / 160 | **0.0%**<br>**0 / 160** |
| eventsource | 96.2%<br>151 / 157 | 100.0%<br>157 / 157 | 94.9%<br>149 / 157 | 89.8%<br>141 / 157 | 98.1%<br>154 / 157 | **0.0%**<br>**0 / 157** |
| storage-access-api | 85.8%<br>133 / 155 | 80.0%<br>124 / 155 | 79.4%<br>123 / 155 | 6.5%<br>10 / 155 | 5.8%<br>9 / 155 | **0.0%**<br>**0 / 155** |
| accelerometer | 99.3%<br>152 / 153 | 5.2%<br>8 / 153 | 5.2%<br>8 / 153 | 5.2%<br>8 / 153 | 5.2%<br>8 / 153 | **0.0%**<br>**0 / 153** |
| web-based-payment-handler | 75.2%<br>109 / 145 | 35.9%<br>52 / 145 | 36.6%<br>53 / 145 | 35.9%<br>52 / 145 | 26.2%<br>38 / 145 | **0.0%**<br>**0 / 145** |
| orientation-event | 98.6%<br>141 / 143 | 50.3%<br>72 / 143 | 26.6%<br>38 / 143 | 11.2%<br>16 / 143 | 10.5%<br>15 / 143 | **0.0%**<br>**0 / 143** |
| resize-observer | 96.4%<br>134 / 139 | 95.7%<br>133 / 139 | 88.5%<br>123 / 139 | 85.6%<br>119 / 139 | 77.0%<br>107 / 139 | **0.0%**<br>**0 / 139** |
| serial | 99.3%<br>138 / 139 | 95.7%<br>133 / 139 | 30.2%<br>42 / 139 | 30.2%<br>42 / 139 | 30.2%<br>42 / 139 | **0.0%**<br>**0 / 139** |
| geolocation | 94.8%<br>127 / 134 | 79.9%<br>107 / 134 | 70.1%<br>94 / 134 | 82.1%<br>110 / 134 | 20.1%<br>27 / 134 | **0.0%**<br>**0 / 134** |
| mediasession | 95.4%<br>124 / 130 | 70.0%<br>91 / 130 | 81.5%<br>106 / 130 | 91.5%<br>119 / 130 | 59.2%<br>77 / 130 | **0.0%**<br>**0 / 130** |
| soft-navigation-heuristics | 95.3%<br>121 / 127 | 3.9%<br>5 / 127 | 3.9%<br>5 / 127 | 4.7%<br>6 / 127 | 1.6%<br>2 / 127 | **0.0%**<br>**0 / 127** |
| largest-contentful-paint | 91.1%<br>113 / 124 | 87.9%<br>109 / 124 | 83.9%<br>104 / 124 | 82.3%<br>102 / 124 | 5.6%<br>7 / 124 | **0.0%**<br>**0 / 124** |
| layout-instability | 99.2%<br>117 / 118 | 1.7%<br>2 / 118 | 1.7%<br>2 / 118 | 1.7%<br>2 / 118 | 1.7%<br>2 / 118 | **0.0%**<br>**0 / 118** |
| mediacapture-extensions | 27.1%<br>32 / 118 | 5.9%<br>7 / 118 | 53.4%<br>63 / 118 | 3.4%<br>4 / 118 | 0.0%<br>0 / 118 | **0.0%**<br>**0 / 118** |
| presentation-api | 100.0%<br>115 / 115 | 13.9%<br>16 / 115 | 13.9%<br>16 / 115 | 13.9%<br>16 / 115 | 13.9%<br>16 / 115 | **0.0%**<br>**0 / 115** |
| inert | 99.1%<br>112 / 113 | 97.3%<br>110 / 113 | 84.1%<br>95 / 113 | 91.2%<br>103 / 113 | 65.5%<br>74 / 113 | **0.0%**<br>**0 / 113** |
| magnetometer | 49.6%<br>56 / 113 | 5.3%<br>6 / 113 | 5.3%<br>6 / 113 | 5.3%<br>6 / 113 | 5.3%<br>6 / 113 | **0.0%**<br>**0 / 113** |
| webrtc-extensions | 72.6%<br>82 / 113 | 31.9%<br>36 / 113 | 24.8%<br>28 / 113 | 9.7%<br>11 / 113 | 0.0%<br>0 / 113 | **0.0%**<br>**0 / 113** |
| reporting | 83.9%<br>94 / 112 | 77.7%<br>87 / 112 | 67.0%<br>75 / 112 | 42.0%<br>47 / 112 | 51.8%<br>58 / 112 | **0.0%**<br>**0 / 112** |
| orientation-sensor | 100.0%<br>109 / 109 | 5.5%<br>6 / 109 | 5.5%<br>6 / 109 | 5.5%<br>6 / 109 | 5.5%<br>6 / 109 | **0.0%**<br>**0 / 109** |
| picture-in-picture | 95.4%<br>104 / 109 | 98.2%<br>107 / 109 | 58.7%<br>64 / 109 | 95.4%<br>104 / 109 | 23.9%<br>26 / 109 | **0.0%**<br>**0 / 109** |
| console | 100.0%<br>107 / 107 | 95.3%<br>102 / 107 | 95.3%<br>102 / 107 | 95.3%<br>102 / 107 | 87.9%<br>94 / 107 | **35.5%**<br>**38 / 107** |
| content-index | 29.5%<br>31 / 105 | 29.5%<br>31 / 105 | 29.5%<br>31 / 105 | 29.5%<br>31 / 105 | 21.9%<br>23 / 105 | **0.0%**<br>**0 / 105** |
| acid | 100.0%<br>102 / 102 | 99.0%<br>101 / 102 | 100.0%<br>102 / 102 | 99.0%<br>101 / 102 | 86.3%<br>88 / 102 | **0.0%**<br>**0 / 102** |
| beacon | 97.1%<br>99 / 102 | 92.2%<br>94 / 102 | 100.0%<br>102 / 102 | 89.2%<br>91 / 102 | 94.1%<br>96 / 102 | **0.0%**<br>**0 / 102** |
| gpc | 100.0%<br>101 / 101 | 100.0%<br>101 / 101 | 67.3%<br>68 / 101 | 69.3%<br>70 / 101 | 50.5%<br>51 / 101 | **0.0%**<br>**0 / 101** |
| close-watcher | 100.0%<br>100 / 100 | 100.0%<br>100 / 100 | 7.0%<br>7 / 100 | 100.0%<br>100 / 100 | 100.0%<br>100 / 100 | **0.0%**<br>**0 / 100** |
| entries-api | 26.0%<br>26 / 100 | 80.0%<br>80 / 100 | 91.0%<br>91 / 100 | 37.0%<br>37 / 100 | 100.0%<br>100 / 100 | **0.0%**<br>**0 / 100** |
| forced-colors-mode | 35.1%<br>34 / 97 | 30.9%<br>30 / 97 | 35.1%<br>34 / 97 | 29.9%<br>29 / 97 | 18.6%<br>18 / 97 | **0.0%**<br>**0 / 97** |
| mediacapture-insertable-streams | 23.4%<br>22 / 94 | 5.3%<br>5 / 94 | 47.9%<br>45 / 94 | 5.3%<br>5 / 94 | 4.3%<br>4 / 94 | **0.0%**<br>**0 / 94** |
| signed-exchange | 60.6%<br>57 / 94 | 5.3%<br>5 / 94 | 3.2%<br>3 / 94 | 3.2%<br>3 / 94 | 5.3%<br>5 / 94 | **0.0%**<br>**0 / 94** |
| ua-client-hints | 100.0%<br>94 / 94 | 36.2%<br>34 / 94 | 36.2%<br>34 / 94 | 36.2%<br>34 / 94 | 36.2%<br>34 / 94 | **0.0%**<br>**0 / 94** |
| idle-detection | 100.0%<br>93 / 93 | 1.1%<br>1 / 93 | 1.1%<br>1 / 93 | 1.1%<br>1 / 93 | 1.1%<br>1 / 93 | **0.0%**<br>**0 / 93** |
| gamepad | 91.3%<br>84 / 92 | 89.1%<br>82 / 92 | 91.3%<br>84 / 92 | 93.5%<br>86 / 92 | 93.5%<br>86 / 92 | **0.0%**<br>**0 / 92** |
| webmidi | 97.8%<br>87 / 89 | 98.9%<br>88 / 89 | 13.5%<br>12 / 89 | 13.5%<br>12 / 89 | 13.5%<br>12 / 89 | **0.0%**<br>**0 / 89** |
| animation-worklet | 20.5%<br>18 / 88 | 20.5%<br>18 / 88 | 20.5%<br>18 / 88 | 20.5%<br>18 / 88 | 20.5%<br>18 / 88 | **0.0%**<br>**0 / 88** |
| secure-contexts | 83.7%<br>72 / 86 | 95.3%<br>82 / 86 | 82.6%<br>71 / 86 | 100.0%<br>86 / 86 | 93.0%<br>80 / 86 | **0.0%**<br>**0 / 86** |
| web-bundle | 46.5%<br>40 / 86 | 1.2%<br>1 / 86 | 1.2%<br>1 / 86 | 1.2%<br>1 / 86 | 1.2%<br>1 / 86 | **0.0%**<br>**0 / 86** |
| html-ruby-extensions | 31.0%<br>26 / 84 | 100.0%<br>84 / 84 | 31.0%<br>26 / 84 | 4.8%<br>4 / 84 | 4.8%<br>4 / 84 | **0.0%**<br>**0 / 84** |
| netinfo | 88.1%<br>74 / 84 | 40.5%<br>34 / 84 | 40.5%<br>34 / 84 | 40.5%<br>34 / 84 | 40.5%<br>34 / 84 | **0.0%**<br>**0 / 84** |
| longtask-timing | 86.2%<br>69 / 80 | 1.2%<br>1 / 80 | 1.2%<br>1 / 80 | 1.2%<br>1 / 80 | 1.2%<br>1 / 80 | **0.0%**<br>**0 / 80** |
| paint-timing | 92.2%<br>71 / 77 | 74.0%<br>57 / 77 | 58.4%<br>45 / 77 | 93.5%<br>72 / 77 | 89.6%<br>69 / 77 | **0.0%**<br>**0 / 77** |
| encoding-detection | 81.3%<br>61 / 75 | 100.0%<br>75 / 75 | 33.3%<br>25 / 75 | 66.7%<br>50 / 75 | 96.0%<br>72 / 75 | **0.0%**<br>**0 / 75** |
| device-bound-session-credentials | 81.1%<br>60 / 74 | 2.7%<br>2 / 74 | 2.7%<br>2 / 74 | 2.7%<br>2 / 74 | 2.7%<br>2 / 74 | **0.0%**<br>**0 / 74** |
| screen-wake-lock | 90.5%<br>67 / 74 | 83.8%<br>62 / 74 | 52.7%<br>39 / 74 | 18.9%<br>14 / 74 | 20.3%<br>15 / 74 | **0.0%**<br>**0 / 74** |
| pointerlock | 91.7%<br>66 / 72 | 90.3%<br>65 / 72 | 86.1%<br>62 / 72 | 93.1%<br>67 / 72 | 45.8%<br>33 / 72 | **0.0%**<br>**0 / 72** |
| secure-payment-confirmation | 95.8%<br>68 / 71 | 9.9%<br>7 / 71 | 14.1%<br>10 / 71 | 7.0%<br>5 / 71 | 4.2%<br>3 / 71 | **0.0%**<br>**0 / 71** |
| jpegxl | 98.6%<br>69 / 70 | 98.6%<br>69 / 70 | 54.3%<br>38 / 70 | 75.7%<br>53 / 70 | 4.3%<br>3 / 70 | **0.0%**<br>**0 / 70** |
| mediacapture-fromelement | 84.1%<br>58 / 69 | 79.7%<br>55 / 69 | 58.0%<br>40 / 69 | 56.5%<br>39 / 69 | 34.8%<br>24 / 69 | **0.0%**<br>**0 / 69** |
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
| focus | 96.6%<br>57 / 59 | 93.2%<br>55 / 59 | 62.7%<br>37 / 59 | 55.9%<br>33 / 59 | 50.8%<br>30 / 59 | **0.0%**<br>**0 / 59** |
| requestidlecallback | 96.6%<br>57 / 59 | 98.3%<br>58 / 59 | 16.9%<br>10 / 59 | 93.2%<br>55 / 59 | 16.9%<br>10 / 59 | **0.0%**<br>**0 / 59** |
| loading | 96.5%<br>55 / 57 | 89.5%<br>51 / 57 | 47.4%<br>27 / 57 | 36.8%<br>21 / 57 | 35.1%<br>20 / 57 | **0.0%**<br>**0 / 57** |
| element-timing | 89.3%<br>50 / 56 | 5.4%<br>3 / 56 | 5.4%<br>3 / 56 | 5.4%<br>3 / 56 | 5.4%<br>3 / 56 | **0.0%**<br>**0 / 56** |
| gyroscope | 98.2%<br>54 / 55 | 7.3%<br>4 / 55 | 7.3%<br>4 / 55 | 7.3%<br>4 / 55 | 7.3%<br>4 / 55 | **0.0%**<br>**0 / 55** |
| container-timing | 0.0%<br>0 / 54 | 0.0%<br>0 / 54 | 0.0%<br>0 / 54 | 0.0%<br>0 / 54 | 0.0%<br>0 / 54 | **0.0%**<br>**0 / 54** |
| svg-aam | 90.7%<br>49 / 54 | 90.7%<br>49 / 54 | 88.9%<br>48 / 54 | 88.9%<br>48 / 54 | 29.6%<br>16 / 54 | **0.0%**<br>**0 / 54** |
| web-extensions | 100.0%<br>53 / 53 | 86.8%<br>46 / 53 | 41.5%<br>22 / 53 | 0.0%<br>0 / 53 | 0.0%<br>0 / 53 | **0.0%**<br>**0 / 53** |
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
| document-picture-in-picture | 100.0%<br>40 / 40 | 97.5%<br>39 / 40 | 2.5%<br>1 / 40 | 2.5%<br>1 / 40 | 2.5%<br>1 / 40 | **0.0%**<br>**0 / 40** |
| dpub-aam | 100.0%<br>39 / 39 | 100.0%<br>39 / 39 | 0.0%<br>0 / 39 | 0.0%<br>0 / 39 | 0.0%<br>0 / 39 | **0.0%**<br>**0 / 39** |
| old-tests | 97.4%<br>38 / 39 | 97.4%<br>38 / 39 | 48.7%<br>19 / 39 | 89.7%<br>35 / 39 | 87.2%<br>34 / 39 | **0.0%**<br>**0 / 39** |
| font-access | 81.6%<br>31 / 38 | 13.2%<br>5 / 38 | 13.2%<br>5 / 38 | 13.2%<br>5 / 38 | 5.3%<br>2 / 38 | **0.0%**<br>**0 / 38** |
| keyboard-lock | 94.7%<br>36 / 38 | 36.8%<br>14 / 38 | 36.8%<br>14 / 38 | 36.8%<br>14 / 38 | 36.8%<br>14 / 38 | **0.0%**<br>**0 / 38** |
| video-rvfc | 100.0%<br>37 / 37 | 83.8%<br>31 / 37 | 83.8%<br>31 / 37 | 81.1%<br>30 / 37 | 32.4%<br>12 / 37 | **0.0%**<br>**0 / 37** |
| visual-viewport | 97.3%<br>36 / 37 | 94.6%<br>35 / 37 | 94.6%<br>35 / 37 | 89.2%<br>33 / 37 | 0.0%<br>0 / 37 | **0.0%**<br>**0 / 37** |
| background-sync | 100.0%<br>35 / 35 | 48.6%<br>17 / 35 | 48.6%<br>17 / 35 | 48.6%<br>17 / 35 | 45.7%<br>16 / 35 | **0.0%**<br>**0 / 35** |
| device-posture | 100.0%<br>31 / 31 | 45.2%<br>14 / 31 | 45.2%<br>14 / 31 | 45.2%<br>14 / 31 | 45.2%<br>14 / 31 | **0.0%**<br>**0 / 31** |
| webrtc-ice | 0.0%<br>0 / 31 | 0.0%<br>0 / 31 | 0.0%<br>0 / 31 | 0.0%<br>0 / 31 | 0.0%<br>0 / 31 | **0.0%**<br>**0 / 31** |
| media-playback-quality | 100.0%<br>30 / 30 | 93.3%<br>28 / 30 | 100.0%<br>30 / 30 | 100.0%<br>30 / 30 | 36.7%<br>11 / 30 | **0.0%**<br>**0 / 30** |
| input-device-capabilities | 78.6%<br>22 / 28 | 32.1%<br>9 / 28 | 32.1%<br>9 / 28 | 32.1%<br>9 / 28 | 32.1%<br>9 / 28 | **0.0%**<br>**0 / 28** |
| keyboard-map | 92.6%<br>25 / 27 | 14.8%<br>4 / 27 | 14.8%<br>4 / 27 | 14.8%<br>4 / 27 | 14.8%<br>4 / 27 | **0.0%**<br>**0 / 27** |
| captured-mouse-events | 34.6%<br>9 / 26 | 7.7%<br>2 / 26 | 7.7%<br>2 / 26 | 7.7%<br>2 / 26 | 7.7%<br>2 / 26 | **0.0%**<br>**0 / 26** |
| density-size-correction | 65.4%<br>17 / 26 | 84.6%<br>22 / 26 | 80.8%<br>21 / 26 | 15.4%<br>4 / 26 | 26.9%<br>7 / 26 | **0.0%**<br>**0 / 26** |
| vibration | 100.0%<br>26 / 26 | 50.0%<br>13 / 26 | 50.0%<br>13 / 26 | 50.0%<br>13 / 26 | 50.0%<br>13 / 26 | **0.0%**<br>**0 / 26** |
| page-lifecycle | 83.3%<br>20 / 24 | 58.3%<br>14 / 24 | 58.3%<br>14 / 24 | 58.3%<br>14 / 24 | 58.3%<br>14 / 24 | **0.0%**<br>**0 / 24** |
| mst-content-hint | 100.0%<br>23 / 23 | 56.5%<br>13 / 23 | 91.3%<br>21 / 23 | 43.5%<br>10 / 23 | 26.1%<br>6 / 23 | **0.0%**<br>**0 / 23** |
| window-management | 26.1%<br>6 / 23 | 0.0%<br>0 / 23 | 0.0%<br>0 / 23 | 0.0%<br>0 / 23 | 0.0%<br>0 / 23 | **0.0%**<br>**0 / 23** |
| autoplay-policy-detection | 63.6%<br>14 / 22 | 100.0%<br>22 / 22 | 63.6%<br>14 / 22 | 63.6%<br>14 / 22 | 63.6%<br>14 / 22 | **0.0%**<br>**0 / 22** |
| html-media-capture | 63.6%<br>14 / 22 | 63.6%<br>14 / 22 | 63.6%<br>14 / 22 | 63.6%<br>14 / 22 | 63.6%<br>14 / 22 | **0.0%**<br>**0 / 22** |
| ecmascript | 100.0%<br>21 / 21 | 100.0%<br>21 / 21 | 100.0%<br>21 / 21 | 100.0%<br>21 / 21 | 100.0%<br>21 / 21 | **0.0%**<br>**0 / 21** |
| imagebitmap-renderingcontext | 100.0%<br>20 / 20 | 100.0%<br>20 / 20 | 100.0%<br>20 / 20 | 50.0%<br>10 / 20 | 100.0%<br>20 / 20 | **0.0%**<br>**0 / 20** |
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

Runs: Chrome 159.0.8154.59, Firefox 162.0, Safari 27.2 (22625.2.8.11.9), Ladybird 1.0-1c210562549 and Servo
0.9.0-7e190feb6 on wpt `9145fa2d`, 11 December 2026
([wpt.fyi](https://wpt.fyi/results/?run_id=5969252235083776&run_id=6501703894171648&run_id=4919831938465792&run_id=5434805362360320&run_id=5167335904903168));
light v0.2.7 on wpt `d6179d36`, 30 November 2026, its `css` row from all of `css`, 13 December 2026.

Scored as [Blitz](https://blitz.is/wpt) is: a row's total is the whole suite's subtests there (the most any of these
runs counts, a test without subtests counting as one), so what light does not run counts as failed; light's runs cover
385,616 of the 1,163,432 subtests of the Total. The Total leaves out `encoding`, as Blitz's page does: its 1,152,444
subtests, most of them one a character of the Japanese, Korean and Chinese legacy encodings, are as many as all the
other areas together.
<!-- end of wpt table -->

## Go further

- [Reference](docs/reference.md): the address field, shortcuts, settings, what light tells a site, frames,
  downloads, WebDriver, web-platform-tests, under the hood.
- [The model on this device](docs/model.md): what it does, what it downloads, how it is kept apart.
- [Building, testing and releasing](docs/development.md).

## Licence

Code under [MIT](LICENSE). The pages in the screenshots belong to their authors. V8, wgpu-native, llama.cpp and
the models have their own licences; the archives carry those of what they ship.
