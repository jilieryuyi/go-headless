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
- [x] Add `TestCSSVarBackedShorthandFallbackCommentsAndEmptyPayloads` in root `css_test.go`, covering nested fallback comments, token separation, comment-only empty fallback, and empty nested fallback.
- [x] Add `TestCSSVarBackedShorthandCascadeAcrossStyleBlocks`, covering later style-block shorthand order, `!important`, later longhand overrides, and invalid later shorthand recovery.
- [x] Review existing resolver and cascade implementation; the added cases map to existing comment-aware substitution and candidate ordering, so no implementation change was justified without test execution evidence.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head CI: no workflow run for test commit `92db7e00a592e8221fc20141ffc83fa28bc8ae8e` returned yet. Recent Go workflows for earlier documentation commits remain queued; CI does not block Stage 449.

## Status

IMPLEMENTED; VALIDATION PENDING.
