# Stage 637 — Namespace-aware first/last/only-of-type structural selectors

**Status: IMPLEMENTED; GO TESTS/VET PASSED; CSS FUZZ PENDING**

## Goal
Verify the non-nth structural `of-type` pseudo-classes count siblings by both local element name and namespace, rather than merging HTML, SVG, and MathML elements that share a local name.

## Plan
- [x] Added `TestCSSNamespaceStructuralOfTypePseudoClasses` in root `css_test.go`.
- [x] Built interleaved HTML, SVG, and MathML siblings sharing the same local name.
- [x] Asserted `:first-of-type`, `:last-of-type`, and `:only-of-type` independently per namespace.
- [x] Verified namespace-prefixed selectors, specificity, serialization round-trip, and computed-style application.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 638.

## Implementation
- Test commit: `2ec0e439c2e99be031a109972f6c2b50af46d54c`.
- No production change was required; structural `of-type` matching already compares sibling namespaces.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.


## Test expectation refinement

- The first CI run showed that an unprefixed type selector with no default namespace declaration intentionally matches elements across namespaces; structural `of-type` indexing is still maintained independently per namespace.
- Updated the test's expected match sets: unprefixed `rect:first-of-type` and `rect:last-of-type` match the first/last rect in each namespace, while prefixed selectors remain isolated to their declared namespace.
- Test refinement commit: `fd2487d907f3539fabb66b713535e1de59bf1559`.


## Validation update

- Go tests and `go vet` passed on Ubuntu, Windows, and macOS for cumulative test commit `fd2487d907f3539fabb66b713535e1de59bf1559` (workflow run `50459426196`).
- CSS relative-selector fuzz workflow for this commit remained in progress at the last check.
