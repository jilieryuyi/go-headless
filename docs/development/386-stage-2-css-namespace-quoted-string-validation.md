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
- [ ] Reject raw newlines in namespace quoted URI strings without rejecting escaped line continuations.
- [ ] Add colocated positive and negative regressions in `css_test.go`.
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

PLANNED; audit complete. Stage 385 validation remains independently tracked.
