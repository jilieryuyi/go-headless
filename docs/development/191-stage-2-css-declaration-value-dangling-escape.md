# Stage 191 — Reject dangling CSS escapes in declaration values

## Goal

Reject a trailing backslash at end-of-input in CSS declaration values. A backslash must begin a complete CSS escape; the current structural validator delegates to `consumeCSSEscape`, whose EOF behavior returns the end offset and accidentally accepts the dangling escape outside a quoted string.

## Plan and progress

- [x] Audit `validCSSDeclarationValue` and `consumeCSSEscape`; confirm a final bare backslash is treated as a zero-length escape at EOF.
- [x] Reject backslash when no following code point/escape payload exists.
- [x] Add direct structural-validator and declaration-parser regression cases in root `css_test.go`.
- [x] Add fuzz seeds for dangling escapes at top-level and inside component values.
- [ ] Verify focused tests, full CGO-disabled tests/vet, three-platform CI, and bounded CSS fuzz; record exact-head outcomes without blocking subsequent work.

## Implementation

- `validCSSDeclarationValue` now rejects a backslash at the final byte before calling `consumeCSSEscape`.
- Added direct tests for dangling escapes in plain values, URL-like component values, and function components, plus valid escaped strings and hexadecimal escapes.
- Added declaration-parser regression and Fuzz seeds in root `css_test.go`.
- Tests remain colocated with CSS implementation as requested.

## Verification

- Implementation commit: `7fd273034deb0b46288846699083d2e667fe2c84`.
- Regression tests/Fuzz seeds: `d60e47e3f5d9b893cb007499a78536376ddd14d6`; fixture cleanup: `b3f85444aca0d204253846b59228ca506f995212` (current code/test head).
- An intermediate bounded Fuzz run [50269604769](https://github.com/jilieryuyi/go-headless/actions/runs/50269604769) failed while the escape guard was temporarily inserted into the wrong helper; that placement was corrected before the current head.
- Go CI [50269676927](https://github.com/jilieryuyi/go-headless/actions/runs/50269676927) for the test commit was queued at last check; Fuzz [50269676882](https://github.com/jilieryuyi/go-headless/actions/runs/50269676882) was running.
- The fixture-cleanup commit `b3f8544` has not yet received an exact-head run. Local Go tests/vet were not run in this GitHub-only editing session.
