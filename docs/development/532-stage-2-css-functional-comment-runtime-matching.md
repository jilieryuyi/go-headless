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
- [ ] Add end-to-end DOM matching tests for comment-aware functional selectors.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 533.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
