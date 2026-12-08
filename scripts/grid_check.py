#!/usr/bin/env python3
"""grid_check.py - Static UI grid linter + 8x8 coarse-to-fine & Set-of-Mark visual helper.

Zero third-party dependencies for `lint` and `resolve` (Python 3.9+ stdlib only).
Optional Pillow (`PIL`) required only for `overlay` image rendering.
"""

from __future__ import annotations

import argparse
import json
import math
import os
import re
import sys
from dataclasses import asdict, dataclass
from pathlib import Path
from typing import Iterable

IGNORE_DIRS = {
    ".git",
    "node_modules",
    "dist",
    "build",
    ".next",
    ".nuxt",
    ".svelte-kit",
    "target",
    "DerivedData",
    "Pods",
    "__pycache__",
    ".venv",
    "venv",
    ".expo",
    ".dart_tool",
    ".gradle",
}

WEB_EXTS = {".css", ".scss", ".sass", ".less", ".html", ".htm", ".vue", ".svelte", ".astro", ".svg"}
APP_EXTS = {".swift", ".dart", ".kt", ".kts"}
JS_EXTS = {".jsx", ".tsx", ".js", ".ts"}

TW_TEXT_LH = {
    "xs": 16,
    "sm": 20,
    "base": 24,
    "lg": 28,
    "xl": 28,
    "2xl": 32,
    "3xl": 36,
    "4xl": 40,
}
TW_LEADING_PX = {str(n): n * 4 for n in range(3, 13)}
TW_SIZE_PX = {
    "3": 12,
    "3.5": 14,
    "4": 16,
    "5": 20,
    "6": 24,
    "7": 28,
    "8": 32,
    "9": 36,
    "10": 40,
}

# shortcut: regex static lint skips CSS vars and runtime cascade, pair with scripts/dom_audit.js for rendered layout
RE_CSS_SPACING = re.compile(
    r"\b(padding(?:-(?:top|right|bottom|left|inline|block))?|margin(?:-(?:top|right|bottom|left|inline|block))?|"
    r"(?:row-|column-)?gap)\s*:\s*([^;}{/\n]+)",
    re.IGNORECASE,
)
RE_PX = re.compile(r"(?<![\w.-])(-?\d+(?:\.\d+)?)px\b")
RE_TW_ARB_SPACING = re.compile(
    r"(?<![\w-])(?:[a-z0-9-]+:)*-?(?:p|px|py|pt|pr|pb|pl|ps|pe|m|mx|my|mt|mr|mb|ml|ms|me|gap|gap-x|gap-y|space-x|space-y)-\[(\d+(?:\.\d+)?)px\]"
)
RE_TW_HALF_STEP = re.compile(
    r"(?<![\w-])(?:[a-z0-9-]+:)*-?(?:p|px|py|pt|pr|pb|pl|ps|pe|m|mx|my|mt|mr|mb|ml|ms|me|gap|gap-x|gap-y|space-x|space-y)-(0\.5|1\.5|2\.5|3\.5)\b"
)
RE_TW_SUBGRID_CONTAINER = re.compile(
    r"(?<![\w-])(?:[a-z0-9-]+:)*-?(?:p|px|py|pt|pr|pb|pl|ps|pe|m|mx|my|mt|mr|mb|ml|ms|me)-(5|7|9|11)\b"
)
RE_JSX_STYLE_SPACING = re.compile(
    r"\b(padding(?:Top|Right|Bottom|Left|Horizontal|Vertical)?|margin(?:Top|Right|Bottom|Left|Horizontal|Vertical)?|"
    r"(?:row|column)?[Gg]ap)\s*:\s*(?:(['\"])(\d+(?:\.\d+)?)px\2|(\d+(?:\.\d+)?)(?![%\w]))"
)
# Case-sensitive icon markers to avoid matching English "icon" or "favicon"
RE_ICON_HINT = re.compile(
    r"(?:<svg\b|<[A-Z]\w*Icon\b|\bIcon\s*\(|\bdata-icon\b|<i\s+class[^>]*icon|Image\(\s*systemName:|Icons\.)"
)
RE_ICON_ARB_PX = re.compile(
    r"(?:\b(?:w|h|size)-\[(\d+(?:\.\d+)?)px\]|\b(?:width|height)\s*=\s*['\"](\d+(?:\.\d+)?)(?:px)?['\"]|\bsize\s*=\s*\{(\d+(?:\.\d+)?)\})"
)
RE_FLEX_ATTR = re.compile(r"""class(?:Name)?\s*=\s*(["'`])([^"'`]*\b(?:inline-)?flex\b[^"'`]*)\1""")
RE_ABS_NUDGE_WEB = re.compile(
    r"(?:\bposition\s*:\s*absolute\b[^}\n]*\b(?:top|bottom|left|right)\s*:\s*-?[1-3]px\b"
    r"|\bposition\s*:\s*['\"]absolute['\"][^}\n]*\b(?:top|bottom|left|right)\s*:\s*(?:['\"])?-?[1-3](?:px)?(?:['\"])?(?![%\w])"
    r"|\b(?:absolute|relative)\b[^\"'\n]*(?:\b-?(?:top|bottom|translate-y)-\[[1-3]px\]|\b-?(?:top|bottom|translate-y)-(?:0\.5|px)\b|\b-mt-0\.5\b))"
)
RE_GRID_COLS = re.compile(r"(?<![\w-])(?:([a-z0-9-]+):)?grid-cols-(\d+)\b")
RE_TW_GAP = re.compile(r"(?<![\w-])(?:([a-z0-9-]+):)?gap-(\d+(?:\.\d+)?|\[\d+px\])(?![\w-])")

# App patterns
# shortcut: single-line regex scanning in lint_app may miss multiline Flutter EdgeInsets or Compose Modifier chains, add AST parser if needed
RE_SWIFT_SPACING = re.compile(r"(?:\.padding\(\s*(?:\.[a-zA-Z]+,\s*)?(\d+(?:\.\d+)?)\s*\)|\bspacing\s*:\s*(\d+(?:\.\d+)?))")
RE_FLUTTER_EDGE = re.compile(r"EdgeInsets\.(?:all|symmetric|only|fromLTRB)\(([^)]+)\)")
RE_FLUTTER_SIZED_CALL = re.compile(r"SizedBox\(([^)]+)\)")
RE_FLUTTER_WH = re.compile(r"\b(width|height)\s*:\s*(\d+(?:\.\d+)?)")
RE_COMPOSE_DP = re.compile(r"(?:\.padding\(([^)]+)\)|spacedBy\(\s*(\d+(?:\.\d+)?)\.dp)")
RE_DP_VAL = re.compile(r"(\d+(?:\.\d+)?)\.dp\b")
RE_ANDROID_XML_DP = re.compile(r'android:(?:layout_margin\w*|padding\w*)\s*=\s*"(\d+(?:\.\d+)?)dp"')
RE_NUM_LITERAL = re.compile(r"(?<![\w.])(\d+(?:\.\d+)?)(?![\w.])")
RE_APP_ABS_NUDGE = re.compile(
    r"(?:\.offset\([^)\n]*\b(?:[xy]\s*[:=]\s*)?-?[1-3](?:\.0)?(?:\.dp)?(?![\w.])"
    r"|\bPositioned\([^)\n]*(?:top|bottom|left|right)\s*:\s*-?[1-3](?:\.0)?\b"
    r"|position\s*:\s*['\"]absolute['\"][^}\n]*(?:top|bottom)\s*:\s*-?[1-3]\b)"
)
RE_APP_ICON_SIZE = re.compile(
    r"(?:\bIcon\([^)\n]*\bsize\s*:\s*(\d+(?:\.\d+)?)|\.size\(\s*(\d+(?:\.\d+)?)\.dp|\bsize\s*=\s*\{(\d+(?:\.\d+)?)\}|\.frame\(\s*width\s*:\s*(\d+(?:\.\d+)?),\s*height\s*:\s*(\d+(?:\.\d+)?))"
)
RE_TOUCH_WRAP = re.compile(r"\b(Button|IconButton|Pressable|TouchableOpacity|TouchableHighlight)\b")
RE_TOUCH_SIZE = re.compile(
    r"(?:\.frame\(\s*width\s*:\s*(\d+),\s*height\s*:\s*(\d+)\)|\.size\(\s*(\d+)\.dp\)|\b(?:width|minWidth)\s*:\s*(\d+)[^}\n]*\b(?:height|minHeight)\s*:\s*(\d+))"
)

CELL_RE = re.compile(r"^([A-Ha-h])([1-8])(?::([A-Ha-h])([1-8]))?$")
SVG_VIEWBOX_RE = re.compile(
    r'viewBox\s*=\s*["\']\s*[\d.-]+[\s,]+[\d.-]+[\s,]+([\d.]+)[\s,]+([\d.]+)\s*["\']'
)
SVG_CONTENT_TAG_RE = re.compile(r"<(text|g|image)\b([^>]*)>")


@dataclass
class Issue:
    rule: str
    severity: str  # FAIL or WARN
    file: str
    line: int
    message: str
    fix: str
    snippet: str = ""


def is_off_4_grid(val: float) -> bool:
    aval = abs(val)
    if aval == 0.0:
        return False
    if not math.isclose(aval, round(aval), abs_tol=1e-6):
        return True
    return int(round(aval)) % 4 != 0


def is_subgrid_container(val: float) -> bool:
    aval = abs(val)
    if aval <= 12.0 or not math.isclose(aval, round(aval), abs_tol=1e-6):
        return False
    iv = int(round(aval))
    return iv % 4 == 0 and iv % 8 != 0


def nearest_grid(val: float, step: int = 4) -> int:
    return max(step, int(round(abs(val) / step)) * step)


def detect_file_mode(path: Path, text: str, requested_mode: str) -> str | None:
    ext = path.suffix.lower()
    if path.name.endswith(".min.css") or path.name.endswith(".min.js"):
        return None
    if requested_mode in ("website", "app"):
        if requested_mode == "website" and ext in WEB_EXTS | JS_EXTS:
            return "website"
        if requested_mode == "app" and ext in APP_EXTS | JS_EXTS | {".xml"}:
            return "app"
        return None

    if ext in APP_EXTS:
        return "app"
    if ext == ".xml":
        return "app" if "xmlns:android" in text else None
    if ext in WEB_EXTS:
        return "website"
    if ext in JS_EXTS:
        if re.search(r"""from\s+['"](?:react-native|expo|@expo/)""", text) or "StyleSheet.create(" in text:
            return "app"
        if any(tok in text for tok in ("className=", "class=", "<svg", "style={{", "styled.")):
            return "website"
    return None


def iter_files(paths: Iterable[str]) -> Iterable[Path]:
    for raw in paths:
        p = Path(raw)
        if not p.exists():
            raise FileNotFoundError(f"Path not found: {raw}")
        if p.is_file():
            yield p
            continue
        for root, dirs, files in os.walk(p):
            dirs[:] = sorted(d for d in dirs if d not in IGNORE_DIRS and not d.startswith("."))
            for fn in sorted(files):
                yield Path(root) / fn


def _extract_icon_px(line: str) -> int | None:
    sm = re.search(r"\b(?:size|w)-(3\.5|3|4|5|6|7|8|9|10)\b", line)
    if sm:
        return TW_SIZE_PX[sm.group(1)]
    sm_arb = re.search(r"\b(?:size|w)-\[(\d+)px\]", line)
    if sm_arb:
        return int(sm_arb.group(1))
    sm_attr = re.search(r"""(?:\bsize\s*=\s*\{(\d+)\}|\bwidth\s*=\s*['"](\d+)(?:px)?['"])""", line)
    if sm_attr:
        return int(sm_attr.group(1) or sm_attr.group(2))
    return None


def _collect_direct_flex_window(lines: list[str], start_idx: int) -> list[str]:
    """Collect up to 5 lines inside the current flex element, stopping at nested flex wrappers or closing tags."""
    out = [lines[start_idx]]
    for j in range(start_idx + 1, min(len(lines), start_idx + 6)):
        cur = lines[j]
        # Stop before a nested flex container so outer layout wrappers do not swallow child buttons
        if RE_FLEX_ATTR.search(cur):
            break
        out.append(cur)
        if re.search(r"</(?:button|a|span|label|li|div)\s*>", cur):
            break
    return out


def lint_website(path: Path, lines: list[str]) -> list[Issue]:
    issues: list[Issue] = []
    fstr = str(path)
    ext = path.suffix.lower()

    svg_w = svg_h = 0.0
    if ext == ".svg":
        m_vb = SVG_VIEWBOX_RE.search("\n".join(lines[:20]))
        if m_vb:
            svg_w, svg_h = float(m_vb.group(1)), float(m_vb.group(2))

    for idx, line in enumerate(lines, start=1):
        if "grid-check-ignore" in line:
            continue
        stripped = line.strip()
        if not stripped or stripped.startswith(("//", "/*", "*", "<!--")):
            continue

        # G01 & G02: CSS spacing properties
        for m in RE_CSS_SPACING.finditer(line):
            prop, rhs = m.group(1).lower(), m.group(2)
            if "calc(" in rhs or "var(" in rhs:
                continue
            for pm in RE_PX.finditer(rhs):
                val = float(pm.group(1))
                if is_off_4_grid(val):
                    issues.append(Issue(
                        "G01-OFF-GRID-SPACING", "FAIL", fstr, idx,
                        f"CSS `{prop}` uses off-grid `{pm.group(0)}` (not multiple of 4px).",
                        f"Snap to {nearest_grid(val, 4)}px (or 8px base: {nearest_grid(val, 8)}px).",
                        stripped[:120],
                    ))
                elif not prop.endswith("gap") and is_subgrid_container(val):
                    issues.append(Issue(
                        "G02-SUBGRID-ON-CONTAINER", "WARN", fstr, idx,
                        f"CSS `{prop}: {pm.group(0)}` uses 4px sub-grid on outer container spacing.",
                        f"Prefer 8px base grid: {nearest_grid(val, 8)}px.",
                        stripped[:120],
                    ))

        # G01: Inline JS/JSX style={{ padding: 13 }} or style={{ paddingTop: '13px' }}
        if ext in JS_EXTS and ("style={{" in line or re.search(r"^\s*(?:padding|margin|gap|rowGap|columnGap)\w*\s*:", line)):
            for m in RE_JSX_STYLE_SPACING.finditer(line):
                prop = m.group(1)
                raw_n = m.group(3) or m.group(4)
                val = float(raw_n)
                if is_off_4_grid(val):
                    issues.append(Issue(
                        "G01-OFF-GRID-SPACING", "FAIL", fstr, idx,
                        f"Inline style `{prop}: {raw_n}` is off the 4px sub-grid.",
                        f"Use {nearest_grid(val, 4)} (or 8px base: {nearest_grid(val, 8)}).",
                        stripped[:120],
                    ))

        # G01: Tailwind arbitrary pixel spacing
        for m in RE_TW_ARB_SPACING.finditer(line):
            val = float(m.group(1))
            if is_off_4_grid(val):
                issues.append(Issue(
                    "G01-OFF-GRID-SPACING", "FAIL", fstr, idx,
                    f"Tailwind `{m.group(0)}` breaks the 4px sub-grid.",
                    f"Use standard Tailwind token ({nearest_grid(val, 4)}px = unit {nearest_grid(val, 4) // 4}).",
                    stripped[:120],
                ))

        # G01: Tailwind half-step spacing (0.5=2px, 1.5=6px, 2.5=10px, 3.5=14px)
        for m in RE_TW_HALF_STEP.finditer(line):
            step_val = float(m.group(1)) * 4
            issues.append(Issue(
                "G01-OFF-GRID-SPACING", "FAIL", fstr, idx,
                f"Tailwind `{m.group(0)}` resolves to {int(step_val)}px (off 4px sub-grid).",
                f"Use an integer Tailwind unit ({nearest_grid(step_val, 4) // 4} = {nearest_grid(step_val, 4)}px).",
                stripped[:120],
            ))

        # G02: Tailwind container 5/7/9/11 (20/28/36/44px) padding/margin
        for m in RE_TW_SUBGRID_CONTAINER.finditer(line):
            px = int(m.group(1)) * 4
            issues.append(Issue(
                "G02-SUBGRID-ON-CONTAINER", "WARN", fstr, idx,
                f"Tailwind `{m.group(0)}` ({px}px) uses 4px sub-grid on outer spacing.",
                f"Prefer 8px base grid ({nearest_grid(px, 8)}px = unit {nearest_grid(px, 8) // 4}).",
                stripped[:120],
            ))

        # G03: Off-grid icon size
        if RE_ICON_HINT.search(line):
            for m in RE_ICON_ARB_PX.finditer(line):
                raw_n = m.group(1) or m.group(2) or m.group(3)
                if raw_n:
                    val = float(raw_n)
                    if is_off_4_grid(val):
                        issues.append(Issue(
                            "G03-ICON-LINEHEIGHT-MISMATCH", "FAIL", fstr, idx,
                            f"Icon size `{raw_n}px` is off 4px grid (often sized to font-size instead of line-height).",
                            f"Match text line-height (16, 20, 24, 28, or 32px; nearest: {nearest_grid(val, 4)}px).",
                            stripped[:120],
                        ))

        # G03 + G04: Flex icon+text container audit (captures exact flex class attr)
        flex_m = RE_FLEX_ATTR.search(line)
        if flex_m and "flex-col" not in flex_m.group(2):
            cls = flex_m.group(2)
            win_lines = _collect_direct_flex_window(lines, idx - 1)
            window = "\n".join(win_lines)
            if RE_ICON_HINT.search(window):
                if "items-center" not in cls and not re.search(r"\bself-center\b", window):
                    issues.append(Issue(
                        "G04-MISSING-FLEX-CENTER", "FAIL", fstr, idx,
                        "Flex container with icon+text is missing `items-center`.",
                        "Use `inline-flex items-center gap-2` to lock icon and text vertical centers.",
                        stripped[:120],
                    ))
                lh = None
                lm = re.search(r"\bleading-(\d+)\b", window)
                if lm and lm.group(1) in TW_LEADING_PX:
                    lh = TW_LEADING_PX[lm.group(1)]
                else:
                    tm = re.search(r"\btext-(xs|sm|base|lg|xl|2xl|3xl|4xl)\b", window)
                    if tm:
                        lh = TW_TEXT_LH[tm.group(1)]
                isz = None
                for wline in win_lines:
                    if RE_ICON_HINT.search(wline):
                        isz = _extract_icon_px(wline)
                        if isz is not None:
                            break
                if lh and isz and isz != lh:
                    issues.append(Issue(
                        "G03-ICON-LINEHEIGHT-MISMATCH", "FAIL", fstr, idx,
                        f"Icon bounding box ({isz}px) does not match paired text line-height ({lh}px).",
                        f"Set icon box to {lh}x{lh}px (`size-{lh // 4} shrink-0`) or adjust text line-height.",
                        stripped[:120],
                    ))

        # G05: Absolute positioning / tiny pixel nudge
        if RE_ABS_NUDGE_WEB.search(line) or (
            RE_ICON_HINT.search(line)
            and re.search(r"(?:position\s*:\s*absolute|\babsolute\b)", line)
            and re.search(r"(?:top|bottom|left|right|translate-y)", line)
        ):
            issues.append(Issue(
                "G05-ABSOLUTE-NUDGE", "FAIL", fstr, idx,
                "Detected `position: absolute` or tiny pixel nudge used for icon/text alignment.",
                "Remove absolute/pixel nudge and wrap icon + text in `inline-flex items-center`.",
                stripped[:120],
            ))

        # G06: Layout grid columns & breakpoint-matched gutter
        gap_by_bp: dict[str, tuple[str, str]] = {}
        for gm_gap in RE_TW_GAP.finditer(line):
            bp = gm_gap.group(1) or ""
            gap_by_bp[bp] = (gm_gap.group(0), gm_gap.group(2))
        for gm in RE_GRID_COLS.finditer(line):
            bp = gm.group(1) or ""
            cols = int(gm.group(2))
            if cols in (5, 7, 9, 10, 11):
                issues.append(Issue(
                    "G06-LAYOUT-GRID-VIOLATION", "WARN", fstr, idx,
                    f"Non-standard layout grid `{gm.group(0)}`.",
                    "Use 12 columns (`grid-cols-12 gap-6`) on desktop or 4 columns (`grid-cols-4 gap-4`) on mobile.",
                    stripped[:120],
                ))
            elif cols == 12:
                # Pair with same breakpoint prefix (or unprefixed only if grid itself is unprefixed)
                matched = gap_by_bp.get(bp)
                if matched and matched[1] not in ("6", "8", "[24px]", "[32px]"):
                    issues.append(Issue(
                        "G06-LAYOUT-GRID-VIOLATION", "WARN", fstr, idx,
                        f"12-column desktop grid uses `{matched[0]}` instead of standard 24px gutter.",
                        "Use `gap-6` (24px gutter) for 12-column desktop layout grids.",
                        stripped[:120],
                    ))
            elif cols == 4:
                matched = gap_by_bp.get(bp)
                if matched and matched[1] not in ("4", "6", "[16px]", "[24px]"):
                    issues.append(Issue(
                        "G06-LAYOUT-GRID-VIOLATION", "WARN", fstr, idx,
                        f"4-column mobile grid uses `{matched[0]}` instead of standard 16px gutter.",
                        "Use `gap-4` (16px gutter) for 4-column mobile layout grids.",
                        stripped[:120],
                    ))

        # G08: SVG Banner / Poster safe-zone (>= 16px from all edges)
        if ext == ".svg" and svg_w >= 200 and svg_h >= 100:
            for tm in SVG_CONTENT_TAG_RE.finditer(line):
                attrs = tm.group(2)
                violated = False
                xm = re.search(r'\bx\s*=\s*["\']([\d.]+)["\']', attrs)
                ym = re.search(r'\by\s*=\s*["\']([\d.]+)["\']', attrs)
                if xm and (float(xm.group(1)) < 16 or float(xm.group(1)) > svg_w - 16):
                    violated = True
                if ym and (float(ym.group(1)) < 16 or float(ym.group(1)) > svg_h - 16):
                    violated = True
                tr_m = re.search(r'transform\s*=\s*["\'][^"\']*translate\(\s*([\d.]+)(?:[\s,]+([\d.]+))?\s*\)', attrs)
                if tr_m:
                    tx = float(tr_m.group(1))
                    ty = float(tr_m.group(2)) if tr_m.group(2) else 0.0
                    if tx < 16 or ty < 16 or tx > svg_w - 16 or ty > svg_h - 16:
                        violated = True
                if violated:
                    issues.append(Issue(
                        "G08-SVG-SAFE-ZONE", "WARN", fstr, idx,
                        f"SVG `<{tm.group(1)}>` sits inside the 16px outer safe zone.",
                        "Maintain safe-zone padding >= 16px-24px from all canvas edges and group icon + text before aligning.",
                        stripped[:120],
                    ))
                    break

    return issues


def lint_app(path: Path, lines: list[str]) -> list[Issue]:
    issues: list[Issue] = []
    fstr = str(path)
    ext = path.suffix.lower()
    min_touch = 48 if ext in (".kt", ".kts", ".xml") else 44

    for idx, line in enumerate(lines, start=1):
        if "grid-check-ignore" in line:
            continue
        stripped = line.strip()
        if not stripped or stripped.startswith(("//", "/*", "*", "<!--")):
            continue

        # G01: Off-grid spacing per app framework
        spacing_vals: list[tuple[str, float]] = []
        if ext == ".swift":
            for m in RE_SWIFT_SPACING.finditer(line):
                raw = m.group(1) or m.group(2)
                if raw:
                    spacing_vals.append((m.group(0), float(raw)))
        elif ext == ".dart":
            for m in RE_FLUTTER_EDGE.finditer(line):
                for nm in RE_NUM_LITERAL.finditer(m.group(1)):
                    spacing_vals.append((f"EdgeInsets({nm.group(1)})", float(nm.group(1))))
            for m in RE_FLUTTER_SIZED_CALL.finditer(line):
                for wh in RE_FLUTTER_WH.finditer(m.group(1)):
                    spacing_vals.append((f"SizedBox({wh.group(1)}: {wh.group(2)})", float(wh.group(2))))
        elif ext in (".kt", ".kts"):
            for m in RE_COMPOSE_DP.finditer(line):
                if m.group(1):
                    for dm in RE_DP_VAL.finditer(m.group(1)):
                        spacing_vals.append((f"{dm.group(1)}.dp", float(dm.group(1))))
                elif m.group(2):
                    spacing_vals.append((f"{m.group(2)}.dp", float(m.group(2))))
        elif ext == ".xml":
            for m in RE_ANDROID_XML_DP.finditer(line):
                spacing_vals.append((m.group(0), float(m.group(1))))
        elif ext in JS_EXTS:
            for m in RE_JSX_STYLE_SPACING.finditer(line):
                raw_n = m.group(3) or m.group(4)
                spacing_vals.append((f"{m.group(1)}: {raw_n}", float(raw_n)))

        for label, val in spacing_vals:
            if is_off_4_grid(val):
                issues.append(Issue(
                    "G01-OFF-GRID-SPACING", "FAIL", fstr, idx,
                    f"App spacing `{label}` is off the 4pt/dp sub-grid.",
                    f"Snap to {nearest_grid(val, 4)} (or 8pt/dp base: {nearest_grid(val, 8)}).",
                    stripped[:120],
                ))

        # G03: Off-grid icon size & icon vs lineHeight mismatch (gated to icon context)
        icon_ctx = "\n".join(lines[max(0, idx - 3) : idx])
        if RE_ICON_HINT.search(icon_ctx):
            for m in RE_APP_ICON_SIZE.finditer(line):
                vals = [float(g) for g in m.groups() if g is not None]
                bad_v = next((v for v in vals if is_off_4_grid(v)), None)
                if bad_v is not None:
                    issues.append(Issue(
                        "G03-ICON-LINEHEIGHT-MISMATCH", "FAIL", fstr, idx,
                        f"App icon size `{bad_v:g}` breaks the 4pt/dp grid.",
                        f"Match paired text lineHeight (16, 20, 24, 28, or 32; nearest: {nearest_grid(bad_v, 4)}).",
                        stripped[:120],
                    ))
                elif vals:
                    isz = int(round(vals[0]))
                    win = "\n".join(lines[max(0, idx - 3) : min(len(lines), idx + 3)])
                    lhm = re.search(r"\blineHeight\s*[:=]\s*(\d+)(?:\.sp)?\b", win)
                    if lhm:
                        lh = int(lhm.group(1))
                        if isz != lh:
                            issues.append(Issue(
                                "G03-ICON-LINEHEIGHT-MISMATCH", "FAIL", fstr, idx,
                                f"Icon size ({isz}) does not match paired text lineHeight ({lh}).",
                                f"Set icon frame to {lh}x{lh} to match text lineHeight.",
                                stripped[:120],
                            ))

        # G04: Row container misaligned (Flutter CrossAxisAlignment checked only inside Row)
        prev_ctx = "\n".join(lines[max(0, idx - 4) : idx])
        is_row_misaligned = bool(
            re.search(r"HStack\(\s*alignment\s*:\s*\.(?:top|bottom|firstTextBaseline|lastTextBaseline)", line)
            or re.search(r"verticalAlignment\s*=\s*Alignment\.(?:Top|Bottom)\b", line)
            or re.search(r"flexDirection\s*:\s*['\"]row['\"][^}\n]*alignItems\s*:\s*['\"](?:flex-start|flex-end|baseline)['\"]", line)
            or (re.search(r"CrossAxisAlignment\.(?:start|end|baseline)\b", line) and re.search(r"\bRow\s*\(", prev_ctx))
        )
        if is_row_misaligned:
            win = "\n".join(lines[idx - 1 : min(len(lines), idx + 6)])
            if RE_ICON_HINT.search(win):
                issues.append(Issue(
                    "G04-MISSING-FLEX-CENTER", "FAIL", fstr, idx,
                    "App row containing icon+text is not vertically centered.",
                    "Center align row (`alignment: .center` / `CrossAxisAlignment.center` / `Alignment.CenterVertically` / `alignItems: 'center'`).",
                    stripped[:120],
                ))

        # G05: Manual pixel offset / absolute nudge
        if RE_APP_ABS_NUDGE.search(line):
            issues.append(Issue(
                "G05-ABSOLUTE-NUDGE", "FAIL", fstr, idx,
                "Detected manual tiny offset / absolute positioning hack for alignment.",
                "Remove manual offset and use centered row + icon box equal to text lineHeight.",
                stripped[:120],
            ))

        # G07: Small touch target (< 44pt iOS / < 48dp Android), skipping child icon size lines
        if RE_TOUCH_WRAP.search(line):
            target_nums: list[int] = []
            for j in range(idx - 1, min(len(lines), idx + 4)):
                cand = lines[j]
                if j > idx - 1 and RE_ICON_HINT.search(cand):
                    continue
                if j > idx - 1 and RE_ICON_HINT.search(lines[j - 1]) and ".frame(" in cand:
                    continue
                tm = RE_TOUCH_SIZE.search(cand)
                if tm:
                    target_nums = [int(g) for g in tm.groups() if g is not None]
                    break
            if target_nums and min(target_nums) < min_touch:
                unit = "dp" if min_touch == 48 else "pt"
                issues.append(Issue(
                    "G07-APP-TOUCH-TARGET", "WARN", fstr, idx,
                    f"Interactive control sized at {min(target_nums)}{unit} (< {min_touch}{unit} minimum).",
                    f"Keep hit target >= {min_touch}{unit} while centering the 20-24{unit} icon inside.",
                    stripped[:120],
                ))

    return issues


def parse_cell_range(spec: str) -> tuple[int, int, int, int]:
    """Parse 'C4' or 'C4:D5' into 0-based (col0, row0, col1, row1) on an 8x8 grid."""
    m = CELL_RE.match(spec.strip())
    if not m:
        raise ValueError(f"Invalid 8x8 cell spec '{spec}'. Expected A1..H8 or range like C4:D5.")
    c0 = ord(m.group(1).upper()) - ord("A")
    r0 = int(m.group(2)) - 1
    c1 = ord(m.group(3).upper()) - ord("A") if m.group(3) else c0
    r1 = int(m.group(4)) - 1 if m.group(4) else r0
    if c1 < c0 or r1 < r0:
        raise ValueError(f"Invalid cell range '{spec}': end cell must be >= start cell.")
    return c0, r0, c1, r1


def cell_box_px(width: int, height: int, spec: str, cols: int = 8, rows: int = 8) -> tuple[int, int, int, int]:
    if width <= 0 or height <= 0:
        raise ValueError("Image width and height must be positive.")
    c0, r0, c1, r1 = parse_cell_range(spec)
    x0 = min(width - 1, round(c0 * width / cols))
    y0 = min(height - 1, round(r0 * height / rows))
    x1 = min(width, max(x0 + 1, round((c1 + 1) * width / cols)))
    y1 = min(height, max(y0 + 1, round((r1 + 1) * height / rows)))
    return x0, y0, x1, y1


def resolve_coarse_fine(width: int, height: int, coarse: str, fine: str) -> dict:
    """Map Step-1 coarse cell(s) + Step-2 fine cell(s) back to exact original screen pixels."""
    if width <= 0 or height <= 0:
        raise ValueError("width and height must be positive integers.")
    cx0, cy0, cx1, cy1 = cell_box_px(width, height, coarse)
    cw, ch = cx1 - cx0, cy1 - cy0
    fc0, fr0, fc1, fr1 = parse_cell_range(fine)
    ox0 = cx0 + round(fc0 * cw / 8)
    oy0 = cy0 + round(fr0 * ch / 8)
    ox1 = min(cx1, max(ox0 + 1, cx0 + round((fc1 + 1) * cw / 8)))
    oy1 = min(cy1, max(oy0 + 1, cy0 + round((fr1 + 1) * ch / 8)))
    return {
        "image": {"width": width, "height": height},
        "coarse": coarse.upper(),
        "fine": fine.upper(),
        "coarse_bbox": [cx0, cy0, cx1, cy1],
        "target_bbox": [ox0, oy0, ox1, oy1],
        "center": {"x": round((ox0 + ox1) / 2), "y": round((oy0 + oy1) / 2)},
    }


def _require_pillow():
    try:
        from PIL import Image, ImageDraw, ImageFont
        return Image, ImageDraw, ImageFont
    except ImportError as exc:
        raise RuntimeError(
            "Pillow is required for `overlay`. Install with `pip install pillow` or run via `uv run --with pillow python3 scripts/grid_check.py overlay ...`."
        ) from exc


def _draw_8x8_grid(img, opacity: float = 0.45):
    Image, ImageDraw, ImageFont = _require_pillow()
    base = img.convert("RGBA")
    w, h = base.size
    layer = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    draw = ImageDraw.Draw(layer)
    font = ImageFont.load_default()
    line_alpha = max(30, min(255, int(round(opacity * 255))))
    line_color = (239, 68, 68, line_alpha)
    cells = {}

    for c in range(1, 8):
        x = round(c * w / 8)
        draw.line([(x, 0), (x, h)], fill=line_color, width=1)
    for r in range(1, 8):
        y = round(r * h / 8)
        draw.line([(0, y), (w, y)], fill=line_color, width=1)

    for r in range(8):
        for c in range(8):
            cid = f"{chr(ord('A') + c)}{r + 1}"
            x0, y0 = round(c * w / 8), round(r * h / 8)
            x1, y1 = round((c + 1) * w / 8), round((r + 1) * h / 8)
            cells[cid] = [x0, y0, x1, y1]
            bw, bh = 22, 13
            draw.rectangle([x0 + 2, y0 + 2, x0 + 2 + bw, y0 + 2 + bh], fill=(15, 23, 42, 185))
            draw.text((x0 + 5, y0 + 3), cid, fill=(248, 250, 252, 235), font=font)

    return Image.alpha_composite(base, layer).convert("RGB"), cells


def run_overlay(args: argparse.Namespace) -> int:
    Image, ImageDraw, ImageFont = _require_pillow()
    src = Path(args.image)
    if not src.exists():
        print(f"Error: image not found: {src}", file=sys.stderr)
        return 2
    img = Image.open(src).convert("RGB")
    w, h = img.size
    out_path = Path(args.output)
    out_path.parent.mkdir(parents=True, exist_ok=True)

    if args.mode == "coarse":
        opacity = args.opacity if args.opacity is not None else 0.45
        out_img, cells = _draw_8x8_grid(img, opacity=opacity)
        out_img.save(out_path)
        meta = {"mode": "coarse", "source": str(src), "output": str(out_path), "width": w, "height": h, "grid": "8x8", "cells": cells}
        print(json.dumps(meta, indent=2))
        return 0

    if args.mode == "fine":
        if not args.cell:
            print("Error: --cell (e.g. C4 or C4:D5) is required for --mode fine.", file=sys.stderr)
            return 2
        opacity = args.opacity if args.opacity is not None else 0.45
        x0, y0, x1, y1 = cell_box_px(w, h, args.cell)
        crop = img.crop((x0, y0, x1, y1))
        cw, ch = crop.size
        short_side = max(64, args.short_side)
        scale = short_side / min(cw, ch)
        nw, nh = max(1, round(cw * scale)), max(1, round(ch * scale))
        resized = crop.resize((nw, nh), Image.Resampling.LANCZOS)
        out_img, _ = _draw_8x8_grid(resized, opacity=opacity)
        out_img.save(out_path)
        subcells = {}
        for r in range(8):
            for c in range(8):
                cid = f"{chr(ord('A') + c)}{r + 1}"
                res = resolve_coarse_fine(w, h, args.cell, cid)
                subcells[cid] = {"orig_bbox": res["target_bbox"], "orig_center": res["center"]}
        meta = {
            "mode": "fine",
            "source": str(src),
            "output": str(out_path),
            "source_size": [w, h],
            "coarse_cell": args.cell.upper(),
            "crop_bbox": [x0, y0, x1, y1],
            "resized_size": [nw, nh],
            "short_side": short_side,
            "scale": round(scale, 4),
            "subcells": subcells,
        }
        print(json.dumps(meta, indent=2))
        return 0

    if args.mode == "single":
        parts = args.size.lower().split("x")
        if len(parts) != 2:
            raise ValueError(f"Invalid --size '{args.size}'. Expected WxH (e.g. 1280x800).")
        tw, th = int(parts[0]), int(parts[1])
        if tw <= 0 or th <= 0:
            raise ValueError("--size dimensions must be positive integers.")
        # Downscale oversized captures cleanly to canonical bounds; avoid stretching or upscaling small captures
        scale = min(tw / w, th / h, 1.0)
        nw, nh = max(1, round(w * scale)), max(1, round(h * scale))
        resized = img.resize((nw, nh), Image.Resampling.LANCZOS).convert("RGBA")
        step = max(20, args.step)
        opacity = args.opacity if args.opacity is not None else 0.30
        opacity = max(0.10, min(0.90, opacity))
        warnings = []
        if not (50 <= step <= 100):
            warnings.append(f"step={step}px outside recommended 50-100px single-pass range.")
        if not (0.25 <= opacity <= 0.35):
            warnings.append(f"opacity={opacity} outside recommended 0.25-0.35 range.")
        layer = Image.new("RGBA", (nw, nh), (0, 0, 0, 0))
        draw = ImageDraw.Draw(layer)
        font = ImageFont.load_default()
        alpha = int(round(opacity * 255))
        color = (56, 189, 248, alpha)
        for x in range(step, nw, step):
            draw.line([(x, 0), (x, nh)], fill=color, width=1)
            draw.rectangle([x + 2, 2, x + 28, 14], fill=(15, 23, 42, 165))
            draw.text((x + 4, 3), str(x), fill=(248, 250, 252, 220), font=font)
        for y in range(step, nh, step):
            draw.line([(0, y), (nw, y)], fill=color, width=1)
            draw.rectangle([2, y + 2, 28, y + 14], fill=(15, 23, 42, 165))
            draw.text((4, y + 3), str(y), fill=(248, 250, 252, 220), font=font)
        Image.alpha_composite(resized, layer).convert("RGB").save(out_path)
        meta = {
            "mode": "single",
            "source": str(src),
            "output": str(out_path),
            "source_size": [w, h],
            "output_size": [nw, nh],
            "scale": round(scale, 4),
            "step_px": step,
            "opacity": opacity,
            "warnings": warnings,
        }
        print(json.dumps(meta, indent=2))
        return 0

    if args.mode == "som":
        if not args.boxes:
            print("Error: --boxes <boxes.json> is required for --mode som.", file=sys.stderr)
            return 2
        payload = json.loads(Path(args.boxes).read_text(encoding="utf-8"))
        scale_x = scale_y = 1.0
        if isinstance(payload, dict) and "somBoxes" in payload:
            raw_boxes = payload["somBoxes"]
            vp = payload.get("viewport") or {}
            vw = vp.get("width")
            dpr = vp.get("devicePixelRatio")
            # Uniform scale by width ratio (matches DPR on viewport shots and avoids Y-stretch on full-page captures)
            if isinstance(vw, (int, float)) and vw > 0:
                scale_x = scale_y = w / vw
            elif isinstance(dpr, (int, float)) and dpr > 0:
                scale_x = scale_y = float(dpr)
        else:
            raw_boxes = payload
        if not isinstance(raw_boxes, list):
            print("Error: boxes JSON must be a list of {id, x, y, w, h} objects (or dom_audit output).", file=sys.stderr)
            return 2
        palette = [
            (239, 68, 68),
            (59, 130, 246),
            (16, 185, 129),
            (245, 158, 11),
            (168, 85, 247),
            (236, 72, 153),
        ]
        base = img.convert("RGBA")
        layer = Image.new("RGBA", (w, h), (0, 0, 0, 0))
        draw = ImageDraw.Draw(layer)
        font = ImageFont.load_default()
        drawn = []
        for idx, box in enumerate(raw_boxes, start=1):
            bid = box.get("id", idx)
            x = int(round(box["x"] * scale_x))
            y = int(round(box["y"] * scale_y))
            bw = int(round(box["w"] * scale_x))
            bh = int(round(box["h"] * scale_y))
            if bw <= 0 or bh <= 0:
                continue
            rgb = palette[(idx - 1) % len(palette)]
            draw.rectangle([x, y, x + bw, y + bh], outline=(*rgb, 230), width=2)
            tag = f"[{bid}]"
            tw = max(20, len(tag) * 6 + 6)
            th = 14
            tx = max(0, min(w - tw, x))
            ty = max(0, y - th) if y >= th else min(h - th, y)
            draw.rectangle([tx, ty, tx + tw, ty + th], fill=(*rgb, 235))
            draw.text((tx + 3, ty + 2), tag, fill=(255, 255, 255, 255), font=font)
            drawn.append({"id": bid, "center": {"x": x + bw // 2, "y": y + bh // 2}, "bbox": [x, y, x + bw, y + bh]})
        Image.alpha_composite(base, layer).convert("RGB").save(out_path)
        print(json.dumps({
            "mode": "som",
            "source": str(src),
            "output": str(out_path),
            "scale": [round(scale_x, 4), round(scale_y, 4)],
            "count": len(drawn),
            "marks": drawn,
        }, indent=2))
        return 0

    print(f"Error: unsupported overlay mode: {args.mode}", file=sys.stderr)
    return 2


def run_lint(args: argparse.Namespace) -> int:
    all_issues: list[Issue] = []
    scanned = 0
    try:
        file_list = list(iter_files(args.paths))
    except FileNotFoundError as exc:
        print(f"Error: {exc}", file=sys.stderr)
        return 2

    for fp in file_list:
        try:
            text = fp.read_text(encoding="utf-8")
        except (UnicodeDecodeError, OSError):
            continue
        fmode = detect_file_mode(fp, text, args.mode)
        if not fmode:
            continue
        scanned += 1
        lines = text.splitlines()
        if fmode == "website":
            all_issues.extend(lint_website(fp, lines))
        else:
            all_issues.extend(lint_app(fp, lines))

    fails = sum(1 for i in all_issues if i.severity == "FAIL")
    warns = sum(1 for i in all_issues if i.severity == "WARN")
    status = "FAIL" if (fails > 0 or (args.strict and warns > 0)) else "PASS"

    if args.json:
        print(json.dumps({
            "status": status,
            "mode": args.mode,
            "files_scanned": scanned,
            "fails": fails,
            "warns": warns,
            "issues": [asdict(i) for i in all_issues],
        }, indent=2))
    else:
        print(f"grid-check lint [{status}] · mode={args.mode} · files={scanned} · fails={fails} · warns={warns}")
        for i in all_issues:
            print(f"  [{i.severity}] {i.rule} {i.file}:{i.line} — {i.message}")
            print(f"         fix: {i.fix}")

    return 0 if status == "PASS" else 1


def run_resolve(args: argparse.Namespace) -> int:
    try:
        res = resolve_coarse_fine(args.width, args.height, args.coarse, args.fine)
    except ValueError as exc:
        print(f"Error: {exc}", file=sys.stderr)
        return 2
    print(json.dumps(res, indent=2))
    return 0


def build_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(prog="grid_check.py", description="UI grid QA linter & visual grounding helper.")
    sub = p.add_subparsers(dest="cmd", required=True)

    lp = sub.add_parser("lint", help="Static code QA check for 8px/4px grid, icon=line-height, flex centering.")
    lp.add_argument("paths", nargs="+", help="Files or directories to check.")
    lp.add_argument("--mode", choices=["auto", "website", "app"], default="auto")
    lp.add_argument("--strict", action="store_true", help="Exit non-zero on WARN findings too.")
    lp.add_argument("--json", action="store_true", help="Emit JSON report.")

    op = sub.add_parser("overlay", help="Draw 8x8 coarse-to-fine, single-pass, or Set-of-Mark overlays on screenshots.")
    op.add_argument("image", help="Input screenshot path.")
    op.add_argument("-o", "--output", required=True, help="Output annotated image path.")
    op.add_argument("--mode", choices=["coarse", "fine", "single", "som"], required=True)
    op.add_argument("--cell", help="Step-1 cell or span for --mode fine (e.g. C4 or C4:D5).")
    op.add_argument("--short-side", type=int, default=512, help="Target short edge (px) for --mode fine (default: 512).")
    op.add_argument("--size", default="1280x800", help="Target bounds for --mode single (e.g. 1024x768 or 1280x800).")
    op.add_argument("--step", type=int, default=80, help="Grid line interval in px for --mode single (recommended 50-100).")
    op.add_argument("--opacity", type=float, default=None, help="Grid line opacity (defaults: 0.45 for 8x8, 0.30 for single).")
    op.add_argument("--boxes", help="JSON path of bounding boxes for --mode som.")

    rp = sub.add_parser("resolve", help="Map Step-1 coarse cell + Step-2 fine cell back to original image pixels.")
    rp.add_argument("--width", type=int, required=True)
    rp.add_argument("--height", type=int, required=True)
    rp.add_argument("--coarse", required=True, help="Step-1 cell or span (e.g. C4 or C4:D5).")
    rp.add_argument("--fine", required=True, help="Step-2 cell or span (e.g. E3).")

    return p


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    if args.cmd == "lint":
        return run_lint(args)
    if args.cmd == "overlay":
        try:
            return run_overlay(args)
        except (ValueError, RuntimeError, OSError, KeyError, TypeError, json.JSONDecodeError) as exc:
            print(f"Error: {exc}", file=sys.stderr)
            return 2
    if args.cmd == "resolve":
        return run_resolve(args)
    return 2


if __name__ == "__main__":
    sys.exit(main())
