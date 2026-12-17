# Stage 2 — Escaped punctuation and Unicode selector identifiers

## Scope

Lock down matching and cascade behavior for escaped punctuation, non-ASCII identifiers, hexadecimal escape terminators, and invalid Unicode code points in CSS escapes.

## Changes

- Added `TestCSSSpecificityForEscapedPunctuationAndUnicodeIdentifiers` for a non-ASCII ID, escaped comma in an ID, hexadecimal comma escape with a whitespace terminator, and an escaped leading period in a class name.
- Verified that escaped identifier syntax preserves ID/class specificity rather than being interpreted as selector punctuation.
- Added `TestCSSHexEscapeReplacementAndMalformedRecovery` to cover null and out-of-range hexadecimal code points mapping to U+FFFD, plus malformed/truncated escape recovery.
- Kept all CSS tests in `css_test.go`.
- No production-code change was required in this increment; the existing escape decoder behavior is now covered by focused regression cases.

## Changed files

- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/029-stage-2-css-escaped-identifier-edge-cases.md`

## Verification

The initial escaped-class fixture accidentally contained two literal backslashes in the stylesheet, so it did not represent the intended escaped period. CI run `50091925519` failed on that assertion on Ubuntu and Windows; macOS remained queued. The fixture was corrected to contain one CSS escape in commit `dc1364f`. Exact-commit CI for this correction is pending. No local Go test execution is claimed.

## Compatibility boundary

This remains a partial CSS selector implementation. Attribute selectors, pseudo selectors, namespaces, selector functions, and full CSS Syntax conformance remain out of scope.
