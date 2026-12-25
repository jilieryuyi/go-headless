# Stage 382 — Decode CSS escapes in unquoted namespace URLs

## Goal

Decode CSS escapes in unquoted `url(...)` namespace URI values instead of retaining their source spelling.

## Audit findings

- `decodeCSSString` and `decodeCSSIdentifier` already decode CSS escapes, including hexadecimal escapes.
- Quoted namespace URI strings are decoded with `decodeCSSString`.
- Unquoted `url(...)` payloads are currently returned verbatim, so escaped characters remain encoded as backslash sequences and do not resolve to the intended namespace URI.
- Stage 381 made URL function-name matching ASCII case-insensitive; this stage addresses the unquoted URL payload.
- Tests remain colocated in root `css_test.go`.

## Planned changes

- Decode unquoted URL payloads with the existing CSS escape decoder.
- Reject malformed trailing or invalid escapes rather than accepting a partially decoded namespace URI.
- Preserve quoted URL payload decoding and plain quoted URI behavior.
- Add regression tests for simple escapes, hexadecimal escapes with optional whitespace terminators, and malformed escapes.
- Run focused/full Go tests, vet, exact-head CI, and CSS fuzzing; CI failures or queued jobs do not block Stage 383.

## Progress

- [x] Audit namespace URL payload handling and identify missing unquoted escape decoding.
- [x] Decode CSS escapes in unquoted namespace URL payloads (`1e2a4e1`).
- [x] Add colocated escaped-URI and malformed-escape regressions in `css_test.go` (`88fbfcc`, expectation cleanup `05914a8`).
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing for latest main HEAD `05914a8488a80a73989a5ab86f213cacb2229ca5`.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; exact-head validation pending. Stage 381 validation remains independently tracked.
