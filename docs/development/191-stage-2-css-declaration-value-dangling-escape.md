# Stage 191 — Reject dangling CSS escapes in declaration values

## Goal

Reject a trailing backslash at end-of-input in CSS declaration values. A backslash must begin a complete CSS escape; the current structural validator delegates to `consumeCSSEscape`, whose EOF behavior returns the end offset and accidentally accepts the dangling escape outside a quoted string.

## Plan and progress

- [x] Audit `validCSSDeclarationValue` and `consumeCSSEscape`; confirm a final bare backslash is treated as a zero-length escape at EOF.
- [ ] Reject backslash when no following code point/escape payload exists.
- [ ] Add direct structural-validator and declaration-parser regression cases in root `css_test.go`.
- [ ] Add fuzz seeds for dangling escapes at top-level and inside component values.
- [ ] Verify focused tests, full CGO-disabled tests/vet, three-platform CI, and bounded CSS fuzz; record exact-head outcomes without blocking subsequent work.

## Implementation

Pending.

## Verification

Pending exact-head verification.
