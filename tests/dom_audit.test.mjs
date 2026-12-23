import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const require = createRequire(import.meta.url);
const domJsPath = fileURLToPath(new URL('../scripts/dom_audit.js', import.meta.url));
const { auditGrid } = require(domJsPath);

function mkEl(tag, rect, cs, opts = {}) {
  return {
    tagName: tag.toUpperCase(),
    id: opts.id || '',
    className: opts.className || '',
    textContent: opts.textContent || '',
    children: [],
    childNodes: [],
    parentElement: null,
    _cs: Object.assign(
      {
        display: 'block',
        visibility: 'visible',
        opacity: '1',
        flexDirection: 'row',
        alignItems: 'stretch',
        lineHeight: '20px',
        fontSize: '14px',
        paddingTop: '0px',
        paddingRight: '0px',
        paddingBottom: '0px',
        paddingLeft: '0px',
        marginTop: '0px',
        marginRight: '0px',
        marginBottom: '0px',
        marginLeft: '0px',
        gap: '0px',
        columnGap: '0px',
        gridTemplateColumns: 'none',
      },
      cs,
    ),
    getBoundingClientRect: () => ({
      left: rect.x,
      top: rect.y,
      right: rect.x + rect.w,
      bottom: rect.y + rect.h,
      width: rect.w,
      height: rect.h,
    }),
    getAttribute: (k) => (opts.attrs || {})[k] || null,
  };
}

function attach(parent, child) {
  child.parentElement = parent;
  parent.children.push(child);
  return child;
}

test('dom_audit.js runtime detects misalignment/off-grid spacing and ignores stacked cards & sr-only labels', () => {
  const okBtn = mkEl(
    'button',
    { x: 16, y: 16, w: 120, h: 40 },
    { display: 'inline-flex', alignItems: 'center', columnGap: '8px', paddingLeft: '16px' },
    { id: 'okBtn', textContent: 'Save' },
  );
  const okIcon = attach(okBtn, mkEl('svg', { x: 32, y: 26, w: 20, h: 20 }, {}));
  attach(okBtn, mkEl('span', { x: 60, y: 26, w: 40, h: 20 }, { lineHeight: '20px' }, { textContent: 'Save' }));

  const badBtn = mkEl(
    'button',
    { x: 16, y: 80, w: 120, h: 40 },
    { display: 'flex', alignItems: 'flex-start', columnGap: '5px', paddingLeft: '13px' },
    { id: 'badBtn', textContent: 'Edit' },
  );
  const badIcon = attach(badBtn, mkEl('svg', { x: 29, y: 82, w: 14, h: 14 }, {}));
  attach(badBtn, mkEl('span', { x: 48, y: 90, w: 40, h: 24 }, { lineHeight: '24px' }, { textContent: 'Edit' }));

  const card = mkEl(
    'div',
    { x: 200, y: 16, w: 160, h: 100 },
    { display: 'flex', flexDirection: 'column', alignItems: 'flex-start', gap: '8px' },
    { id: 'card', textContent: 'Title' },
  );
  const cardIcon = attach(card, mkEl('svg', { x: 200, y: 16, w: 24, h: 24 }, {}));
  attach(card, mkEl('span', { x: 200, y: 48, w: 120, h: 48 }, { lineHeight: '24px' }, { textContent: 'Title' }));

  const srBtn = mkEl(
    'button',
    { x: 400, y: 16, w: 44, h: 44 },
    { display: 'inline-flex', alignItems: 'center' },
    { id: 'srBtn', textContent: 'Close' },
  );
  const srIcon = attach(srBtn, mkEl('svg', { x: 412, y: 28, w: 20, h: 20 }, {}));
  attach(
    srBtn,
    mkEl('span', { x: 412, y: 28, w: 1, h: 1 }, { clip: 'rect(0px, 0px, 0px, 0px)' }, { textContent: 'Close' }),
  );

  globalThis.window = { innerWidth: 1280, innerHeight: 800, devicePixelRatio: 2 };
  globalThis.getComputedStyle = (el) => el._cs;
  globalThis.document = {
    querySelectorAll: (sel) => {
      if (sel.includes('svg')) return [okIcon, badIcon, cardIcon, srIcon];
      return [okBtn, badBtn, srBtn];
    },
  };

  const res = auditGrid();
  const bySel = (s) => res.issues.filter((i) => i.selector === s).map((i) => i.rule);
  assert.deepEqual(bySel('#okBtn'), []);
  assert.deepEqual(bySel('#card'), []);
  assert.deepEqual(bySel('#srBtn'), []);

  const badRules = new Set(bySel('#badBtn'));
  for (const r of [
    'G04-MISSING-FLEX-CENTER',
    'G04-VERTICAL-CENTER-DRIFT',
    'G03-ICON-LINEHEIGHT-MISMATCH',
    'G01-OFF-GRID-SPACING',
  ]) {
    assert.ok(badRules.has(r), `Missing ${r} on #badBtn: ${JSON.stringify([...badRules])}`);
  }
  assert.equal(res.viewport.devicePixelRatio, 2);
  assert.equal(res.somBoxes.length, 3);
});
