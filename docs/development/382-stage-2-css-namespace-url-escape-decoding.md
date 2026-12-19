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
- [ ] Decode CSS escapes in unquoted namespace URL payloads.
- [ ] Add colocated escaped-URI and malformed-escape regressions in `css_test.go`.
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

PLANNED; audit complete. Stage 381 validation remains independently tracked.
