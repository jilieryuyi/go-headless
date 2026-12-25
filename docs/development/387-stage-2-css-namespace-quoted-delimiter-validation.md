# Stage 387 — Validate quoted namespace URI delimiters

## Goal

Reject unescaped occurrences of the active quote delimiter inside quoted namespace URI values, while preserving escaped quotes and the opposite quote character.

## Audit findings

- Stage 386 introduced namespace-specific quoted URI validation for raw newlines.
- The validator currently checks newline characters but does not receive the active quote delimiter.
- `decodeCSSString` decodes escapes but permits a raw matching quote in its input, so malformed forms such as a quoted URI containing an unescaped quote can be accepted by the namespace parser.
- Apply the check to direct quoted namespace URI syntax and quoted strings inside `url(...)`.
- Tests remain colocated in root `css_test.go`.

## Planned changes

- Pass the active quote delimiter to the namespace-specific quoted URI decoder.
- Reject unescaped occurrences of that delimiter; continue allowing escaped delimiters and the opposite quote.
- Add positive and negative tests for direct quoted URI and quoted `url(...)` forms.
- Run focused/full Go tests, vet, exact-head CI, and CSS fuzzing; CI failures or queued jobs do not block Stage 388.

## Progress

- [x] Audit quoted namespace URI delimiter handling and identify acceptance of unescaped matching quotes.
- [ ] Reject raw matching delimiters while preserving escaped quote characters.
- [ ] Add colocated positive and negative regressions in `css_test.go`.
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing for latest main HEAD `6e4e305a959c51db546204d1b6a73a35e62e1aa0`.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; exact-head validation pending. Stage 386 validation remains independently tracked.
