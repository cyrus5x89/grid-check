---
name: grid-check
description: >-
  UI alignment and grid QA coding gate for AI agents (8px/4px grid, icon=line-height,
  12/4-col layout, static linter, live DOM audit, and 8x8 coarse-to-fine / Set-of-Mark
  screenshot grounding). Use when building, editing, or QA-checking any Web UI, App UI,
  SVG/banner, or GUI screenshot—or when the user mentions grid check, UI alignment,
  icon-text misalignment, lệch UI, or layout QA.
license: MIT
---

# Grid Check (Hub QA Router)

Prevent icon-text drift, odd-pixel slop, and visual grounding misses by running deterministic checks before declaring any UI task done.

## 1. Route to the Right Branch

| Target | Load Branch Skill | Mode Flag |
| :--- | :--- | :--- |
| Website, Web App, HTML/CSS, Tailwind, React/Next/Vue/Svelte/Astro, Electron/Tauri Webview, Banner, Slide, SVG | [grid-website](../grid-website/SKILL.md) | `--mode website` |
| Native or Cross-Platform App (SwiftUI, UIKit/AppKit, React Native/Expo, Flutter, Jetpack Compose, Android XML) | [grid-app](../grid-app/SKILL.md) | `--mode app` |
| Screenshot visual QA or Computer-Use GUI clicking | Section 3 below | `overlay` / `resolve` |

Full research rationale & lookup tables: [theory.md](../../references/theory.md).

## 2. Core Non-Negotiable Contract

1. **8px/8pt Base + 4px/4pt Sub-grid**: Outer margins, padding, section gaps = multiples of `8` (`8, 16, 24, 32, 48`). Icon-text gaps & micro-padding = multiples of `4` (`4, 8, 12`). Ban arbitrary non-4px spacing (`1, 2, 3, 5, 6, 7, 10, 13, 15...`; `0` exempted; `1–2px` allowed only for borders/dividers).
2. **Icon Bounding Box = Text `line-height`**: Match icon `w × h` to text `line-height` (`12/16 -> 16`, `14/20 -> 20`, `16/24 -> 24`, `20/28 -> 28`, `24/32 -> 32`), never `font-size`. Prevent icon squishing (`shrink-0` / fixed frame).
3. **Flex/Row Centering Only**: Every icon + text cluster uses `inline-flex items-center` (or native centered row). Never use `position: absolute`, `.offset()`, or `±1px` hacks to nudge icons/text.
4. **Layout Grid**: 12 cols + `24` gutter on desktop; 4 cols + `16` gutter on mobile; `>= 16–24` safe-zone on posters/SVGs.
5. **Basic Technical Palette (No AI-Slop Colors)**: Ban default purple-to-blue gradients, bright glowing cyan/teal on dark backgrounds, candy 3D pastels, and glossy plastic/neon radial glows (see [rules/AGENTS.md](../../rules/AGENTS.md)). Use flat matte neutrals (`#FAFAFA`/`#FFFFFF`/`#111111`/`#18181B`) + muted functional accents.

## 3. Executable QA Workflow

Resolve `PLUGIN_ROOT` to the directory two levels above this `SKILL.md` (or `${CLAUDE_PLUGIN_ROOT}` in Claude Code). Bundled tools: [grid_check.py](../../scripts/grid_check.py) (Python 3.9+ stdlib for `lint`/`resolve`, Pillow for `overlay`) and [dom_audit.js](../../scripts/dom_audit.js).

### A. Static Code Gate (Always run after UI edits)
```bash
python3 "$PLUGIN_ROOT/scripts/grid_check.py" lint <path_or_dir> --mode auto
# Use --strict to fail on WARN findings too; --json for machine output
```
Fix every `FAIL` (`G01`–`G08`) before returning the change.

### B. Screenshot Visual QA & Computer-Use Grounding
Never overlay a dense `10–20px` full-screen grid on Full HD screenshots. Pick one:

1. **Set-of-Mark (`SoM`) — Best when DOM / Accessibility boxes exist**:
   ```bash
   python3 "$PLUGIN_ROOT/scripts/grid_check.py" overlay screen.png -o som.png --mode som --boxes boxes.json
   ```
   Pick element IDs `[1]`, `[2]` directly instead of estimating pixels.

2. **2-Step Coarse-to-Fine `8×8` Grid (Mark-Grid Scaffold) — Best for raw screenshots**:
   ```bash
   # Step 1: 8x8 coarse grid (A1..H8)
   python3 "$PLUGIN_ROOT/scripts/grid_check.py" overlay screen.png -o step1.png --mode coarse
   # Step 2: Inspect step1.png, pick cell or span (e.g. C4 or C4:D5), crop & scale short edge to 512px
   python3 "$PLUGIN_ROOT/scripts/grid_check.py" overlay screen.png -o step2.png --mode fine --cell C4:D5
   # Resolve Step 2 sub-cell (e.g. E3) back to exact original screen (x, y)
   python3 "$PLUGIN_ROOT/scripts/grid_check.py" resolve --width 1920 --height 1080 --coarse C4:D5 --fine E3
   ```

3. **Single-Pass Grid — Fallback only**:
   ```bash
   python3 "$PLUGIN_ROOT/scripts/grid_check.py" overlay screen.png -o grid.png --mode single --size 1280x800 --step 80 --opacity 0.30
   ```

## 4. Verification Checklist Before Finishing

- [ ] `grid_check.py lint` exits `0` with zero `FAIL`s on touched UI files.
- [ ] Every icon + text pair uses centered flex/row and `icon_size == text_line_height`.
- [ ] For rendered web pages, `$PLUGIN_ROOT/scripts/dom_audit.js` confirms `|iconCenterY - textCenterY| <= 1.5px`.
- [ ] For screenshot/GUI QA, coordinates come from `SoM` or 2-step `8×8` `resolve`, never raw pixel guessing.
