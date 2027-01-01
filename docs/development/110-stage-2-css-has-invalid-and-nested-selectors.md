# Stage 110 — Reject nested and malformed `:has()` relative selectors

## Goal

Harden `:has()` parsing against invalid relative-selector lists and enforce the Selectors constraint that a `:has()` pseudo-class cannot be nested inside another `:has()` argument.

## Plan

1. Cover empty arguments and empty selector-list branches.
2. Cover trailing and repeated combinators.
3. Cover directly nested `:has()` and nesting through `:is()`.
4. Reject nested `:has()` during compound normalization, while ignoring escaped text, quoted strings, and attribute-selector contents.
5. Keep all CSS regression cases in root `css_test.go`.

## Changes

- Added `containsCSSHasPseudo` to detect nested `:has()` pseudo-classes without treating escaped characters, quoted strings, or attribute-selector contents as pseudo-classes.
- Updated `normalizeCSSCompound` to reject a `:has()` argument containing another `:has()`.
- Added `TestCSSHasRejectsNestedAndMalformedRelativeSelectors` covering empty arguments/branches, malformed combinators, direct nesting, and nesting through `:is()`.

## Verification

- Initial implementation commit: `b5f6a23fa17c6fa308b9df8f89e7c3aef1e27f83`.
- Regression-test commit: `59bc7c5a2b6dc91d716dcd195359a5977b7901f3`.
- CI caught a malformed rune literal in the scanner; corrected in `b43290f32e9b0bb564934d235b2b150927bedbdb` (the intermediate `6476f52dd120959eb719bbdd060cbc6b1a88c9f8` was superseded by this correction).
- Corrected-head three-platform tests and vet: passed on Ubuntu, macOS, and Windows (Run 50214104442; each platform completed both `Test without CGO` and `Vet without CGO`).

## Constraints

- Invalid `:has()` selectors must not match; this stage does not broaden support for unsupported selector features.
- CSS tests remain consolidated in root `css_test.go`.
