# grid-check

- UI alignment and anti-AI-slop QA plugin enforcing 8px/4px grid spacing, `icon == line-height` parity, flex centering, and restrained technical color palettes.
- Keep `rules/AGENTS.md`, `scripts/grid_check.py`, `scripts/dom_audit.js`, and all 3 skills (`grid-check`, `grid-website`, `grid-app`) in sync.
- Verify changes: `python3 -m unittest discover -s tests` and run `python3 scripts/grid_check.py lint` on any touched UI fixtures.
