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

## Corrective follow-up

- The exact-head CI run for corrective commit `88a6b4001885c8405d923f5d58a6efbb1e1ec62c` exposed an invalid multi-character rune literal in the quoted-value newline guard at `css.go:702`.
- Corrected the guard to compare actual newline, carriage-return, and form-feed rune values; this is a compile-time source defect, not a selector behavior change.
- Re-run all tests and vet on Ubuntu, macOS, and Windows; Stage 056 remains unaccepted until all six checks pass.
