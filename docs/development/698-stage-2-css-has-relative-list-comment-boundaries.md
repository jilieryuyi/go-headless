# Stage 698 — Mixed :has() branch comment and whitespace boundaries

**Status: IN PROGRESS**

## Context

Stage 697 covers forgiving nested `:is()` alternatives inside mixed adjacent/general-sibling relative branches. This increment audits comment removal and whitespace handling at the boundaries between `:has()` branches, leading combinators, and nested functional alternatives.

## Scope and acceptance criteria

- [ ] Cover comments immediately around commas and leading relative combinators, including comments adjacent to tokens without intervening whitespace.
- [ ] Cover comments inside nested forgiving `:is()` arguments without changing which alternatives survive.
- [ ] Verify adjacent- and general-sibling matching, selector serialization round-trip/idempotence, and specificity stability.
- [ ] Keep regressions in root `css_test.go`; change `css.go` only if a reproducible defect appears.
- [ ] Record exact-head Go test/vet and bounded CSS fuzz independently.

## Implementation plan

1. Inspect `splitCSS`, `tokenizeCSSSelector`, `findCSSFunctionEnd`, and `parseCSSRelativeSelectorList` comment handling.
2. Add a compact regression to root `css_test.go` using equivalent comment-heavy and comment-free selectors.
3. Verify matching, specificity, and normalized serialization.
4. Record exact-head CI results and continue without waiting for unrelated workflows.

## Progress

- [x] Stage scope recorded before implementation.
- [x] Added `TestCSSHasRelativeListCommentBoundaries` to root `css_test.go` (test commit `6b2deaaf05179ef51d0a2423f3ada321f23059f3`).
- [x] Source audit found comments are skipped by `splitCSS` / `tokenizeCSSSelector` and function scanning; no production change made before verification.
- [x] Exact-head Go test/vet passed on Ubuntu, macOS, and Windows in run `50470339827`.
- [x] Bounded CSS relative-selector fuzz passed in run `50470339834`.
- [x] Stage accepted.
