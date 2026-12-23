# grid-check

- UI alignment and anti-AI-slop QA plugin enforcing 8px/4px grid spacing, `icon == line-height` parity, flex centering, and restrained technical color palettes.
- Keep `rules/AGENTS.md`, `cmd/grid-check/` (Go zero-dep binary, auto-built via `scripts/grid-check`), `scripts/dom_audit.js`, and all 3 skills (`grid-check`, `grid-website`, `grid-app`) in sync.
- Verify changes: `go test ./...`, `bun test tests/dom_audit.test.mjs` (or `node --test tests/dom_audit.test.mjs`), and run `scripts/grid-check lint` on any touched UI fixtures.
