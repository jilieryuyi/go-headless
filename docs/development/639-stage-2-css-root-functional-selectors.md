# Stage 639 — Document-root structural pseudo-classes through functional selectors

**Status: PLANNED**

## Goal
Validate `:root` and its composition with other structural pseudo-classes through `:is()`, `:where()`, and `:not()` across document matching, serialization, and the cascade. Existing boundary tests exercise the matcher directly; this stage covers the full stylesheet pipeline.

## Plan
- [ ] Add colocated regression coverage in root `css_test.go`.
- [ ] Verify the document element matches `:root` and `:root:first-child`, while ordinary descendants do not.
- [ ] Cover nested root selectors through `:is()`, `:where()`, and `:not()`.
- [ ] Assert selector match sets, specificity, and serialization round-trip.
- [ ] Verify computed-style cascade respects zero-specificity `:where()` and maximum-branch `:is()` / `:not()`.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 640.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
