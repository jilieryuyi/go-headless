# Stage 485 — Exercise comment-elided var identifiers through computed styles

## Goal

Verify that the comment-elided and escaped `var()` function identifiers work through the full stylesheet parsing and computed-style pipeline, not only through direct scanner and substitution helpers.

## Planned changes

- Add a computed-style integration test with custom properties and declarations using `v/**/ar`, `v\\61/**/r`, and `v/**/\\61r`.
- Assert computed values for multiple properties and include a nested fallback reference.
- Confirm dependency/cycle discovery still recognizes nested fallback references when function identifiers contain comments and escapes.
- Fix any integration-only mismatch found; keep CSS implementation and tests in root `css.go` / `css_test.go`.
- Record focused/full tests, vet, and exact-head CI independently; CI does not block Stage 486.

## Progress

- [ ] Add stylesheet-to-computed-style integration coverage.
- [ ] Add dependency graph coverage for nested escaped/commented function identifiers.
- [ ] Fix any demonstrated integration mismatch.
- [ ] Record validation and exact-head CI.

## Status

PLANNED.
