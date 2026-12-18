# Stage 056 — CSS attribute selector matching operators

## Goal

Extend the Stage 054 attribute-selector subset beyond presence and exact equality while retaining compound selectors, combinators, and attribute-level specificity.

## Implementation

- Added `~=` whitespace-token matching and `|=` exact-or-hyphen-prefix matching.
- Added `^=`, `$=`, and `*=` prefix, suffix, and substring matching.
- Added optional `i` (ASCII case-insensitive) and `s` (case-sensitive) flags.
- Kept selector regression cases together in `css_test.go`.

## Regression coverage

- Positive cases for all five operators and both flags.
- Negative cases for mismatches, empty operands for substring-family operators, invalid flags, and unquoted values.
- Cascade specificity check for operator-based attribute selectors.

## Verification

- Base commit: `7f70a48c45b3cbaa4ddbda42751eecbe8d9e6473`.
- Stage 055 workflow: https://github.com/jilieryuyi/go-headless/actions/runs/50195869325
- Ubuntu and Windows test/vet jobs passed; macOS remained queued when this stage was prepared.
- Stage 056 is pending exact-head three-platform CI.
