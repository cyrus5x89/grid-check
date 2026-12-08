# Grid Check Rules (UI Alignment QA)

Apply these non-negotiable UI grid rules whenever generating, editing, or reviewing frontend, app, SVG, or banner code:

1. **8px/8pt Base + 4px/4pt Sub-grid**: Margins, padding, and container sizes are multiples of `8` (`8, 16, 24, 32, 48`); icon-text gaps and micro-spacing use `4` (`4, 8, 12`). Never use arbitrary odd numbers (`3, 5, 7, 13, 15...`; `0` and `1–2px` borders excepted).
2. **Icon Box = Text `line-height`**: Size every icon container to the paired text's `line-height` (`12/16 -> 16`, `14/20 -> 20`, `16/24 -> 24`, `20/28 -> 28`, `24/32 -> 32`), never to `font-size`. Add `shrink-0` / fixed frame.
3. **Flex/Row Centering Only**: Wrap every icon + text pair in `display: inline-flex; align-items: center;` (or platform equivalent: `HStack(alignment: .center)`, `Row(crossAxisAlignment: CrossAxisAlignment.center)`, `Alignment.CenterVertically`, `flexDirection: 'row', alignItems: 'center'`). Never use `position: absolute`, `.offset()`, or magic 1–2px nudges to align icon and text.
4. **Layout Grid**: 12 columns (gutter `24`) on desktop/tablet; 4 columns (gutter `16`) on mobile; safe-zone padding `>= 16–24` on banners/SVGs.
5. **Verify Before Done**: Run `grid_check.py lint` on changed UI files (and `dom_audit.js` or `grid_check.py overlay` for visual screenshot QA).
