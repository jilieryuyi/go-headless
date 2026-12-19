# Stage 383 — Decode CSS escapes in at-rule keywords

## Goal

Recognize CSS at-rule keywords after CSS identifier escape decoding, rather than comparing only their raw source spelling.

## Audit findings

- `cssAtRuleName` currently scans raw name characters and lowercases the raw slice.
- CSS at-keywords use an identifier sequence, which can contain CSS escapes; escaped spellings of `charset`, `import`, and `namespace` should resolve to their decoded keyword.
- `parseCSSNamespaceAtRule` currently slices the prelude using the literal byte length of `@namespace`, which would be incorrect for escaped keyword spellings.
- The existing `consumeCSSEscape` and `decodeCSSIdentifier` helpers provide the primitives needed to scan and decode the token.
- Tests remain colocated in root `css_test.go`.

## Planned changes

- Add a helper that returns the decoded at-rule name and the byte offset ending its complete token.
- Make `cssAtRuleName` use the decoded identifier token.
- Slice the namespace prelude using the actual token end, not the literal keyword length.
- Add regressions for hexadecimal and simple escaped keyword characters, including stylesheet namespace binding.
- Add malformed trailing-escape coverage.
- Run focused/full Go tests, vet, exact-head CI, and CSS fuzzing; CI failures or queued jobs do not block Stage 384.

## Progress

- [x] Audit at-rule token scanning and identify missing CSS escape decoding and fixed-length slicing.
- [ ] Decode CSS escapes in at-rule keyword tokens and expose the token end offset.
- [ ] Update namespace prelude slicing to use the decoded token boundary.
- [ ] Add colocated escaped-keyword and malformed-token regressions in `css_test.go`.
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

PLANNED; audit complete. Stage 382 validation remains independently tracked.
