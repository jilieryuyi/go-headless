# Stage 403 — CSS document ordering, inline declarations, and mixed namespaces

## Goal

Exercise the integration boundary between stylesheet collection, namespace-aware element matching, inline declarations, specificity, and importance in computed styles.

## Planned changes

- Verify style elements are collected in document traversal order even when they appear outside the head; confirm the last equal-specificity matching rule wins.
- Verify inline style declarations participate in the same cascade: normal inline declarations beat normal stylesheet declarations, stylesheet `!important` beats inline normal, and inline `!important` wins against stylesheet important declarations.
- Verify namespace-qualified SVG and MathML element selectors coexist in one stylesheet and do not cross-match.
- Verify mixed namespace selectors remain subject to specificity and source-order rules.
- Keep all CSS tests in root `css_test.go`; audit existing coverage to avoid duplicate test declarations.

## Progress

- [x] Audit `collectCSSRules`, `computeNodeStyleCached`, and `applyCandidate`: style elements are walked in document order; inline declarations are candidates with inline specificity; importance is compared before specificity.
- [ ] Add focused integration regression tests for style element placement/order, inline style cascade and !important, and SVG/MathML namespace isolation.
- [ ] Fix any implementation defect exposed by the new tests.
- [ ] Record exact-head Go CI and CSS fuzz status; local Go test/vet evidence must be stated separately. CI does not block Stage 404.

## Status

IN PROGRESS.
