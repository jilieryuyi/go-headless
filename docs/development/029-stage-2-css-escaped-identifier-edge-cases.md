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

Test commit: `2be2e08`. GitHub Actions run `50091294283` was queued when this record was written. No local Go test execution is claimed; the increment is not marked verified until exact-commit CI completes.

## Compatibility boundary

This remains a partial CSS selector implementation. Attribute selectors, pseudo selectors, namespaces, selector functions, and full CSS Syntax conformance remain out of scope.
