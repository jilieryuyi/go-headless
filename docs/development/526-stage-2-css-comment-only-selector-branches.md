# Stage 526 — Comment-only branches in forgiving and unforgiving selector lists

## Goal
Lock down how comments-only and whitespace-plus-comment branches are treated in forgiving selector lists versus unforgiving functional selector lists.

## Scope
- Verify forgiving selector lists discard comment-only branches but preserve valid branches before and after them.
- Verify unforgiving selector lists reject comment-only branches even when the branch contains comment text and whitespace.
- Cover leading, trailing, and consecutive comment-only branches.
- Keep regression tests in root `css_test.go` beside selector-list parser tests.
- Modify production code only if the existing parser violates its current forgiving/unforgiving contract.

## Progress
- [x] Inspected `parseSelectorList` and `parseCSSUnforgivingSelectorList` branch handling.
- [x] Added forgiving-list coverage for leading, middle, consecutive, and trailing comment-only branches.
- [x] Added unforgiving-list rejection coverage for comment-only branches at multiple positions.
- [x] Confirmed the existing parser behavior matches the forgiving/unforgiving contract; no production change was needed.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit CI; continue regardless of CI queue/failure.

## Status
IMPLEMENTED; VALIDATION PENDING.
