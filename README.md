<p align="center">
  <img src="assets/logo.svg" width="88" height="88" alt="Grid Check Logo">
</p>

<h1 align="center">Grid Check</h1>

<p align="center">
  <strong>Deterministic UI Alignment &amp; Visual Grounding QA for Coding Agents</strong><br>
  <em>8px/4px grid · Icon = Line-Height · 12/4-col layout · 2-Step 8×8 Coarse-to-Fine &amp; Set-of-Mark</em>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Antigravity-agy%20plugin-18181B?style=flat-square" alt="Antigravity Plugin">
  <img src="https://img.shields.io/badge/Claude%20Code-marketplace-18181B?style=flat-square" alt="Claude Code Plugin">
  <img src="https://img.shields.io/badge/Codex-marketplace-18181B?style=flat-square" alt="Codex Plugin">
  <img src="https://img.shields.io/badge/Python-3.9%2B%20stdlib-27272A?style=flat-square" alt="Python stdlib">
  <img src="https://img.shields.io/badge/license-All%20Rights%20Reserved-111111?style=flat-square" alt="All Rights Reserved -- No Anthropic AI Training">
</p>

<p align="center">
  <img src="assets/hero-banner.png" width="900" alt="Grid Check Before vs After: eliminating icon-text vertical drift, odd pixel spacing, and position:absolute hacks">
</p>

---

## Why Grid Check?

When AI coding agents generate frontend/app layouts or inspect screenshots to click controls, drift happens for two predictable reasons:
1. **In UI code**: LLMs pick arbitrary odd pixels (`5px`, `13px`, `15px`), size icons to `font-size` instead of `line-height`, or patch vertical drift with `position: absolute; top: 1px` / `.offset(y: 1)`.
2. **In GUI / Visual QA**: Dense `10–20px` static grids on Full HD screenshots occlude text and cause VLMs to miss click coordinates.
3. **In Visual Taste**: Default AI code leans on purple-blue gradients, bright glowing cyan on dark backgrounds, candy 3D pastels, and plastic glows — [`rules/AGENTS.md`](rules/AGENTS.md) bans all four in favor of clean, basic technical palettes.

**Grid Check** packages three focused agent skills (`grid-check`, `grid-website`, `grid-app`), a zero-dependency static code linter (`G01`–`G08`), a live browser DOM audit script, and 2-step `8×8` / Set-of-Mark screenshot tools into one cross-platform plugin.

---

## Install (Marketplace Standard)

### Antigravity (`agy`)
```bash
agy plugin install https://github.com/cyrus5x89/grid-check
```

### Claude Code
```text
/plugin marketplace add cyrus5x89/grid-check
```
```text
/plugin install grid-check@grid-check
```

### Codex
```bash
codex plugin marketplace add cyrus5x89/grid-check
codex plugin add grid-check@grid-check
```

---

## Skills & Branches

| Skill | Role | Scope |
| :--- | :--- | :--- |
| **`grid-check`** | Hub QA Router | Core 8px/4px & `icon == line-height` contract, auto-routing, plus 2-step `8×8` Coarse-to-Fine & Set-of-Mark screenshot grounding. |
| **`grid-website`** | Branch 1 (Web) | HTML, CSS/SCSS, Tailwind, React/Next/Vue/Svelte/Astro, Electron/Tauri webviews, Banners, Slides &amp; SVGs + live `dom_audit.js`. |
| **`grid-app`** | Branch 2 (App) | SwiftUI, UIKit/AppKit, React Native/Expo, Flutter, Jetpack Compose, Android XML + `44pt`/`48dp` touch-target guard. |

---

## Branch 1 · `grid-website`

<p align="center">
  <img src="assets/grid-website-demo.png" width="900" alt="grid-website showcase: 12-column desktop grid, 4-column mobile grid, icon box equal to line-height, and static + DOM QA gate">
</p>

- **8px Base + 4px Sub-grid**: Matches Tailwind's native scale (`1 unit = 4px`). Outer margins/padding use `8px` multiples (`16, 24, 32, 48px`); icon-text gaps use `4, 8, 12px`.
- **Icon Box = `line-height`**: Lock icon bounding box to paired text `line-height` (`12/16 -> size-4`, `14/20 -> size-5`, `16/24 -> size-6`, `24/32 -> size-8`) with `inline-flex items-center shrink-0`.
- **Layout Grid &amp; SVG Safe Zone**: 12 cols (`gap-6`, 24px gutter) on desktop, 4 cols (`gap-4`, 16px gutter) on mobile; `≥ 16–24px` safe-zone on banners/SVGs.
- **Live Browser Audit**: Paste or `page.evaluate()` [`scripts/dom_audit.js`](scripts/dom_audit.js) to verify actual rendered center drift `≤ 1.5px` and export HiDPI-aware Set-of-Mark boxes.

---

## Branch 2 · `grid-app`

<p align="center">
  <img src="assets/grid-app-demo.png" width="900" alt="grid-app showcase: 4-column phone grid, 44pt/48dp touch targets, SwiftUI, React Native, Flutter, and Jetpack Compose patterns">
</p>

- **8pt/8dp Base + 4pt/4dp Sub-grid**: Auto-detects `.swift`, `.dart`, `.kt`, Android `.xml` (`xmlns:android`), and React Native `.tsx/.jsx`.
- **Platform Row Parity**: Enforces centered rows (`HStack(alignment: .center)`, `CrossAxisAlignment.center`, `Alignment.CenterVertically`, `alignItems: 'center'`) and bans `.offset(1)` / `Positioned(1)` nudges.
- **Touch Target Guard (`G07`)**: Verifies `≥ 44×44pt` (Apple HIG) and `≥ 48×48dp` (Material) hit zones while keeping `20–24pt` icons centered inside.

---

## Visual QA &amp; Computer-Use Grounding

<p align="center">
  <img src="assets/visual-qa-pipeline.png" width="900" alt="Visual QA & Computer-Use pipeline: Step 1 Coarse 8x8 grid, Step 2 Fine 512px crop + coordinate resolve, and Step 3 Set-of-Mark numbered bounding boxes">
</p>

- **2-Step Coarse-to-Fine `8×8` Grid** ([Mark-Grid Scaffold, arXiv:2509.11548](https://arxiv.org/html/2509.11548v1)): Overlay `A1..H8` → crop selected cell(s) &amp; scale short side to `512px` → overlay 2nd `8×8` grid → mathematically resolve exact original screen `(x, y)`.
- **Set-of-Mark (`SoM`)** ([ACL 2025 Findings](https://aclanthology.org/2025.findings-acl.1152.pdf)): Render `[1]`, `[2]` badges directly from DOM (`dom_audit.js`) or OS Accessibility Tree with automatic Retina/HiDPI scaling.
- **Single-Pass Fallback**: Downscale cleanly to `1024×768` or `1280×800` with `50–100px` lines (`1px`, `25–35%` opacity).

---

## Rule Reference (`G01`–`G08`)

| Rule | Severity | What It Catches |
| :--- | :---: | :--- |
| `G01-OFF-GRID-SPACING` | `FAIL` | Non-4px/pt/dp spacing (`padding`, `margin`, `gap`, Tailwind arbitrary/half-step like `gap-0.5`, `p-[13px]`). |
| `G02-SUBGRID-ON-CONTAINER` | `WARN` | Outer container padding/margin using 4px sub-grid (`20px`, `28px`, `p-5`) instead of 8px base (`16px`, `24px`). |
| `G03-ICON-LINEHEIGHT-MISMATCH` | `FAIL` | Off-grid icon dimensions or icon box != paired text `line-height`. |
| `G04-MISSING-FLEX-CENTER` | `FAIL` | Icon+text flex/row container missing vertical centering (or rendered center drift `> 1.5px` in DOM audit). |
| `G05-ABSOLUTE-NUDGE` | `FAIL` | `position: absolute`, `.offset(1)`, `Positioned(1)`, or `±1–3px` hacks used to nudge alignment. |
| `G06-LAYOUT-GRID-VIOLATION` | `WARN` | Odd layout column counts (`5, 7, 9, 10, 11`) or mismatched 12-col / 4-col gutters. |
| `G07-APP-TOUCH-TARGET` | `WARN` | Interactive app controls sized `< 44pt` (iOS) or `< 48dp` (Android). |
| `G08-SVG-SAFE-ZONE` | `WARN` | Banner/poster SVG elements placed inside the `16px` outer safe zone. |

Use inline `grid-check-ignore` on a line for intentional one-off exceptions.

---

## CLI Quick Reference

```bash
# Static code lint (Python 3.9+, zero third-party deps)
python3 scripts/grid_check.py lint ./src --mode auto
python3 scripts/grid_check.py lint ./src --mode website --strict
python3 scripts/grid_check.py lint ./ios --mode app --json

# 2-Step Coarse-to-Fine 8x8 Grid (Pillow)
python3 scripts/grid_check.py overlay screen.png -o step1.png --mode coarse
python3 scripts/grid_check.py overlay screen.png -o step2.png --mode fine --cell C3:E4
python3 scripts/grid_check.py resolve --width 1920 --height 1080 --coarse C3:E4 --fine D7

# Single-pass grid (1024x768 or 1280x800, 50-100px, 25-35% opacity)
python3 scripts/grid_check.py overlay screen.png -o grid.png --mode single --size 1280x800 --step 80 --opacity 0.30

# Set-of-Mark numbered bounding boxes (accepts dom_audit.js JSON directly)
python3 scripts/grid_check.py overlay screen.png -o som.png --mode som --boxes boxes.json
```

---

## Validation &amp; Theory

```bash
python3 -m unittest discover -s tests -v
agy plugin validate --strict .
```

Full theoretical notes, typography pairing tables, and academic citations: [references/theory.md](references/theory.md).

## License

[All Rights Reserved -- No Anthropic AI Training](LICENSE)
