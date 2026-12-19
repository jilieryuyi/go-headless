# Stage 386 — Reject raw newlines in quoted namespace URIs

## Goal

Reject quoted CSS namespace URI values containing unescaped newline characters while continuing to accept CSS string line continuations.

## Audit findings

- `parseCSSNamespaceAtRule` decodes both direct quoted URI strings and quoted strings inside `url(...)` through `decodeCSSString`.
- `decodeCSSString` currently copies raw LF, CR, and form-feed characters into its result, although CSS string tokens cannot contain unescaped newline characters.
- Escaped newline sequences (backslash followed by LF, CR, CRLF, or form-feed) are valid string continuations and should continue to decode to no character.
- Scope the stricter validation to namespace URI parsing to avoid changing unrelated callers of the shared decoder.
- Tests remain colocated in root `css_test.go`.

## Planned changes

- Add a namespace-specific quoted-string decoder that rejects raw LF, CR, and form-feed while consuming valid CSS escapes.
- Use it for direct quoted namespace URI values and quoted `url(...)` payloads.
- Add positive tests for escaped line continuations and negative tests for raw LF/CR/form-feed in both syntax forms.
- Run focused/full Go tests, vet, exact-head CI, and CSS fuzzing; CI failures or queued jobs do not block Stage 387.

## Progress

- [x] Audit quoted namespace URI decoding and identify acceptance of raw newline characters.
- [x] Reject raw newlines in namespace quoted URI strings without rejecting escaped line continuations (`4a8a89c`).
- [x] Add colocated positive and negative regressions in `css_test.go` (`7b01a98`).
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing for latest main HEAD `7b01a9839e80e305e416b31563b980346169f517`.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; exact-head validation pending. Stage 385 validation remains independently tracked.
