# Stage 205 — Nested pseudo-class specificity inside :has() branches

## Goal

Lock down CSS specificity composition for nested `:is()` and `:where()` inside a `:has()` relative-selector list, including maximum-branch selection and branch-order independence.

## Plan and progress

- [x] Inspect `cssCompoundSpecificity` and `maxCSSSelectorListSpecificityFromRelative`; confirm `:has()` delegates branch maximum calculation to selector specificity and `:where()` contributes zero.
- [x] Add focused table-driven regressions in root `css_test.go` for nested `:is()`, zero-specificity `:where()`, and reversed relative-branch order.
- [ ] Verify the focused test, full `go test ./...`, and `go vet ./...` on exact HEAD.
- [ ] Verify bounded relative-selector Fuzz and cross-platform CI; record failures without blocking subsequent work.

## Constraints

- Keep CSS selector tests and fuzz targets together in root `css_test.go`.
- Avoid production changes unless a regression demonstrates a real behavior defect.
- Do not mark validation complete based on a queued or in-progress job.
- CI is non-blocking for subsequent planned work.

## Implementation notes

The three cases assert the complete specificity tuple:
- `.target:has(> :where(#ignored), + :is(.choice, #winner))` contributes one ID and one class.
- `.target:has(> :where(#ignored), + .fallback)` contributes two classes and no ID.
- Reversing the nested pseudo branches preserves the first tuple.

Implementation commit: `c2f9b0f2f551a173105b977c76347a7bf7fcfbfe`.


## Initial validation tracking

- Exact-head implementation commit: `c2f9b0f2f551a173105b977c76347a7bf7fcfbfe`.
- The commit triggered Go and bounded CSS Fuzz workflows; fetch and record their exact results after completion.

- Go run [50278474112](https://github.com/jilieryuyi/go-headless/actions/runs/50278474112): Ubuntu and Windows full tests/vet passed; macOS remained queued at last check.
- Bounded CSS Fuzz run [50278474185](https://github.com/jilieryuyi/go-headless/actions/runs/50278474185): relative-selector fuzz step remained in progress at last check.


## Latest validation follow-up

- Go run [50278669214](https://github.com/jilieryuyi/go-headless/actions/runs/50278669214): Ubuntu and Windows jobs passed; macOS remained queued at latest check.
- Fuzz run [50278474185](https://github.com/jilieryuyi/go-headless/actions/runs/50278474185) completed successfully; all four bounded fuzz steps passed.
- macOS remains outstanding; do not mark Stage 205 complete.


## Updated validation status

- Fuzz run [50278474185](https://github.com/jilieryuyi/go-headless/actions/runs/50278474185) completed successfully with all bounded fuzz steps passing.
- Go run [50278669214](https://github.com/jilieryuyi/go-headless/actions/runs/50278669214): Ubuntu and Windows passed; macOS remained queued at latest check.
