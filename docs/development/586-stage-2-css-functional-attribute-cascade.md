# Stage 586 — Functional attribute specificity cascade

## Goal
Verify specificity from functional pseudo-classes containing attribute selectors interacts correctly with competing direct selectors in the cascade.

## Scope
- `:is()` and `:not()` maximum argument specificity.
- `:where()` zero specificity.
- `:has()` relative-branch specificity.
- Competing ID/class/type/attribute selectors and source order.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed functional pseudo specificity and cascade comparison ordering.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSFunctionalAttributeSpecificityCascade` in root `css_test.go` for `:is()`, `:not()`, `:where()`, and `:has()` attribute selectors against direct type/class selectors.
- [x] Asserted max-ID specificity, zeroing, source-order tie resolution, and `:has()` relative-branch specificity.
- [x] No production change indicated; existing functional specificity and cascade ordering satisfy these cases.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 587.

## Acceptance
- `:is()` / `:not()` use maximum argument specificity in cascade comparisons.
- `:where()` remains zero-specificity.
- `:has()` uses maximum relative-branch specificity.
- Source order resolves only equal cascade priority/specificity.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50450952544](https://github.com/jilieryuyi/go-headless/actions/runs/50450952544): queued.
- CSS relative-selector Fuzz [50450952451](https://github.com/jilieryuyi/go-headless/actions/runs/50450952451): queued.
- Exact-head validation remains pending; CI delay does not block Stage 587.
