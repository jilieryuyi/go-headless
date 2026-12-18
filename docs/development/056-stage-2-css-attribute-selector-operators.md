# Stage 056 — CSS attribute selector matching operators

## Goal

Extend the Stage 054 attribute-selector subset beyond presence and exact equality while retaining compound selectors, combinators, and attribute-level specificity.

## Implementation

- Added `~=` whitespace-token and `|=` exact-or-hyphen-prefix matching.
- Added `^=`, `$=`, and `*=` prefix, suffix, and substring matching.
- Added optional `i` (ASCII case-insensitive) and `s` (case-sensitive) flags.
- Kept selector regression cases together in `css_test.go`.

## Regression coverage

- Positive cases for all five operators and both flags.
- Negative cases for mismatches, empty operands for substring-family operators, invalid flags, and unquoted values.
- Cascade specificity check for operator-based attribute selectors.

## Verification

- Initial Stage 056 commit `ab49672ed77ea26ee129f2dd5c5e9d18bd19347d` exposed a malformed source splice in `css.go` on Ubuntu compilation.
- This corrective commit restores the original selector implementation region and reapplies the parser/matcher replacement using function-declaration boundaries.
- Stage 056 remains pending until exact-head tests and vet pass on Ubuntu, macOS, and Windows.
