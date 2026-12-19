# Stage 532 — Runtime matching for comment-aware functional selectors

## Goal
Verify comment removal and quoted-string preservation survive the full stylesheet parse, selector normalization, and runtime matching pipeline.

## Scope
- Exercise `:nth-child(An+B of ...)` with comments between the formula and `of` in an actual document.
- Verify comments inside filter compounds are removed before matching.
- Verify `:lang()` unquoted comment-joined ranges match expected language attributes.
- Verify quoted comment-like text in `:lang()` is not silently converted into a valid range.
- Keep regression tests in root `css_test.go`; change production code only if end-to-end tests expose a defect.

## Progress
- [x] Reviewed existing runtime matching coverage for `:nth-child(... of ...)` and `:lang()`.
- [x] Added DOM matching coverage for `:nth-child(2n/**/ of .active/**/.featured)`.
- [x] Added DOM matching coverage for unquoted comment-joined `:lang(en/**/-US)`.
- [x] Verified quoted comment-like text in `:lang("en/**/-US")` does not match.
- [x] No additional production defect demonstrated by the end-to-end runtime cases.
- [ ] Run focused/full Go tests and vet; exact-commit CI lookup is pending.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 533.

## Status
IMPLEMENTED; VALIDATION PENDING.
