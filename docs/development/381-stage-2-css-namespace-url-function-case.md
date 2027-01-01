# Stage 381 — Case-insensitive CSS namespace URL function

## Goal

Accept CSS namespace URI declarations whose `url()` function uses any ASCII letter case, as CSS function names are ASCII case-insensitive.

## Audit findings

- `parseCSSNamespaceAtRule` recognizes quoted URI strings and unquoted `url(...)` forms.
- The `url(` detection currently uses case-sensitive `strings.HasPrefix`.
- Consequently `@namespace svg URL(urn:svg)` and mixed-case equivalents are rejected even though the function token is valid CSS.
- The URI extraction should preserve existing quoted-string decoding and unquoted URL behavior.
- Tests remain colocated in root `css_test.go`.

## Planned changes

- Recognize the four-character `url(` function prefix using ASCII case-insensitive comparison.
- Keep closing-parenthesis validation and existing quoted/unquoted URI parsing unchanged.
- Add uppercase and mixed-case URL function regressions, including quoted and unquoted URI payloads.
- Add a negative case for malformed URL function syntax.
- Run focused/full Go tests, vet, exact-head CI, and CSS fuzzing; queued or failed CI does not block Stage 382.

## Progress

- [x] Audit namespace URI URL-function detection and identify case-sensitive token handling.
- [x] Make URL function recognition ASCII case-insensitive (`c785a10`).
- [x] Add colocated URL case and malformed-form regressions in `css_test.go` (`206c3dd`).
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing. Code/test head `206c3dd72f314eea929d05f1012baf2c1fd1d20f`: Go [50414903935](https://github.com/jilieryuyi/go-headless/actions/runs/50414903935) and CSS fuzz [50414903877](https://github.com/jilieryuyi/go-headless/actions/runs/50414903877) were queued; newer Stage 382 commits supersede this head for final validation.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; exact-head validation pending. Stage 380 CI validation remains independently tracked.
