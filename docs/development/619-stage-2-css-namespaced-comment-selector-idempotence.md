# Stage 619 — Namespaced comment selector serialization idempotence

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Ensure comment token boundaries and namespace-qualified attribute selectors remain stable through repeated selector serialization and reparsing.

## Changes
- Added `TestCSSNamespacedCommentSelectorSerializationIdempotence` in root `css_test.go`.
- Covers a namespace-qualified attribute selector with a comment at the namespace separator.
- Covers quoted comment-like text and an escaped plus sign in an attribute value.
- Exercises both branches inside `:is()`.
- Runs four parse/serialize cycles and asserts canonical output stability, matching, specificity, and computed-style cascade.
- No production change was made; this increment adds regression coverage only.

## Files
- `css_test.go` — CSS selector regression tests remain colocated.

## Validation
- Test commit: `a53a0d7b58b5794eb0a4ad4e3542216d9d042e1f`.
- Exact-head Go tests/vet and CSS Fuzz status: pending inspection.
- No local Go execution is claimed.
- CI failure or queue delay does not block Stage 620.

## Handoff
Continue with the next bounded CSS parsing or matching case while exact-head CI runs.
