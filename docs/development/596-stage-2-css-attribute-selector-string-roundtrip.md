# Stage 596 — Attribute selector string round-trips

## Goal
Verify CSS attribute selector string values survive canonical serialization and reparsing without changing matching semantics.

## Scope
- Escaped single and double quotes.
- Escaped backslashes and hexadecimal escapes with optional terminator whitespace.
- CSS string line continuations and control-character escapes.
- Unicode values and comment-like text inside strings.
- Explicit `i`/`s` flags.
- Matching, specificity, and computed-style cascade invariance.
- Keep tests in root `css_test.go`; production changes require a demonstrated round-trip regression.

## Progress
- [x] Plan archived before implementation.
- [ ] Add colocated string-value round-trip matrix tests.
- [ ] Verify matching, flags, and specificity before/after serialization.
- [ ] Verify computed-style cascade winners remain stable.
- [ ] Correct serialization only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results; failures or queue delays do not block Stage 597.

## Acceptance
- Parse/serialize/parse preserves string value code points and matching results.
- Escapes cannot create token boundaries or alter following hex digits.
- Quoted comment-like text remains literal.
- Specificity and computed-style winners remain unchanged.

## Status
PLANNED.
