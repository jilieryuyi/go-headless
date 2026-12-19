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
- [ ] Add relative-selector comment boundary and empty-branch tests.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 530.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
