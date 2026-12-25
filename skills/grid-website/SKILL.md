---
name: grid-website
description: >-
  Website, Frontend, Tailwind CSS, HTML/CSS, Banner, Slide, and SVG grid QA branch of
  grid-check. Enforces 8px/4px spacing, icon=line-height parity, 12-col desktop / 4-col
  mobile grids, inline-flex centering, static lint, and live DOM runtime alignment checks.
  Use when coding or reviewing any web UI, landing page, dashboard, component, or SVG.
license: MIT
---

# Grid Website (Web / Frontend / SVG QA Branch)

Branch of [grid-check](../grid-check/SKILL.md) specialized for Web UI (`HTML/CSS/SCSS`, `Tailwind`, `React/Next/Vue/Svelte/Astro`, `Electron/Tauri Webview`, `Banner/Slide/SVG`). Theory & citations: [references/theory.md](references/theory.md).

## 1. Web Grid Specification

- **Base Grid (`8px`)**: Page/section padding, card padding, margins, major gaps -> `8, 16, 24, 32, 48, 64px` (`p-2, p-4, p-6, p-8, p-12, p-16`).
- **Sub-grid (`4px`)**: Icon-to-text gap, compact chip/button padding -> `4, 8, 12px` (`gap-1, gap-2, gap-3`).
- **Banned**: Arbitrary non-4px spacing (`p-[13px]`, `gap-[5px]`, `p-[2px]`) and half-step utilities (`gap-0.5`, `gap-1.5`, `p-2.5`, `p-3.5`); `1px`/`2px` are allowed only for borders/rings/dividers.
- **Color Discipline (Anti-AI-Slop)**: Use basic technical neutrals (`#FAFAFA`/`#FFFFFF`/`#111111`/`#18181B`, `#E4E4E7` borders). Ban default purple/indigo gradients, neon cyan/teal on dark surfaces, candy 3D pastels, and glossy plastic/radial glow blobs unless explicitly required by a brand spec.
- **Layout Grid**:
  - Desktop (`>= 1024px`): `grid grid-cols-12 gap-6` (`24px` gutter), container padding `>= 24px` (`px-6`).
  - Mobile (`< 768px`): `grid grid-cols-4 gap-4` (`16px` gutter), container padding `>= 16px` (`px-4`).

## 2. Icon + Text Parity (Zero Vertical Drift)

Always match icon bounding box to text **`line-height`** (not `font-size`) and keep both inside `inline-flex items-center`:

```html
<!-- GOOD: 14px text / 20px line-height -> 20x20 icon (size-5) -->
<button class="inline-flex items-center gap-2 px-4 py-2 text-sm leading-5">
  <svg class="size-5 shrink-0" aria-hidden="true">...</svg>
  <span>Save changes</span>
</button>

<!-- GOOD: 16px text / 24px line-height -> 24x24 icon (size-6) -->
<a class="inline-flex items-center gap-2 text-base leading-6">
  <svg class="size-6 shrink-0" aria-hidden="true">...</svg>
  <span>Documentation</span>
</a>

<!-- BAD: odd gap, icon sized to font-size, absolute/negative nudge -->
<button class="relative px-[15px] py-[7px] text-sm">
  <svg class="absolute top-[1px] w-[14px] h-[14px]">...</svg>
  <span class="pl-[19px]">Save changes</span>
</button>
```

Standard Tailwind pairing table:
- `text-xs leading-4` (`12/16px`) <-> `size-4` (`16px`)
- `text-sm leading-5` (`14/20px`) <-> `size-5` (`20px`)
- `text-base leading-6` (`16/24px`) <-> `size-6` (`24px`)
- `text-xl leading-7` (`20/28px`) <-> `size-7` (`28px`)
- `text-2xl leading-8` (`24/32px`) <-> `size-8` (`32px`)

## 3. SVG, Banner & Slide Rules

- Snap artboard and layout guides to a modular `8px` grid (or 12 columns).
- Keep outer safe-zone padding `>= 16px-24px` from all four canvas edges (`x >= 16`, `y >= 16`, `x <= W-16`, `y <= H-16`).
- Wrap icon + label inside a single `<g>` or flex container before centering/aligning to parent bounds.

## 4. QA Gate Commands

Run bundled tools from this skill directory ([scripts/grid-check](scripts/grid-check) resolves its symlink to the plugin root automatically; DOM runtime helper: [scripts/dom_audit.js](scripts/dom_audit.js)).

### Step 1: Static Code Lint
```bash
scripts/grid-check lint <src_or_file> --mode website
```

### Step 2: Live Browser DOM Audit (Chrome DevTools MCP / Playwright)
When Chrome DevTools MCP is available (e.g. `chrome-devtools` / `devtools_cdt`, attached to `chrome-agents` at `http://127.0.0.1:9333` for Shopify / WordPress / web workspaces):
1. Call `list_pages` (or `new_page` / `navigate_page`) to target the live or preview URL (reuses logged-in Shopify Admin / WP Admin sessions without stealing focus).
2. Run [scripts/dom_audit.js](scripts/dom_audit.js) inside `evaluate_script` (or `page.evaluate(...)` in Playwright):
   - Checks actual rendered `|iconCenterY - textCenterY| <= 1.5px`.
   - Checks `|iconHeight - computedLineHeight| <= 2px`.
   - Checks computed `padding`/`margin`/`gap` against the `4px` sub-grid and desktop/mobile grid gutters.
   - Exports `viewport` (including `devicePixelRatio`) + `somBoxes` JSON ready for `scripts/grid-check overlay --mode som --boxes boxes.json` (auto-scales for Retina/HiDPI screenshots).
3. Use `get_css_styles` to inspect exact cascade/computed spacing on failing elements, and `list_console_messages` / `list_network_requests` to catch broken fonts, SVGs, or asset 404s.

### Step 3: Visual Screenshot Check (If Visual Regression Matters)
Use `resize_page` + `take_screenshot` to capture Desktop (`1280x800`) and Mobile (`390x844` or `375x812`) screenshots (keeping `devicePixelRatio` from `dom_audit.js`), then run `scripts/grid-check overlay --mode som` (with `dom_audit.js` boxes) or `--mode coarse` / `--mode fine` to inspect alignment anomalies.
