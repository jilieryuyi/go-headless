# Stage 621 — Namespaced comment selector serialization idempotence

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Ensure comment token boundaries and namespace-qualified attribute selectors remain stable through repeated selector serialization and reparsing.

## Changes
- Existing regression: `TestCSSNamespacedCommentSelectorSerializationIdempotence` in root `css_test.go`.
- Covers a namespace-qualified attribute selector with a comment at the namespace separator.
- Covers quoted comment-like text and an escaped plus sign in an attribute value.
- Exercises both branches inside `:is()`.
- Runs four parse/serialize cycles and asserts canonical output stability, matching, specificity, and computed-style cascade.
- This stage reassigns the earlier Stage 619 record to Stage 621 to resolve the stage-number collision with namespace-aware `:nth-child()` functional-filter coverage.

## Files
- `css_test.go` — CSS selector regression tests remain colocated.

## Validation
- Test commit: `a53a0d7b58b5794eb0a4ad4e3542216d9d042e1f`.
- CSS relative-selector Fuzz [50456506218](https://github.com/jilieryuyi/go-headless/actions/runs/50456506218) completed successfully.
- Go run [50456506166](https://github.com/jilieryuyi/go-headless/actions/runs/50456506166) was queued at last inspection.
- No local Go execution is claimed.
- CI failure or queue delay does not block Stage 622.

## Handoff
Continue with the next independent CSS selector/parser case while CI completes.
