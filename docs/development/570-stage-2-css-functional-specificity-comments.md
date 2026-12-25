# Stage 570 — Functional selector specificity with comments

## Goal
Prove CSS comments do not affect the specificity rules of functional selector pseudo-classes.

## Scope
- `:is()` and `:not()` use the maximum specificity among their surviving selector arguments.
- `:where()` contributes zero specificity regardless of its arguments.
- Comments containing commas or pseudo-like text do not affect branch selection or specificity.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed specificity calculation for normalized functional selector arguments.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSFunctionalSelectorSpecificityWithComments` in root `css_test.go` for `:is()`, `:not()`, and `:where()` with comment-contained pseudo-like fragments.
- [x] Asserted maximum argument specificity for `:is()` / `:not()`, zero specificity for `:where()`, and matching behavior.
- [x] No production change indicated; existing normalized specificity handling covers the tested cases.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 571.

## Acceptance
- Comment insertion does not change `:is()` / `:not()` maximum argument specificity.
- `:where()` remains zero-specificity.
- Tests remain colocated in `css_test.go`.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50449661315](https://github.com/jilieryuyi/go-headless/actions/runs/50449661315): queued.
- CSS relative-selector Fuzz [50449661450](https://github.com/jilieryuyi/go-headless/actions/runs/50449661450): queued.
- Exact-head validation remains pending; CI delay does not block Stage 571.
