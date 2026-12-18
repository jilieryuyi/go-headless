# Stage 362 — Contenteditable across foreign-content HTML integration points

## Goal

Validate that CSS `:read-only` / `:read-write` contenteditable matching follows HTML namespace semantics across SVG and MathML HTML integration points.

## Findings and changes

- Added `TestCSSContentEditableAcrossForeignContentHTMLIntegrationPoints` to `css_editability_test.go`, keeping editability regressions with the same module's tests.
- Covered HTML descendants parsed at SVG `foreignObject` and MathML `annotation-xml encoding="text/html"` integration points.
- Verified foreign SVG/MathML ancestor `contenteditable` attributes do not make HTML descendants editable.
- Verified HTML editing hosts inside integration points, inherited descendants, nested `contenteditable=false/true` boundaries, and inheritance from an outer HTML host through SVG foreign content.
- Existing native input/textarea editability coverage remains colocated in `css_editability_test.go`; no production defect was demonstrated, so this stage changes tests only.

## Plan and progress

- [x] Refresh main, roadmap, implementation, related tests, and Actions.
- [x] Audit SVG and MathML HTML integration-point coverage.
- [x] Add focused regression coverage in `css_editability_test.go`.
- [x] Verify foreign namespace attributes remain ignored and HTML integration-point descendants use HTML editability rules.
- [x] Verify inherited, false, and nested true editability boundaries.
- [x] Consolidate Stage 361's namespace regression into `css_editability_test.go`, removing it from the unrelated validity-container test file.
- [x] Correct the standalone SVG/MathML expectation: foreign elements do not become `:read-write` merely from a literal foreign-namespace attribute.
- [x] Update the development plan, roadmap, and stage record.
- [ ] Local Go tests and vet unavailable in this session; corrected exact-head GitHub Actions pending.

## Validation

- Local `go test ./...` and `go vet ./...` were not run because no checked-out Go workspace is available in this session.
- Corrected exact-head run [50324769606](https://github.com/jilieryuyi/go-headless/actions/runs/50324769606): Ubuntu and Windows both fail in the same 10 existing disabled-state / constraint-validity tests. The earlier Stage 361 namespace assertion no longer appears in the failure list. macOS remains queued. Stage 362 is not accepted until three-platform validation completes.

## Status

REGRESSION TESTS COMMITTED; STALE STAGE 361 ASSERTION CORRECTED; FULL CI STILL FAILS ON 10 OTHER EXISTING CSS STATE/VALIDITY TESTS; MACOS PENDING; NOT ACCEPTED.
