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