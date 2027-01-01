# Stage 573 — Functional namespace selector comments

## Goal
Verify comment-bearing attribute namespace selectors retain namespace bindings and matching behavior inside functional pseudo-class arguments and `:has()` relative branches.

## Scope
- Comment-bearing qualified attributes inside `:is()`, `:where()`, and `:not()`.
- Comment-bearing qualified attributes inside nth-child `of` selector lists.
- Comment-bearing qualified attributes inside `:has()` relative selectors.
- Verify namespace bindings are inherited and specificity/matching are unchanged.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed existing namespace propagation through functional selectors and relative selectors.
- [x] Archived this plan before implementation.
- [x] Verified existing `TestCSSFunctionalNamespaceCommentBoundariesPreserveNestedBindings` covers namespace attributes in `:is()`, `:where()`, `:not()`, nth-child `of`, and `:has()` contexts.
- [x] Added `TestCSSFunctionalNamespaceCommentSpecificity` in root `css_test.go` to assert expected specificity through these nested forms.
- [x] No production change indicated; existing namespace binding propagation and comment normalization are correct for these cases.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 574.

## Acceptance
- Namespaced attributes match correctly in each nested functional context.
- Namespace maps propagate through `:has()` and selector-list pseudo-classes.
- Comment placement does not alter matching or specificity.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50449893709](https://github.com/jilieryuyi/go-headless/actions/runs/50449893709): queued.
- CSS relative-selector Fuzz [50449893703](https://github.com/jilieryuyi/go-headless/actions/runs/50449893703): queued.
- Exact-head validation remains pending; CI delay does not block Stage 574.
