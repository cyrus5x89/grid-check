# Grid Check — Theoretical Foundation & Reference Specs

This reference captures the mathematical and empirical rules used by `grid-check`, `grid-website`, and `grid-app` to eliminate UI drift, icon-text vertical misalignment, and VLM/GUI click errors.

## Quick Selection Matrix

| Agent Task | Grid System | Icon & Text Alignment Spec |
| :--- | :--- | :--- |
| **Web / Frontend UI** (`grid-website`) | **8px Base + 4px Sub-grid** (Tailwind `1 unit = 4px`) | Icon bounding box (`16 / 20 / 24px`) = exact text `line-height`; `gap: 4px / 8px / 12px`; `inline-flex items-center shrink-0`. |
| **Native / Mobile / Desktop App** (`grid-app`) | **8pt/dp Base + 4pt/dp Sub-grid** | Icon frame = exact text `lineHeight`; centered row (`HStack` / `Row` / `flexDirection: 'row'`); touch target `>= 44pt` (iOS) / `48dp` (Android). |
| **Poster / Banner / Slide / SVG** (`grid-website`) | **Modular 8px Grid** (or **12 columns**) | Outer safe-zone padding `>= 16px–24px`; group icon + text in one shared container (`<g>` / flex) before aligning. |
| **GUI / Computer-Use Screenshot** (`grid-check`) | **2-Step Coarse-to-Fine `8×8` Grid** (Mark-Grid Scaffold) or **Set-of-Mark (`SoM`)** | Step 1: `8×8` labeled cells → crop target region → scale short side to `512px` → Step 2 `8×8` grid. Single-pass fallback: `1024×768` or `1280×800`, `50–100px` step, `1px`, `25%–35%` opacity. |

---

## 1. UI Authoring & Code Generation (Web, App, Banner, Slide, SVG)

When LLMs generate HTML/CSS/Tailwind, native layouts, or SVG/Canvas markup, icon-text misalignment comes from two root causes:
1. Picking arbitrary odd pixel/pt values (`5px`, `7px`, `13px`, `15px`) that break rhythm and subpixel centering.
2. Sizing icons to match `font-size` instead of `line-height` (font ascenders, descenders, and half-leading shift the text box away from the icon center).

### Hard Rules

1. **8px/8pt Base + 4px/4pt Sub-grid**
   - Container dimensions, margins, padding, section gaps: multiples of **8** (`8, 16, 24, 32, 48...`).
   - Tight internal spacing (icon-to-label gap, compact badge padding): **4** step (`4, 8, 12`).
   - Exact match to Tailwind CSS spacing (`1 unit = 4px`), the grid grammar most strongly represented in LLM pretraining.
   - Exceptions: `0`, `1px`/`2px` borders/dividers/hairlines.

2. **Icon Bounding Box = Text `line-height`**
   - Never size icons to `font-size`. Set the icon's square bounding box (`w × h`) equal to the paired text's computed `line-height`:

| Text `font-size` | Text `line-height` | Icon Bounding Box | Tailwind Pair |
| :--- | :--- | :--- | :--- |
| `12px` (`text-xs`) | `16px` (`leading-4`) | `16×16px` | `text-xs leading-4` + `size-4 shrink-0` |
| `14px` (`text-sm`) | `20px` (`leading-5`) | `20×20px` | `text-sm leading-5` + `size-5 shrink-0` |
| `16px` (`text-base`) | `24px` (`leading-6`) | `24×24px` | `text-base leading-6` + `size-6 shrink-0` |
| `20px` (`text-xl`) | `28px` (`leading-7`) | `28×28px` | `text-xl leading-7` + `size-7 shrink-0` |
| `24px` (`text-2xl`) | `32px` (`leading-8`) | `32×32px` | `text-2xl leading-8` + `size-8 shrink-0` |

3. **Layout Column Grid**
   - **Desktop** (`>= 1024px`): **12 columns**, gutter **24px/24pt** (`gap-6`), outer padding `>= 24px`.
   - **Tablet** (`768–1023px`, App/Web): **8 columns** (or 12), gutter **16–24pt**.
   - **Mobile** (`< 768px`): **4 columns**, gutter **16px/16pt** (`gap-4`), outer safe-area padding `>= 16px`.

4. **Strict Container Alignment & Anti-Hack Ban**
   - Every icon + text cluster MUST live in a centered flex/row container (`display: inline-flex; align-items: center;`).
   - Forbid odd pixel values, `position: absolute` coordinate hacks, or negative-pixel eyeballing (`top: 1px`, `-mt-[1px]`, `.offset(y: 1)`, `Positioned(...)`) to manually nudge icons or text into place.

5. **SVG / Banner / Poster / Slide Rules**
   - Snap coordinates and spacing to a modular **8px** grid (or **12-column** layout).
   - Reserve safe-zone padding `>= 16px–24px` around canvas edges.
   - Group icon + text inside one container (`<g>` or flex wrapper) before applying outer alignment.

---

6. **Anti-AI-Slop Color Discipline**
   - Avoid the four signature AI-generated UI clichés unless an explicit brand system requires them:
     1. Default purple-to-blue / violet gradients on landing pages and buttons.
     2. Bright glowing cyan/teal accents on dark navy/slate backgrounds ("futuristic AI" look).
     3. Candy-sweet 3D pastel hero/icon palettes.
     4. Glossy plastic shading, harsh specular glare, and ambient radial glow blobs.
   - Default to matte, high-contrast basic technical tones (`#FAFAFA`/`#FFFFFF` or `#111111`/`#18181B`, neutral hairline borders `#E4E4E7`/`#27272A`, restrained functional crimson/forest-green/blueprint-blue signals).

---

## 2. Visual QA & Computer-Use / GUI Screenshot Grounding

When overlaying visual scaffolds on screenshots so a VLM/agent can inspect alignment or click controls accurately:

1. **Avoid Dense Static Grids on Full HD**
   - Fine `10px–20px` full-screen grids clutter glyphs and icons, degrading VLM text/label legibility.

2. **2-Step Coarse-to-Fine `8×8` Grid (Mark-Grid Scaffold)**
   - **Step 1 (Coarse)**: Overlay an `8×8` grid with clear cell IDs (`A1`–`H8`) across the screenshot. The agent selects the target cell or cell span (e.g., `C4` or `C4:D5`).
   - **Step 2 (Fine)**: Crop the selected region, resize its shortest edge to **`512px`**, and overlay a second `8×8` grid (`A1`–`H8`). Map the chosen sub-cell center mathematically back to original screen coordinates.

3. **Set-of-Mark (`SoM`) Bounding Boxes (Preferred When DOM / AX Tree Available)**
   - Extract real element rectangles via DOM (`scripts/dom_audit.js`), OS Accessibility Tree, or detector (e.g., Microsoft OmniParser), then draw numbered markers `[1]`, `[2]`, ... so the agent selects an ID instead of estimating pixels.

4. **Single-Pass Coordinate Grid (Fallback Only)**
   - Normalize screenshot bounds to `1024×768` (XGA) or `1280×800` to prevent silent API downscaling drift.
   - Draw `1px` lines at `50px–100px` intervals with `25%–35%` opacity so text stays legible.

---

## Sources

- Mark-Grid Scaffold (2-Step Coarse-to-Fine `8×8` Visual Grounding): https://arxiv.org/html/2509.11548v1
- Set-of-Mark / Visual Grounding for GUI Agents: https://aclanthology.org/2025.findings-acl.1152.pdf
- Visual Grounding & Set-of-Mark Prompting: https://dev.to/nughes/visual-grounding-for-ai-agents-set-of-mark-prompting-and-reliable-ui-clicks-4n7
- Computer-Use Grid Reference: https://github.com/yxdgyxlf/computer-use-grid
- 8px Grid System in UI Design: https://third-scope.com/en/media/column/8px-grid-system-in-ui-design/
- 8-Point Grid System Designer's Guide: https://app.newform.community/blog/8-point-grid-system-explained-designers-guide
