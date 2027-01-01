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
- Regression tests/Fuzz seeds: `d60e47e3f5d9b893cb007499a78536376ddd14d6`; corrected test corpus: `ead3764a2800889813574a2760332276747c0129`; final test fixture cleanup / current code-test head: `d1bcb410aaef9e60a002f1862a22c3a3ae4425db`.
- Intermediate CI failures were caused by two editing mistakes caught during review: an escape guard briefly landed in the wrong helper, and dangling-escape Fuzz strings were briefly inserted into a scanner test table. Both were corrected; the dangling-escape seeds now live only in `FuzzCSSDeclarationScannerDeterminism`.
- Go CI [50269825996](https://github.com/jilieryuyi/go-headless/actions/runs/50269825996) and bounded CSS Fuzz [50269825875](https://github.com/jilieryuyi/go-headless/actions/runs/50269825875) were queued/running for the preceding corpus commit; exact-head validation for `d1bcb41` is pending.
- No local Go tests/vet were run in this GitHub-only editing session; the earlier CI failure on `b3f8544` was due to malformed Go test literals, corrected in `d1bcb41`. Local Go tests/vet were not run in this GitHub-only editing session.
