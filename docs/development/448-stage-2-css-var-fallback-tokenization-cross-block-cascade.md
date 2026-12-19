# Stage 448 — CSS var() fallback tokenization and cross-block cascade

## Goal

Strengthen regression coverage for fallback tokenization, comment boundaries, empty substitutions, and cascade metadata when var()-backed shorthands are declared across multiple style blocks.

## Planned changes

- Exercise comment-only/whitespace-only fallback payloads and nested empty fallbacks in shorthand contexts.
- Verify comments preserve token boundaries and nested function/block commas while resolving fallback values.
- Verify var()-backed shorthand declarations across multiple style blocks preserve source order, importance, and later longhand overrides.
- Verify invalid or empty computed shorthand values do not resurrect earlier longhands.
- Keep tests in root `css_test.go`; modify implementation only for a demonstrated defect.
- CI does not block Stage 449.

## Progress

- [x] Audit existing empty fallback, comment tokenization, and border shorthand coverage to avoid duplicating existing cases.
- [ ] Add a focused cross-style-block shorthand cascade regression matrix.
- [ ] Add focused comment/empty-fallback shorthand integration coverage.
- [ ] Fix any demonstrated implementation defect.
- [ ] Record local test/vet evidence when available and exact-head CI separately.

## Status

PLANNED.
