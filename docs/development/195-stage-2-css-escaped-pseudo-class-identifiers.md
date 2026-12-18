# Stage 195 — CSS escaped pseudo-class identifiers

## Goal

Ensure supported pseudo-class names follow CSS identifier escape decoding, not a plain ASCII-only scan.

## Plan and progress

- [x] Audit selector tokenization, compound normalization, and existing escaped-identifier handling.
- [ ] Add a regression showing an escaped spelling of a supported pseudo-class is rejected or misinterpreted.
- [ ] Decode pseudo-class identifiers before dispatch while preserving exact function boundaries and rejecting malformed escapes.
- [ ] Add matching and malformed-escape tests in root `css_test.go`.
- [ ] Verify focused/full tests, vet, three-platform CI, and bounded selector fuzz; record exact-head results.

## Finding

`normalizeCSSCompound` decodes escaped type, class, and ID identifiers, but pseudo-class dispatch scans only ASCII letters and hyphens. A valid CSS escaped pseudo-class identifier such as `:\72 oot` therefore does not normalize to `:root`. This is an inconsistency in identifier handling and a concrete selector parsing defect.

## Implementation

Pending.

## Verification

Pending exact-head verification.
