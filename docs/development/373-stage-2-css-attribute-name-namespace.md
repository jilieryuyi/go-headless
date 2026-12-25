# Stage 373 — Namespace-sensitive CSS attribute-name matching

## Goal

Apply HTML's ASCII case-insensitive attribute-name matching only to HTML namespace elements. Foreign-content elements (including SVG and MathML) use case-sensitive attribute-name matching, consistent with their XML-derived attribute semantics.

## Planned changes

- Audit the CSS attribute selector matcher and preserve HTML behavior for empty-namespace HTML nodes.
- Match attribute names exactly on non-empty namespace nodes.
- Keep attribute value matching and explicit selector value flags (`i` / `s`) unchanged.
- Add colocated direct-DOM regressions for HTML, SVG, and MathML attributes whose names differ only by ASCII case.
- Run exact-head CI; CI failures or queued platforms do not block Stage 374.

## Progress

- [x] Inspect `matchesCSSAttributeSelector`; identify unconditional ASCII-folding of attribute names.
- [x] Scope ASCII-insensitive attribute-name matching to HTML namespace nodes; foreign namespace nodes compare exact attribute names (`ffdef31`).
- [x] Add colocated HTML / SVG / MathML attribute-name case regressions in `css_test.go` (`cf79762`).
- [x] Exact-head Go CI [50331040149](https://github.com/jilieryuyi/go-headless/actions/runs/50331040149): Ubuntu and Windows passed `go test ./...` and `go vet ./...`; macOS remains queued. CSS Fuzz run [50331040326](https://github.com/jilieryuyi/go-headless/actions/runs/50331040326) is in progress. CI does not block Stage 374.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; UBUNTU/WINDOWS VALIDATED; MACOS QUEUED.
