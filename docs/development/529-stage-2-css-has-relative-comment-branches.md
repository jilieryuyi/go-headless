# Stage 529 — Comments and empty branches in :has() relative selector lists

## Goal
Verify comment removal preserves leading relative combinators in `:has()` and comment-only branches are rejected by its unforgiving relative selector-list parser.

## Scope
- Cover comments immediately before/after leading descendant, child, adjacent-sibling, and general-sibling relative branches.
- Cover comments mixed with whitespace around leading combinators.
- Verify comment-only and whitespace-plus-comment branches invalidate the entire `:has()` argument.
- Cover nested forgiving `:is()` inside a valid `:has()` branch.
- Keep tests in root `css_test.go`; modify production code only for a demonstrated defect.

## Progress
- [x] Inspected `parseCSSRelativeSelectorList` and the `:has()` normalization call site.
- [x] Added valid relative-selector cases with comments around leading `>`, `+`, and `~` combinators and descendant branches.
- [x] Added nested forgiving `:is()` coverage inside `:has()`.
- [x] Added rejection cases for leading, middle, trailing, and sole comment-only branches.
- [x] No production-code defect demonstrated; production code remains unchanged.
- [x] Exact-commit Go run [4541](https://github.com/jilieryuyi/go-headless/actions/runs/50442462539) was queued at last check.
- [x] Exact-commit CSS Fuzz run [748](https://github.com/jilieryuyi/go-headless/actions/runs/50442462553) was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; run vet where available.

## Status
IMPLEMENTED; VALIDATION PENDING.
