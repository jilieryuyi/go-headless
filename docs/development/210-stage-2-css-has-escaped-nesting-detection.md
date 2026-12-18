# Stage 210 — Escaped pseudo-class names in nested :has() detection

## Goal

Ensure the prohibition on nested `:has()` is enforced after CSS identifier escape decoding. The current lexical pre-scan skips escapes but does not decode escaped pseudo-class names, while the normalizer later decodes them.

## Plan and progress

- [x] Inspect `containsCSSHasPseudo` and `normalizeCSSCompound`.
- [x] Identify a bypass: an escaped spelling such as `:\\68 as(...)` can decode to `:has(...)` after the pre-scan has skipped the escaped character.
- [ ] Add root `css_test.go` regressions proving nested escaped `:has()` is rejected.
- [ ] Add positive controls for escaped identifier text and attribute-string contents that merely resemble `:has(`.
- [ ] Fix nested detection by comparing decoded pseudo-class identifiers without treating escaped punctuation or strings as syntax.
- [ ] Verify full tests/vet, cross-platform CI, and bounded selector Fuzz.

## Constraints

- Keep CSS tests in root `css_test.go`.
- Keep the production fix scoped to nested-`:has()` detection.
- Update this record, global plan, and roadmap.
- CI failures or queue delays must not stop further development.
