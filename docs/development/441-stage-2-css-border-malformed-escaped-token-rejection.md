# Stage 441 — CSS border shorthand malformed escaped-token rejection

## Goal

Verify that malformed CSS escapes and escaped punctuation cannot be misclassified as supported border width components or CSS-wide keywords, including after custom-property substitution.

## Planned changes

- Add focused classifier tests for trailing backslashes, escaped newlines, invalid UTF-8, and escaped punctuation.
- Add computed-style regression cases for malformed width candidates supplied directly and through `var()` fallback.
- Confirm valid escaped width keywords and dimensions from Stages 439–440 remain recognized.
- Preserve original authored tokens when valid candidates are expanded.
- Keep tests in root `css_test.go`; modify implementation only if a regression demonstrates a defect.
- Track CI independently; CI does not block Stage 442.

## Progress

- [x] Audit current escape decoder and Stage 439–440 border classifiers.
- [ ] Add malformed-token classifier and computed-style tests.
- [ ] Fix any demonstrated classification gap.
- [ ] Record focused/full tests and vet when execution evidence is available.
- [ ] Record exact-head Go CI and CSS fuzz results independently.

## Status

PLANNED.
