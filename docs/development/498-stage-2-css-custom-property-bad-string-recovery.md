# Stage 498 — Preserve CSS bad-string tokens in custom-property declarations

## Goal

Fix the remaining computed custom-property inheritance failures for values containing an unescaped newline inside a quoted string. CSS tokenization ends a bad-string token at the newline and reprocesses the newline as whitespace; for a custom property this token sequence remains part of the declaration value and must be inherited as the computed custom-property value rather than dropping the declaration.

## Planned changes

- Make declaration splitting distinguish custom-property declarations from ordinary declarations when recovering from a bad-string newline.
- For custom properties only, end the bad-string token at the newline but preserve the newline and subsequent component values in the same declaration.
- Validate custom-property component values with bad-string recovery while retaining escape and simple-block validation.
- Add focused colocated parser tests for LF, CR, and form-feed bad strings followed by later declarations; preserve ordinary-property recovery behavior.
- Re-run Go and CSS Fuzz CI; continue to Stage 499 even if unrelated CSS shorthand failures remain.

## Progress

- [x] Confirmed CI failures in `TestCSSBadStringCustomPropertyComputedValueIsInheritedWithoutReresolution` and `TestCSSBadStringCustomPropertyComputedValueInheritanceAcrossCRAndFormFeed`.
- [x] Identified the cause: `splitCSS` currently treats every quoted newline as a declaration recovery boundary, while `validCSSDeclarationValue` rejects any newline inside a quote. Both behaviors discard valid custom-property token streams.
- [x] Updated `splitCSS` to retain bad-string newlines inside custom-property declarations while preserving ordinary-property recovery.
- [x] Added custom-property-aware structural validation so LF/CR/form-feed terminate the bad-string token without discarding the remaining component values.
- [x] Added colocated tests for LF, CR, and form-feed custom-property values followed by ordinary and custom declarations, plus ordinary-property recovery.
- [x] Queued exact-head Go [50434262042](https://github.com/jilieryuyi/go-headless/actions/runs/50434262042) and CSS Fuzz [50434262062](https://github.com/jilieryuyi/go-headless/actions/runs/50434262062); results pending.

## Status

IMPLEMENTED; INTEGRATION VALIDATION STILL FAILS. Do not mark complete until the existing computed-style inheritance regressions pass.
