## Stage 3xzzc — Verify CursivePos pair-match state is transactional (2026-12-27)

- [x] Extend the mid-lookup Anchor format-2 failure regression to pass a caller-owned `matchedCursivePairs` map.
- [x] Seed the map with a pre-existing pair key and assert it remains unchanged when a later CursivePos pair fails.
- [x] Keep the regression in the existing `font_test.go`; no new test file.
- [x] User-reported full local validation: `go test ./... -json -timeout=300s` passed.

**Status:** COMPLETED — REGRESSION TEST COMMITTED; USER-REPORTED FULL LOCAL TEST SUITE PASSED.

**Evidence:** The test uses the public CursivePos wrapper and an invalid format-2 exit anchor on a later pair, after an earlier pair can be staged. It asserts both the complete cluster slice and caller-owned pair-match map remain unchanged after the error. Test commit: `b50cc9c2c47da32d329b74df3e03295432bbc5ff`. User-reported validation: `go test ./... -json -timeout=300s` passed on 2026-12-27. CI is excluded.

**Acceptance:** CursivePos returns an error without committing either cluster offsets or pair-match bookkeeping from earlier pairs; focused and full local test suites pass.

## Stage 3xzzb — Preserve atomicity when GPOS Anchor format 2 fails mid-lookup (2026-12-27)

- [x] Add a MarkToLigature regression where an earlier mark can attach before a later mark's invalid format-2 point is encountered.
- [x] Add a MarkToMark regression where a later parent-mark anchor fails after an earlier attachment has been staged.
- [x] Add a CursivePos regression where the second pair's invalid exit point follows a successfully staged first pair.
- [x] Assert each public wrapper leaves the complete original cluster slice unchanged on error.
- [x] Stage and commit MarkToLigature/MarkToMark occurrence-match maps only after successful positioning.

# Next phase — OpenType shaping conformance and real-font integration

## Stage 4a — Establish a reproducible real-font shaping baseline (IN_PROGRESS)

- [x] Inventory existing font fixtures and their redistribution licenses: no standalone TTF/OTF/WOFF fixtures were present in the repository tree; selected upstream Go Regular from `golang.org/x/image/font/gofont/goregular` with its BSD-style font notice.
- [x] Expand the initial real-font baseline from Go Regular to 12 redistributable Go Fonts family variants, exercising the same parser/cmap/metrics/shaping/rasterization assertions across regular, bold, italic, medium, monospace, and small-caps designs.
- [ ] Add independently licensed fixtures with GSUB/GPOS script-language selection, pair positioning, mark attachment, cursive positioning, and variable-font metrics.
- [x] Add real-font integration assertions to the existing `font_test.go`; no per-feature test file.
- [ ] Add independently verified expected glyph sequences and positioning for complex OpenType shaping cases.
- [x] Document Go Fonts family fixture provenance, the baseline coverage, and the complex-shaping limitations in `development/p1-font-shaping-metrics-contract.md`.
- [ ] Run focused font tests and obtain a user-reported full-suite pass after the expanded 12-font family regression.

**Status:** IN_PROGRESS — 12-FONT FAMILY REGRESSION COMMITTED; VALIDATION OF THIS EXPANSION AND COMPLEX-SHAPING FIXTURES REMAIN.

**Rationale:** Repository inventory found no standalone font files. The baseline has been expanded to exercise 12 redistributable Go Fonts family variants through a pinned test dependency, covering real SFNT parsing, cmap, metrics, shaping, and rasterization without checking binary fonts into the repository. It deliberately does not claim broad GSUB/GPOS conformance; independently licensed shaping fixtures are still required.

**Prior validation evidence:** User reported `go test ./... -json -timeout=300s` passed after the initial single-font baseline and dependency updates. The later expansion to 12 family variants requires a fresh local run. This is user-reported local validation, not a test run performed through GitHub tooling. CI remains excluded.

**Acceptance:** The baseline real-font regression and fixture provenance are committed; follow-up licensed fonts exercise implemented GSUB/GPOS features with documented expected glyph output and positioning; focused tests and the full local suite pass.
