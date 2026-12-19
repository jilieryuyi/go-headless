# Stage 638 — Structural selector matching and functional-pseudo cascade integration

**Status: PLANNED**

## Goal
Exercise the full selector-to-cascade path when structural element selectors are nested inside `:has()`, `:is()`, `:where()`, and `:not()`. Existing tests cover their specificity arithmetic separately; this stage verifies matching, specificity, round-trip stability, and computed styles together.

## Plan
- [ ] Add colocated regression test(s) in root `css_test.go`.
- [ ] Build a sibling list with matching and non-matching descendants and structural positions.
- [ ] Cover nested `:has()` under `:where()`, `:is()`, and `:not()`, including direct-child relative selectors.
- [ ] Assert match sets and specificity for each selector.
- [ ] Verify serialization round-trip preserves match sets and specificity.
- [ ] Verify computed-style cascade distinguishes zero-specificity `:where()` from maximum-branch `:is()` / `:not()`.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 639.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
