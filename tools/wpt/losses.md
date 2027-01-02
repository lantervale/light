# Known losses

Web platform tests that passed in light once and fail now, looked into and left so. A comparison of two lights finds
them again: read this before you do. Each row says why, and what would have it looked at anew.

A page that is repaired leaves this list. A new one enters it once its cause is known and the CTO has accepted it.

## Chrome passes these

| Page | Since | Why it stays | Look again when |
|---|---|---|---|
| `css/css-cascade/all-prop-initial-color.html` | lantervale/ember#1840 | No fault of the page's: readers see it right. `light drive` asks for text at its exact coverage on `html`, `all: initial` now rightly takes that off the element, and the reference keeps it, so one is a little heavier. A rule on every element would win it, in the mode the bench times pages in too | more pages with `all: initial` fall the same way: then the setting itself is to change |
| `css/css-borders/border-shape/border-shape-replaced-hit-test.html` | light 3a0f7a6 | It passed by luck: light told a page of no `pointerdown`, so the page heard no hit, whatever was hit. ember computes `border-shape` and neither draws nor hits by it. Of the 73 pages that name it, 29 passed on 27 December. Few sites use it | ember draws `border-shape` |
| `css/css-content/quotes-024.html` | lantervale/ember#1780 | The Mac's Thai font swaps its vowel and tone marks by Apple's `morx` table, which ember does not read: one letter is a quarter of a pixel away | lantervale/ember#1876 is done |
| `css/css-multicol/multicol-span-all-dynamic-add-008.html` | lantervale/ember#1780 | 2 pixels, by one level of 255. The cause is not found | it is more than that |
| `css/css-ruby/root-block-ruby.xhtml` | lantervale/light#574 | It passed by luck: light drew neither the page nor its reference, as a text straight under the `html` of an XHTML page was lost. Both are shown now, and `display: block ruby` is drawn as `block`, which ember has not learnt | ember knows `block ruby` |
| `css/css-ruby/ruby-text-combine-upright-001a.html`, `-001b.html` | lantervale/ember#1919 | The page itself is drawn as before. Its reference is not: over a horizontal box in a vertical ruby, the annotation now stands about 15 pixels too near, on the box. A plain vertical ruby is where it was | row 18 of lantervale/ember#1766 is done |
| `html/semantics/scripting-1/the-template-element/template-for/template-for-script-eval.html` | lantervale/light#589 | It passed by a fault: light ran the scripts inside every `<template>` as a page loaded, which no browser does. They stay asleep now. Chrome 159 passes it by `<template for>`, which puts a template's content at a `<?start name>` in the page, and light has not | light does `<template for>` |
| `css/css-animations/event-dispatch.tentative.html` | lantervale/light#720 | From OK to ERROR, with every check as before. `getAnimations()` gives the page an empty list, as it always did, so it leaves a rejected promise behind, and light now tells a page of those. Chrome 159, made to give an empty list too, ends in the same error (1 January 2027) | `getAnimations()` lists those of `@keyframes` (lantervale/light#731) |
| `css/css-transitions/animations/color-transition-premultiplied.html` | lantervale/light#720 | From OK to ERROR, its one check as before. A computed colour half clear reads back as `0.502` where the page wants `0.5`, in a promise that nobody handles, and light now tells a page of those | a computed colour in motion gives its alpha as it is, not in 255 steps |
| `css/css-animations/animationevent-interface.html` | lantervale/light#745 | One check, which passed by luck: it reads an animation of `@keyframes` from `getAnimations()`, which has none yet, and compared `undefined` with `undefined`. The event now says `null`, as Chrome's without one | `getAnimations()` lists those of `@keyframes` (lantervale/light#731) |
| `css/selectors/media/`: `media-loading-state-timing.sub.html`, `media-loading-state.sub.html`, `media-playback-state-timing.html`, `media-playback-state.html`, `media-playing-paused-style-invalidation.html`, `sound-state.html`; `css/selectors/invalidation/`: `media-loading-pseudo-classes-in-has.sub.html`, `media-pseudo-classes-in-has.html` | lantervale/light#705, and `sound-state.html` since a script may ask for `:muted` | From OK to ERROR or TIMEOUT, and no check is lost. Each asks first whether `:playing` and its like are known. They are since then, so the page goes on and waits for a video that light does not play | light plays video |
| `css/css-transforms/animation/transform-non-invertible-no-transition.html` | lantervale/light#745 | It passed by luck: ember begins a transition to a matrix with no inverse, as it did before, and `getAnimations()` lists it now, where the page wants none | lantervale/ember#2289 is done |

## The standard has moved, and Chrome has not

Chrome fails these by its behaviour, not by its fonts, and light does as Chrome does. They are won the day that Chrome
turns.

| Page | Since | What Chrome does | Look again when |
|---|---|---|---|
| `html/semantics/popovers/popover-light-dismiss-command-edge-cases.html`, 5 of its 11 checks | lantervale/ember#2137 | A press on a button whose `commandfor` names an open popover leaves it open, whatever the command (`show-modal`, `request-close`, one of the page's own), and in a form too unless its type says `submit`. The test wants it closed, by whatwg/html#12184. Asked of Chrome 158 and 159, 30 December 2026 | Chrome closes it: then `popoverNamedBy` in ember and `popoverNamedOn` in light turn together |
| `xhr/abort-after-send.any.html` | lantervale/light#724 | A request with no body tells its `upload` of an abort as well, when the page is of the same origin. The test wants nothing there, as the standard says. Chrome 159 fails it, 1 January 2027: `expected "abort(0,0,false)" but got "upload.abort(0,0,false)"`. light fails with the same words | Chrome tells nothing: then `told` in `send` (`50-net.js`) turns |
| `xhr/open-during-abort-processing.htm` | lantervale/light#724 | The same, for a request aborted as it starts, before its body is looked at. Chrome 159 fails it, 1 January 2027: `lengths differ`, for the two it has beside the seven expected, `upload.onabort 1` and `upload.onloadend 1`. light fails with the same words | the same |
| `css/css-transitions/display-none-transition-finished.html` | lantervale/light#745 | It runs out of time in Chrome 159 too, which cancels a `display` transition at its end, where the page wants it finished. In light it waits for the `opacity` transition of the element so hidden, which ember runs on (lantervale/ember#2248). Before, its checks failed at once, as `getAnimations()` listed nothing | Chrome passes it, or lantervale/ember#2248 is done |

## Chrome fails these too, so they cannot be won

Chrome 158 on a Mac, in the Mac's own fonts, draws the page and its reference differently as well (css-values and
engine-render, 28 December 2026). wpt.fyi runs Chrome on Linux, with other fonts, and passes most of them: its answer
does not settle a page of text.

**That Chrome fails a page does not say that light draws it right.** So light's own difference stands beside Chrome's:
a row where light is off by far more is to be looked at. light's figures are of 28 December 2026, on ember
cc42d7b9, and all but the first were the same on f020bc75. They are taken again when the pin moves.

The two in bold were as Chrome's on ember d8afbd35 (66 pixels, by 64), and grew since. Both reset their text by
`all: initial`, and grew for the reason of `all-prop-initial-color` above: in a light built with the exact text on every
element, both are 66 pixels off again, by 64, and `all-prop-initial-color` passes.

`inherited-animation-opacity` passed by luck: the child did not inherit its parent's moving opacity, and now does, as
it should. Since lantervale/ember#1977 it blends with the page too, and is 3 pixels off, by one level.

The two pages of `content-visibility` with an `svg` passed by luck: one svg could not use what another held, so nothing was
drawn. Since lantervale/light#558 it can, and light draws the gradient and the word `FAIL` as Chrome does (Chrome by
engine-render, light on ember dfabb52b, 29 December 2026).

`text-overflow-027` was won against Chrome: the page wants `123456 FE…`, and Chrome draws `123456 F…`. light draws it
as Chrome does since lantervale/ember#1935 (both looked at, 28 December 2026).

The two pages of `word-break` in Thai were won against Chrome, as light knew no words of Thai. Asked for the lines of
both pages' texts, Chrome 159 and light on ember de4d5482 give the same: Chrome breaks between the words under
`keep-all` too, and knows no `word-break: manual` (30 December 2026).

`word-break-break-all-004` cuts an Arabic word before its last letter. The page wants the letter before the cut, ي, still
joined to what follows, and Chrome 159 draws the form that ends a word, as light does since ember reads more of the
Mac's Arabic fonts. Both fail at that letter alone (31 December 2026).

`parse-class-prefix` lost its check of `:is(.foo-*)`: `CSS.supports()` says no to it, as Chrome 159 does, which does not
know `.foo-*`.

A box with `will-change: transform` stands on a whole pixel, in Chrome and since lantervale/ember#2263 in ember. The box of
`backface-visibility-hidden-animated-002.html` has it and its reference has not, so the letters in it are drawn apart.

| Page | Since | Chrome: pixels, by at most | light: pixels, by at most |
|---|---|---:|---:|
| `css/css-transforms/backface-visibility-hidden-animated-002.html` | lantervale/ember#2263 | 69, by 77 (Chrome 159) | 69, by 64 |
| `css/css-animations/inherited-animation-opacity.html` | lantervale/ember#1925 | not counted: fails on wpt.fyi | 3, by 1 |
| `css/css-align/self-alignment/block-justify-self.html` | lantervale/ember#1780 | 11, by 38 | 1, by 21 |
| `css/css-contain/contain-layout-018.html` | lantervale/ember#1793 | 2, by 13 | 1, by 2 |
| `css/css-contain/contain-paint-025.html` | lantervale/ember#1793 | 2, by 13 | 1, by 2 |
| `css/css-contain/content-visibility/content-visibility-svg-forced-layout.html` | lantervale/light#558 | 2,711, by 255 | 207, by 255 |
| `css/css-contain/content-visibility/content-visibility-svg-gradient.html` | lantervale/light#558 | 10,000, by 255 | 10,000, by 255 |
| `css/css-contain/content-visibility/content-visibility-with-popover-top-layer-005.html` | lantervale/ember#1793 | 275, by 146 | 2, by 20 |
| `css/css-contain/content-visibility/content-visibility-with-top-layer-005.html` | lantervale/ember#1820 | 275, by 146 | 2, by 20 |
| `css/css-display/display-contents-before-after-001.html` | lantervale/ember#1780 | 68, by 79 | 66, by 64 |
| `css/css-display/display-contents-details.html` | lantervale/ember#1780 | 68, by 79 | **193, by 64** |
| `css/css-display/display-contents-fieldset.html` | lantervale/ember#1780 | 68, by 79 | **200, by 103** |
| `css/css-display/display-contents-td-001.html` | lantervale/ember#1780 | 68, by 79 | 66, by 64 |
| `css/css-fonts/font-face-unicode-range-nbsp.html` | lantervale/ember#1780 | 59, by 67 | 71, by 64 |
| `css/css-grid/grid-flex-spanning-items-001.html` | lantervale/ember#1987 | not counted: fails, and light draws it as Chrome does | 5,900, by 255 |
| `css/css-lists/content-property/marker-text-matches-lower-greek.html` | lantervale/ember#1780 | 28, by 62 | 36, by 64 |
| `css/css-overflow/text-overflow-027.html` | lantervale/ember#1935 | not counted: draws `123456 F…` | 67, by 255 |
| `css/css-pseudo/active-selection-016.html` | lantervale/ember#1793 | 169, by 88 | 181, by 65 |
| `css/css-pseudo/first-letter-before-dynamic-punctuation.html` | lantervale/ember#1793 | 79, by 76 | 81, by 64 |
| `css/css-pseudo/first-line-insert-text-node-dynamic.html` | lantervale/ember#1780 | 38, by 81 | 49, by 64 |
| `css/css-ruby/ruby-bidi-003.html` | lantervale/ember#1919 | not counted: fails, its reference's line is taller | 3,650, by 255 |
| `css/css-ruby/ruby-intra-level-whitespace-003.html` | between ember d8afbd35 and 0669974e | 1,670, by 255 | 715, by 255 |
| `css/css-ruby/ruby-justification-002.html` | between ember d8afbd35 and 0669974e | 471, by 255 | 496, by 255 |
| `css/css-text/text-spacing-trim/text-spacing-trim-fallback-002.html?class=chws,htb` | lantervale/ember#1780 | 374, by 71 | 390, by 64 |
| `css/css-text/text-spacing-trim/text-spacing-trim-fallback-002.html?class=halt,htb` | lantervale/ember#1780 | 374, by 71 | 390, by 64 |
| `css/css-text/word-break/word-break-break-all-004.html` | between ember 2de3944f and 1004cdb7 | 350, by 255 | 310, by 255 |
| `css/css-text/word-break/word-break-keep-all-003.html` | lantervale/light#696 | not counted: 10 lines, as light, where the page wants 7 | 14,494, by 255 |
| `css/css-text/word-break/word-break-manual-001.html` | lantervale/light#696 | not counted: 3 lines, as light, where the page wants 1 | 17,353, by 255 |
| `css/css-writing-modes/bidi-plaintext-001.html` | lantervale/ember#1780 | 115, by 73 | 121, by 64 |
| `css/css-writing-modes/bidi-plaintext-002.html` | lantervale/ember#1780 | 67, by 69 | 76, by 63 |
| `css/selectors/parsing/parse-class-prefix.tentative.html`, `:is(.foo-*)` | lantervale/light#696 | no picture: says no, as light | no picture |
| `css/CSS2/bidi-text/unicode-bidi-002.xht` | lantervale/ember#1780 | 57, by 73 | 56, by 64 |
| `css/CSS2/box-display/display-007.xht` | lantervale/ember#1780 | 70, by 66 | 78, by 64 |
| `css/CSS2/colors/color-applies-to-001.xht` | lantervale/ember#1793 | 316, by 73 | 300, by 64 |
| `css/CSS2/colors/color-applies-to-002.xht` | lantervale/ember#1793 | 316, by 73 | 300, by 64 |
| `css/CSS2/colors/color-applies-to-003.xht` | lantervale/ember#1793 | 316, by 73 | 300, by 64 |
| `css/CSS2/colors/color-applies-to-004.xht` | lantervale/ember#1793 | 316, by 73 | 300, by 64 |
| `css/CSS2/colors/color-applies-to-005.xht` | lantervale/ember#1793 | 316, by 67 | 308, by 64 |
| `css/CSS2/colors/color-applies-to-006.xht` | lantervale/ember#1793 | 316, by 67 | 308, by 64 |
| `css/CSS2/colors/color-applies-to-013.xht` | lantervale/ember#1793 | 316, by 73 | 300, by 64 |
| `css/CSS2/colors/color-applies-to-014.xht` | lantervale/ember#1793 | 316, by 73 | 300, by 64 |
| `css/CSS2/colors/color-applies-to-015.xht` | lantervale/ember#1793 | 316, by 73 | 300, by 64 |
| `css/CSS2/positioning/position-relative-030.xht` | lantervale/ember#1793 | 28, by 62 | 36, by 64 |
| `css/CSS2/syntax/escapes-000.xht` | lantervale/ember#1780 | 186, by 77 | 200, by 64 |
| `css/CSS2/tables/table-anonymous-objects-155.xht` | lantervale/ember#1780 | 167, by 54 | 173, by 60 |
| `css/CSS2/tables/table-anonymous-objects-156.xht` | lantervale/ember#1780 | 179, by 73 | 189, by 65 |
| `css/CSS2/text/text-transform-bicameral-010.xht` | between ember d8afbd35 and 0669974e | 65, by 67 | 72, by 64 |
