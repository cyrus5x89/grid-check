---
trigger: model_decision
description: "UI alignment, 8px/4px grid, icon=line-height, and anti-AI-slop color QA rules. Load whenever building, editing, or reviewing frontend web/app UI, CSS, Tailwind, SVG, or banners."
---

# Grid Check Rules (UI Alignment & Anti-AI-Slop QA)

Apply these non-negotiable UI grid and color rules whenever generating, editing, or reviewing frontend, app, SVG, or banner code:

1. **8px/8pt Base + 4px/4pt Sub-grid**: Margins, padding, and container sizes are multiples of `8` (`8, 16, 24, 32, 48`); icon-text gaps and micro-spacing use `4` (`4, 8, 12`). Never use arbitrary odd numbers (`3, 5, 7, 13, 15...`; `0` and `1–2px` borders excepted).
2. **Icon Box = Text `line-height`**: Size every icon container to the paired text's `line-height` (`12/16 -> 16`, `14/20 -> 20`, `16/24 -> 24`, `20/28 -> 28`, `24/32 -> 32`), never to `font-size`. Add `shrink-0` / fixed frame.
3. **Flex/Row Centering Only**: Wrap every icon + text pair in `display: inline-flex; align-items: center;` (or platform equivalent: `HStack(alignment: .center)`, `Row(crossAxisAlignment: CrossAxisAlignment.center)`, `Alignment.CenterVertically`, `flexDirection: 'row', alignItems: 'center'`). Never use `position: absolute`, `.offset()`, or magic 1–2px nudges to align icon and text.
4. **Layout Grid**: 12 columns (gutter `24`) on desktop/tablet; 4 columns (gutter `16`) on mobile; safe-zone padding `>= 16–24` on banners/SVGs.
5. **No AI-Slop Color Palettes (Basic Technical Tones Only)**: Unless an explicit brand guide mandates them, **NEVER** use:
   - **Purple-to-blue / default purple gradients** (`from-purple-*`, `to-indigo-*`, `#8B5CF6`, `#A855F7`, `#6366F1` default AI landing-page palette).
   - **Bright glowing cyan/teal on dark backgrounds** (`#00FFFF`, `#06B6D4`, `#22D3EE`, `#38BDF8`, `#2DD4BF` "futuristic AI" neon-on-dark look).
   - **Candy 3D pastel palettes** (cotton-candy pink/mint/lavender/peach 3D illustration or hero clichés).
   - **Glossy plastic sheen or harsh artificial glow** (fake ambient radial glow blobs, over-saturated specular highlights, muddy neon glassmorphism).
   - **Default instead**: Use restrained, basic technical neutrals — crisp light (`#FAFAFA`/`#FFFFFF` canvas, `#111111`/`#18181B` ink, `#E4E4E7` borders) or matte dark (`#111111`/`#18181B` canvas, `#F4F4F5` ink, `#27272A` borders) with functional muted accents only (crimson for errors, forest green for pass, classic blueprint blue/ochre sparingly).
6. **Verify Before Done**: Run `grid-check lint` (or `scripts/grid-check lint`) on changed UI files (and `dom_audit.js` or `grid-check overlay` for visual screenshot QA).
