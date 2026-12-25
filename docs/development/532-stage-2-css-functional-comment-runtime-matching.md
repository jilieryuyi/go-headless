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
- [x] Go run [4569](https://github.com/jilieryuyi/go-headless/actions/runs/50443006842): Ubuntu and Windows test and vet steps passed; macOS remained queued.
- [x] CSS Fuzz run [757](https://github.com/jilieryuyi/go-headless/actions/runs/50443006810): relative-selector fuzz phase passed; comment-removal fuzz phase was running, with later fuzz phases pending.
- [ ] Complete macOS and remaining Fuzz phases.

## Status
IMPLEMENTED; VALIDATION PENDING.
