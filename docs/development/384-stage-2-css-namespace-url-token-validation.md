# Stage 384 — Validate unquoted CSS namespace URL tokens

## Goal

Reject malformed unquoted `url(...)` namespace URI payloads instead of accepting raw characters that make a CSS URL token invalid.

## Audit findings

- Stage 382 decodes CSS escapes in unquoted namespace URL payloads.
- The current path delegates directly to `decodeCSSIdentifier`, which decodes escapes but does not validate URL-token forbidden raw characters.
- As a result, unquoted payloads containing raw quotes, parentheses, or embedded whitespace can be accepted even though CSS URL tokenization would classify them as invalid.
- Escaped forms of these characters must remain valid because escape processing occurs before the decoded URI is used.
- Tests remain colocated in root `css_test.go`.

## Planned changes

- Add a dedicated unquoted URL-token decoder/validator.
- Skip valid CSS escapes while scanning raw source, rejecting malformed escapes.
- Reject unescaped quotes, parentheses, whitespace inside the payload, and non-printable control characters.
- Decode the validated payload with the existing CSS identifier escape decoder.
- Add positive escaped-character tests and negative raw-forbidden-character tests.
- Run focused/full Go tests, vet, exact-head CI, and CSS fuzzing; CI failures or queued jobs do not block Stage 385.

## Progress

- [x] Audit unquoted namespace URL parsing and identify missing URL-token validation.
- [x] Validate raw URL-token characters while preserving valid escapes (`48ca5b0`, condition correction `420a7d4`).
- [ ] Add colocated positive escaped and negative malformed URL-token regressions in `css_test.go`.
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing. The first fuzz run on implementation commit `48ca5b0` exposed a rune/byte compile mismatch in whitespace validation; corrected in `420a7d4`. The latest test head `b08299cbb84831b04774f796c202e7e41d0d9dbe` has Go run [50415299103](https://github.com/jilieryuyi/go-headless/actions/runs/50415299103) queued and CSS fuzz run [50415299144](https://github.com/jilieryuyi/go-headless/actions/runs/50415299144) in progress.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; exact-head validation pending. Stage 383 validation remains independently tracked.
