# Known losses

Web platform tests that passed in light once and fail now, looked into and left so. A comparison of two lights finds
them again: read this before you do. Each row says why, and what would have it looked at anew.

A page that is repaired leaves this list. A new one enters it once its cause is known and the CTO has accepted it.

## Chrome passes these

| Page | Since | Why it stays | Look again when |
|---|---|---|---|
| `css/css-cascade/all-prop-initial-color.html` | lantervale/ember#1840 | No fault of the page's: readers see it right. `light drive` asks for text at its exact coverage on `html`, `all: initial` now rightly takes that off the element, and the reference keeps it, so one is a little heavier. A rule on every element would win it, in the mode the bench times pages in too | more pages with `all: initial` fall the same way: then the setting itself is to change |
| `css/css-content/quotes-024.html` | lantervale/ember#1780 | The Mac's Thai font swaps its vowel and tone marks by Apple's `morx` table, which ember does not read: one letter is a quarter of a pixel away | lantervale/ember#1876 is done |
| `css/css-multicol/multicol-span-all-dynamic-add-008.html` | lantervale/ember#1780 | 2 pixels, by one level of 255. The cause is not found | it is more than that |

## Chrome fails these too, so they are no losses

Chrome 158 on a Mac, in the Mac's own fonts, draws the page and its reference differently as well (css-values,
28 December 2026, on lantervale/light#530). wpt.fyi runs Chrome on Linux, with other fonts, and passes most of them:
its answer does not settle a page of text.

| Page | Since | Pixels that differ in Chrome | By at most |
|---|---|---:|---:|
| `css/css-align/self-alignment/block-justify-self.html` | lantervale/ember#1780 | 11 | 38 |
| `css/css-contain/contain-layout-018.html` | lantervale/ember#1793 | 2 | 13 |
| `css/css-contain/contain-paint-025.html` | lantervale/ember#1793 | 2 | 13 |
| `css/css-contain/content-visibility/content-visibility-with-popover-top-layer-005.html` | lantervale/ember#1793 | 275 | 146 |
| `css/css-display/display-contents-before-after-001.html` | lantervale/ember#1780 | 68 | 79 |
| `css/css-display/display-contents-details.html` | lantervale/ember#1780 | 68 | 79 |
| `css/css-display/display-contents-fieldset.html` | lantervale/ember#1780 | 68 | 79 |
| `css/css-display/display-contents-td-001.html` | lantervale/ember#1780 | 68 | 79 |
| `css/css-fonts/font-face-unicode-range-nbsp.html` | lantervale/ember#1780 | 59 | 67 |
| `css/css-lists/content-property/marker-text-matches-lower-greek.html` | lantervale/ember#1780 | 28 | 62 |
| `css/css-pseudo/active-selection-016.html` | lantervale/ember#1793 | 169 | 88 |
| `css/css-pseudo/first-letter-before-dynamic-punctuation.html` | lantervale/ember#1793 | 79 | 76 |
| `css/css-pseudo/first-line-insert-text-node-dynamic.html` | lantervale/ember#1780 | 38 | 81 |
| `css/css-text/text-spacing-trim/text-spacing-trim-fallback-002.html?class=chws,htb` | lantervale/ember#1780 | 374 | 71 |
| `css/css-text/text-spacing-trim/text-spacing-trim-fallback-002.html?class=halt,htb` | lantervale/ember#1780 | 374 | 71 |
| `css/css-writing-modes/bidi-plaintext-001.html` | lantervale/ember#1780 | 115 | 73 |
| `css/css-writing-modes/bidi-plaintext-002.html` | lantervale/ember#1780 | 67 | 69 |
| `css/CSS2/bidi-text/unicode-bidi-002.xht` | lantervale/ember#1780 | 57 | 73 |
| `css/CSS2/box-display/display-007.xht` | lantervale/ember#1780 | 70 | 66 |
| `css/CSS2/colors/color-applies-to-001.xht` | lantervale/ember#1793 | 316 | 73 |
| `css/CSS2/colors/color-applies-to-002.xht` | lantervale/ember#1793 | 316 | 73 |
| `css/CSS2/colors/color-applies-to-003.xht` | lantervale/ember#1793 | 316 | 73 |
| `css/CSS2/colors/color-applies-to-004.xht` | lantervale/ember#1793 | 316 | 73 |
| `css/CSS2/colors/color-applies-to-005.xht` | lantervale/ember#1793 | 316 | 67 |
| `css/CSS2/colors/color-applies-to-006.xht` | lantervale/ember#1793 | 316 | 67 |
| `css/CSS2/colors/color-applies-to-013.xht` | lantervale/ember#1793 | 316 | 73 |
| `css/CSS2/colors/color-applies-to-014.xht` | lantervale/ember#1793 | 316 | 73 |
| `css/CSS2/colors/color-applies-to-015.xht` | lantervale/ember#1793 | 316 | 73 |
| `css/CSS2/positioning/position-relative-030.xht` | lantervale/ember#1793 | 28 | 62 |
| `css/CSS2/syntax/escapes-000.xht` | lantervale/ember#1780 | 186 | 77 |
| `css/CSS2/tables/table-anonymous-objects-155.xht` | lantervale/ember#1780 | 167 | 54 |
| `css/CSS2/tables/table-anonymous-objects-156.xht` | lantervale/ember#1780 | 179 | 73 |
| `css/css-contain/content-visibility/content-visibility-with-top-layer-005.html` | lantervale/ember#1820 | 275 | 146 |
