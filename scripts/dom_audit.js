/**
 * dom_audit.js - Live browser DOM audit for grid-website + Set-of-Mark (SoM) box exporter.
 * Paste into Chrome DevTools or run via Playwright `page.evaluate(...)`.
 * Zero dependencies.
 */
(function (root) {
  function parsePx(val) {
    if (!val || val === "normal" || val === "auto") return null;
    const n = parseFloat(val);
    return Number.isFinite(n) ? n : null;
  }

  function isOff4Grid(px) {
    if (px === null || px === 0) return false;
    const rounded = Math.round(Math.abs(px));
    return rounded > 0 && rounded % 4 !== 0;
  }

  function isVisible(el) {
    const cs = getComputedStyle(el);
    if (cs.display === "none" || cs.visibility === "hidden" || parseFloat(cs.opacity) === 0) return false;
    if (cs.clip === "rect(0px, 0px, 0px, 0px)" || cs.clipPath === "inset(50%)") return false;
    const r = el.getBoundingClientRect();
    // Exclude visually hidden 1x1 .sr-only elements
    if (r.width <= 1 && r.height <= 1) return false;
    return r.width > 0 && r.height > 0;
  }

  function selectorOf(el) {
    if (el.id) return `#${el.id}`;
    const cls = typeof el.className === "string"
      ? el.className.trim().split(/\s+/).filter(Boolean).slice(0, 3).join(".")
      : "";
    return cls ? `${el.tagName.toLowerCase()}.${cls}` : el.tagName.toLowerCase();
  }

  function auditGrid(options = {}) {
    const centerTol = options.centerTolerancePx ?? 1.5;
    const sizeTol = options.sizeTolerancePx ?? 2.0;
    const issues = [];
    const somBoxes = [];
    const vw = window.innerWidth;
    const vh = window.innerHeight;
    const dpr = window.devicePixelRatio || 1;

    // 1. Audit horizontal icon + text containers
    const icons = Array.from(document.querySelectorAll("svg, img[data-icon], [data-icon], i[class*='icon']"));
    const seenContainers = new Set();

    for (const icon of icons) {
      if (!isVisible(icon)) continue;
      const ir = icon.getBoundingClientRect();
      if (ir.width > 64 || ir.height > 64) continue;
      const parent = icon.parentElement;
      if (!parent || seenContainers.has(parent) || !isVisible(parent)) continue;

      const textLabel = (parent.textContent || "").trim();
      if (!textLabel) continue;
      seenContainers.add(parent);

      const pcs = getComputedStyle(parent);
      const isFlex = pcs.display === "flex" || pcs.display === "inline-flex";
      const isRow = !(pcs.flexDirection || "row").startsWith("column");

      let textEl = Array.from(parent.children || []).find(
        (ch) => ch !== icon && isVisible(ch) && (ch.textContent || "").trim().length > 0
      );
      let tr = null;
      let tcs = pcs;
      if (textEl) {
        tr = textEl.getBoundingClientRect();
        tcs = getComputedStyle(textEl);
      } else if (typeof document.createRange === "function") {
        const range = document.createRange();
        const textNode = Array.from(parent.childNodes || []).find(
          (n) => n.nodeType === 3 && (n.textContent || "").trim()
        );
        if (textNode) {
          range.selectNodeContents(textNode);
          tr = range.getBoundingClientRect();
        }
      }
      if (!tr || tr.height === 0) continue;

      // Require vertical overlap AND horizontal side-by-side placement (skip stacked cards)
      const verticalOverlap = ir.bottom > tr.top && tr.bottom > ir.top;
      const sideBySide = ir.right <= tr.left + 4 || tr.right <= ir.left + 4;
      if (!verticalOverlap || !sideBySide) continue;

      const sel = selectorOf(parent);
      const dy = Math.abs((ir.top + ir.height / 2) - (tr.top + tr.height / 2));
      const lh = parsePx(tcs.lineHeight) ?? Math.round((parsePx(tcs.fontSize) || 16) * 1.4);

      if (!isFlex || (isRow && pcs.alignItems !== "center")) {
        issues.push({
          rule: "G04-MISSING-FLEX-CENTER",
          severity: "FAIL",
          selector: sel,
          message: `Icon+text container uses display:${pcs.display}, align-items:${pcs.alignItems}.`,
          fix: "Use display: inline-flex; align-items: center;",
        });
      }
      if (dy > centerTol) {
        issues.push({
          rule: "G04-VERTICAL-CENTER-DRIFT",
          severity: "FAIL",
          selector: sel,
          message: `Rendered icon/text vertical center drift is ${dy.toFixed(1)}px (> ${centerTol}px).`,
          fix: "Match icon height to text line-height and remove top/margin hacks.",
        });
      }
      if (Math.abs(ir.height - lh) > sizeTol) {
        issues.push({
          rule: "G03-ICON-LINEHEIGHT-MISMATCH",
          severity: "FAIL",
          selector: sel,
          message: `Icon height (${Math.round(ir.height)}px) != text line-height (${Math.round(lh)}px).`,
          fix: `Set icon box to ${Math.round(lh)}x${Math.round(lh)}px.`,
        });
      }
      const gap = parsePx(pcs.columnGap) ?? parsePx(pcs.gap);
      if (isOff4Grid(gap)) {
        issues.push({
          rule: "G01-OFF-GRID-SPACING",
          severity: "FAIL",
          selector: sel,
          message: `Icon-text gap (${Math.round(gap)}px) breaks the 4px sub-grid.`,
          fix: `Snap gap to ${Math.max(4, Math.round(gap / 4) * 4)}px.`,
        });
      }
    }

    // 2. Audit layout grids & computed padding/margin/gutter on primary containers
    const spacingProps = [
      "paddingTop", "paddingRight", "paddingBottom", "paddingLeft",
      "marginTop", "marginRight", "marginBottom", "marginLeft", "gap",
    ];
    const allEls = Array.from(
      document.querySelectorAll("main, section, header, nav, footer, button, a, [class*='grid']")
    );
    for (const el of allEls) {
      if (!isVisible(el)) continue;
      const cs = getComputedStyle(el);
      const sel = selectorOf(el);

      for (const prop of spacingProps) {
        const val = parsePx(cs[prop]);
        if (isOff4Grid(val)) {
          issues.push({
            rule: "G01-OFF-GRID-SPACING",
            severity: "FAIL",
            selector: sel,
            message: `Computed ${prop} (${Math.round(val)}px) breaks the 4px sub-grid.`,
            fix: `Snap ${prop} to ${Math.max(4, Math.round(val / 4) * 4)}px.`,
          });
          break; // report once per container to avoid flooding
        }
      }

      if (cs.display === "grid") {
        const cols = (cs.gridTemplateColumns || "").split(/\s+/).filter((t) => t && t !== "none").length;
        const gutter = parsePx(cs.columnGap) ?? parsePx(cs.gap) ?? 0;
        if (vw >= 1024 && cols > 4 && (cols !== 12 || (gutter > 0 && Math.round(gutter) !== 24 && Math.round(gutter) !== 32))) {
          issues.push({
            rule: "G06-LAYOUT-GRID-VIOLATION",
            severity: "WARN",
            selector: sel,
            message: `Desktop grid has ${cols} cols / ${Math.round(gutter)}px gutter; expected 12 columns / 24px gutter.`,
            fix: "Use 12-column grid with 24px gutter (`grid-cols-12 gap-6`).",
          });
        } else if (vw < 768 && cols > 2 && (cols !== 4 || (gutter > 0 && Math.round(gutter) !== 16 && Math.round(gutter) !== 24))) {
          issues.push({
            rule: "G06-LAYOUT-GRID-VIOLATION",
            severity: "WARN",
            selector: sel,
            message: `Mobile grid has ${cols} cols / ${Math.round(gutter)}px gutter; expected 4 columns / 16px gutter.`,
            fix: "Use 4-column grid with 16px gutter (`grid-cols-4 gap-4`).",
          });
        }
      }
    }

    // 3. Export Set-of-Mark (SoM) boxes for visible interactive elements inside viewport
    const interactive = Array.from(
      document.querySelectorAll("button, a[href], input, select, textarea, [role='button'], [role='tab']")
    );
    let id = 1;
    for (const el of interactive) {
      if (!isVisible(el)) continue;
      const r = el.getBoundingClientRect();
      if (r.bottom < 0 || r.top > vh || r.right < 0 || r.left > vw) continue;
      somBoxes.push({
        id: id++,
        x: Math.round(r.left),
        y: Math.round(r.top),
        w: Math.round(r.width),
        h: Math.round(r.height),
        tag: el.tagName.toLowerCase(),
        label: (el.getAttribute("aria-label") || el.textContent || "").trim().slice(0, 48),
      });
    }

    const fails = issues.filter((i) => i.severity === "FAIL").length;
    const warns = issues.filter((i) => i.severity === "WARN").length;
    return {
      viewport: { width: vw, height: vh, devicePixelRatio: dpr },
      summary: { status: fails > 0 ? "FAIL" : "PASS", fails, warns, somCount: somBoxes.length },
      issues,
      somBoxes,
    };
  }

  root.__gridCheckAudit = auditGrid;
  if (typeof module !== "undefined" && module.exports) {
    module.exports = { auditGrid };
  }
  return typeof window !== "undefined" && typeof document !== "undefined" ? auditGrid() : undefined;
})(typeof globalThis !== "undefined" ? globalThis : this);
