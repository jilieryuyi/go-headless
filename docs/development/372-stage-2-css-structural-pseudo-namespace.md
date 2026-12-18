# Stage 372 — Namespace-aware CSS structural type counting

## Goal

Ensure `:first-of-type`, `:last-of-type`, and `:only-of-type` count siblings by expanded element type (namespace plus local name), rather than local name alone. Foreign SVG / MathML elements with the same local name must not change an HTML element's of-type position, and HTML integration-point descendants must retain normal HTML behavior.

## Planned changes

- Compare namespace as well as ASCII-case-insensitive local name when counting siblings for `*-of-type` structural pseudo-classes.
- Keep `:first-child`, `:last-child`, and `:only-child` namespace-agnostic because they count all element siblings.
- Add colocated SVG / MathML mixed-namespace sibling regressions in the structural selector test module.
- Include positive controls for same-namespace HTML siblings and HTML descendants at SVG / MathML integration points.

## Progress

- [x] Inspect `matchesCSSStructuralPseudo` and identify local-name-only sibling counting for `*-of-type`.
- [x] Update `matchesCSSStructuralPseudo` so `*-of-type` sibling counting compares namespace and local name (`acd35e7`).
- [x] Add direct DOM regressions for SVG, MathML, and HTML siblings in `css_test.go` (`04b6301`).
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [x] Exact-head run [50330362981](https://github.com/jilieryuyi/go-headless/actions/runs/50330362981): Ubuntu and Windows passed `go test ./...` and `go vet ./...`; macOS remains queued.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Validation notes

- Initial run [50330104550](https://github.com/jilieryuyi/go-headless/actions/runs/50330104550) found two incorrect negative expectations in the test: a sole SVG type and a sole MathML type correctly match `:only-of-type` / `:first-of-type`. The negative assertions were corrected in `506d654`.
- Corrected exact-head run [50330362981](https://github.com/jilieryuyi/go-headless/actions/runs/50330362981) is running on Windows and queued on Ubuntu/macOS. CSS fuzz workflow [50330362860](https://github.com/jilieryuyi/go-headless/actions/runs/50330362860) is also running.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; TEST EXPECTATIONS CORRECTED; EXACT-HEAD CI IN PROGRESS.
