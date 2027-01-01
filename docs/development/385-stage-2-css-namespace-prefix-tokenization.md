# Stage 385 — Tokenize escaped CSS namespace prefixes

## Goal

Parse escaped namespace prefixes as complete CSS identifier tokens, including hexadecimal escapes whose optional whitespace terminator is part of the token.

## Audit findings

- `parseCSSNamespaceAtRule` currently scans a namespace prefix until the next raw CSS whitespace byte.
- CSS hexadecimal escapes may consume one following whitespace character as part of the escape terminator.
- A declaration such as `@namespace s\\76 g "urn:svg"` is therefore split in the middle of its escaped prefix, despite the existing identifier decoder and selector-name validator supporting escapes.
- The prefix scanner should share CSS escape-token boundaries with the rest of the parser.
- Tests remain colocated in root `css_test.go`.

## Planned changes

- Add a namespace-prefix token scanner that consumes complete CSS name characters and CSS escapes.
- Validate the raw identifier token and decode it before storing the namespace mapping.
- Preserve rejection of invalid unescaped prefix starts and malformed trailing escapes.
- Add direct parser and end-to-end selector matching regressions for hexadecimal and simple escaped prefixes.
- Run focused/full Go tests, vet, exact-head CI, and CSS fuzzing; CI failures or queued jobs do not block Stage 386.

## Progress

- [x] Audit namespace prefix scanning and identify premature termination at escape-terminator whitespace.
- [x] Consume complete escaped CSS identifier tokens for namespace prefixes (`91518c6`).
- [x] Add colocated escaped-prefix parsing and selector matching regressions in `css_test.go` (`a16742f`).
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing for latest main HEAD `a16742fef1bcd3f37ed2190b2c8cdbc4ac8bbca9`.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; exact-head validation pending. Stage 384 validation remains independently tracked.
