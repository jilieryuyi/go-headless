# Stage 639 — Document-root structural pseudo-classes through functional selectors

**Status: IMPLEMENTED; GO TESTS/VET PASSED; CSS FUZZ PENDING**

## Goal
Validate `:root` and its composition with other structural pseudo-classes through `:is()`, `:where()`, and `:not()` across document matching, serialization, and the cascade. Existing boundary tests exercise the matcher directly; this stage covers the full stylesheet pipeline.

## Plan
- [x] Added `TestCSSRootPseudoFunctionalSelectorsAndCascade` in root `css_test.go`.
- [x] Verified the document element matches `:root` and `:root:first-child`, while the body does not.
- [x] Covered nested root selectors through `:is()`, `:where()`, and `:not()`.
- [x] Asserted selector match sets, specificity, and serialization round-trip.
- [x] Verified computed-style cascade respects zero-specificity `:where()` and maximum-branch `:is()` / `:not()`.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 640.

## Implementation
- Test commit: `e1ae118d020799154fdebce6e71fb0c6baa2a928`.
- No production change was required; the existing document-root matching and functional selector specificity paths are covered end-to-end.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.


## Validation update

- Go tests and `go vet` passed on Ubuntu, Windows, and macOS for test commit `e1ae118d020799154fdebce6e71fb0c6baa2a928` (workflow run `50460096868`).
- CSS relative-selector fuzz for this commit remained in progress at the last check.
