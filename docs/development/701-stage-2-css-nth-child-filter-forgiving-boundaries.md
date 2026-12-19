# Stage 701 — Unforgiving :nth-child(of ...) filter lists with nested forgiving functions

**Status: IN PROGRESS**

## Context

The `:nth-child(An+B of selector-list)` filter is an unforgiving selector list, while nested `:is()` and `:where()` arguments remain forgiving and nested `:not()` arguments remain unforgiving. This stage tests the boundaries together inside a relational `:has()` selector.

## Scope and acceptance criteria

- [ ] Verify a valid `:nth-child(of ...)` filter keeps a nested forgiving `:is()` alternative after discarding an invalid inner branch.
- [ ] Verify a malformed nested `:not()` list invalidates the complete `:nth-child(of ...)` selector and enclosing `:has()`.
- [ ] Verify matching and specificity for a valid mixed filter list.
- [ ] Verify serialization round-trip/idempotence for the valid selector.
- [ ] Keep regressions in root `css_test.go`; change `css.go` only for a demonstrated defect.
- [ ] Track exact-head Go test/vet and bounded CSS fuzz independently.

## Implementation plan

1. Inspect `splitCSSNthOfArgument`, `parseCSSUnforgivingSelectorList`, and nested functional normalization.
2. Add paired valid/invalid fixtures to root `css_test.go`.
3. Verify matching, specificity, and serialization.
4. Run exact-head Go test/vet and CSS fuzz independently; continue development if CI is delayed.
5. Update total plan, roadmap, and this record with exact outcomes.

## Progress

- [x] Stage scope recorded before implementation.
- [x] Added `TestCSSNthChildOfFilterPreservesNestedForgivingBoundariesInHas` to root `css_test.go` (test commit `9c790f8023e2ea2af5fa58593e82f2a276c00580`).
- [x] Source audit confirmed outer `of` filters use `parseCSSUnforgivingSelectorList`, nested `:is()` uses forgiving parsing, and nested `:not()` uses unforgiving parsing; no production change made before verification.
- [ ] Exact-head Go test/vet and CSS fuzz results recorded.
- [ ] Stage accepted.
