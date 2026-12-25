# Stage 195 — CSS escaped pseudo-class identifiers

## Goal

Ensure supported pseudo-class names follow CSS identifier escape decoding, not a plain ASCII-only scan.

## Plan and progress

- [x] Audit selector tokenization, compound normalization, and existing escaped-identifier handling.
- [x] Add regressions for escaped `:root` spellings and malformed escapes.
- [x] Decode pseudo-class identifiers as CSS identifiers before dispatch; preserve function boundaries and reject malformed escapes.
- [x] Add selector normalization, DOM matching, and malformed-escape tests in root `css_test.go`.
- [ ] Verify focused/full tests, vet, three-platform CI, and bounded selector fuzz; record exact-head results.

## Finding

`normalizeCSSCompound` decodes escaped type, class, and ID identifiers, but pseudo-class dispatch scans only ASCII letters and hyphens. A valid CSS escaped pseudo-class identifier such as `:\72 oot` therefore does not normalize to `:root`. This is an inconsistency in identifier handling and a concrete selector parsing defect.

## Implementation

- Updated `normalizeCSSCompound` to scan pseudo-class names as CSS identifier code points and escapes, decode them with `decodeCSSIdentifier`, validate them with `validCSSSelectorName`, and only then dispatch supported pseudo-classes.
- Escaped names now share the same normalization path as ordinary type/class/ID identifiers; supported functional pseudo-class names also pass through decoded dispatch.
- Added `TestCSSSelectorEscapedPseudoClassIdentifiers` in root `css_test.go`, covering hexadecimal escapes with and without whitespace terminators, multiple escaped code points, DOM matching, and dangling/incomplete escapes.
- No test file was moved; selector tests remain grouped in `css_test.go`.

## Verification

- Production fix: `c2c0b6bc4fb3d4916cd3ab4a86141734d6869049`.
- Regression tests: `8d25e447`; fixture corrections: `9f7041ce`, `1c9b0c71`, `2bafe61`.
- Corrected code/test head `2bafe61b6159e7f0a0d9d4f59c0a384858f51699`; Go CI and CSS Fuzz were triggered. An earlier Fuzz run at the initial test commit failed at compile setup due an incorrectly escaped raw-string delimiter; the fixture was corrected and the exact corrected test head has a fresh run pending. Local Go tests/vet were not run in this GitHub-only editing session. Local Go tests/vet were not run in this GitHub-only editing session.
