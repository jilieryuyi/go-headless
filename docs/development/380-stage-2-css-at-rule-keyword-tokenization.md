# Stage 380 — CSS at-rule keyword tokenization and case handling

## Goal

Recognize stylesheet prelude at-rules by their complete CSS at-keyword token, using ASCII case-insensitive matching rather than case-sensitive string prefixes.

## Audit findings

- `parseCSS` currently recognizes `@charset`, `@import`, and `@namespace` with case-sensitive `strings.HasPrefix`.
- CSS at-keywords are ASCII case-insensitive, so valid forms such as `@NAMESPACE` are not currently recognized as namespace declarations.
- Prefix lookalikes such as `@namespacex` can be mistaken for `@namespace` because the parser does not require an at-keyword boundary.
- `parseCSSNamespaceAtRule` repeats the same case-sensitive prefix check.
- Tests remain colocated in root `css_test.go`.

## Planned changes

- Add a small helper to extract and ASCII-normalize the complete at-rule keyword.
- Use exact keyword equality for charset, import, and namespace prelude transitions.
- Make namespace at-rule parsing case-insensitive while requiring an exact keyword token.
- Ensure unknown at-rules and prefix lookalikes close the prelude rather than mutating namespace bindings.
- Add regressions for uppercase/mixed-case valid declarations and invalid keyword-prefix lookalikes.
- Run focused/full Go tests, vet, exact-head CI, and CSS fuzzing; CI failures or queued jobs do not block Stage 381.

## Progress

- [x] Audit at-rule dispatch and identify case-sensitivity and keyword-boundary defects.
- [ ] Implement complete ASCII case-insensitive at-keyword extraction.
- [ ] Update namespace declaration parsing to require the exact keyword.
- [ ] Add colocated parser regressions in `css_test.go`.
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

PLANNED; audit complete. Stages 378 and 379 CI validation remains independently tracked.
