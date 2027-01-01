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
- [x] Add three integration regressions in root `css_test.go` (`a220c86`): style element placement/order, inline normal/important cascade ranking, and SVG/MathML namespace isolation.
- [x] Cascade audit confirms importance is compared before specificity and inline declarations use inline specificity; namespace selector bindings are applied per stylesheet. No implementation defect was identified by the code audit; remote CI is pending.
- [ ] Record exact-head Go CI and CSS fuzz status; local Go test/vet have not been run in this environment. Go CI [50419298279](https://github.com/jilieryuyi/go-headless/actions/runs/50419298279) and CSS fuzz [50419298101](https://github.com/jilieryuyi/go-headless/actions/runs/50419298101) are queued for test commit `a220c86`. CI does not block Stage 404.

## Status

IMPLEMENTED; VALIDATION PENDING.
