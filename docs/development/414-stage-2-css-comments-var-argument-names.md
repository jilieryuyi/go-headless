# Stage 414 — CSS comments inside var() argument names

## Goal

Ensure comments inside the first argument of `var()` are removed before validating the custom-property name, while comments in fallback values remain semantically inert.

## Planned changes

- Cover leading/trailing comments around a custom-property name in `var()`.
- Cover comments between escaped identifier fragments and ensure decoded names remain canonical.
- Cover comments immediately before the fallback comma and comments at the start of fallback content.
- Verify dependency scanning extracts the same canonical names as runtime substitution.
- Keep tests in root `css_test.go`; modify `css.go` only when a regression proves a defect.

## Progress

- [x] Stage 412 established comment-aware function tokenization and delimiter scanning; Stage 413 established escaped-name graph/resolver consistency.
- [x] Add `TestCSSVarCommentsInsideArgumentNamesAreIgnored` in root `css_test.go` (`668a5c5`) for leading/trailing name comments, escaped identifier fragments, and fallback comments.
- [x] The regression exposed that comments remained in the first `var()` argument and caused custom-property name validation to fail.
- [x] Add `removeCSSComments` for the name token while preserving strings and escapes; fallback content continues through comment-aware resolution (`b13a3ca`).
- [ ] Go CI [50421177511](https://github.com/jilieryuyi/go-headless/actions/runs/50421177511) and CSS fuzz [50421177481](https://github.com/jilieryuyi/go-headless/actions/runs/50421177481) are queued for final fix commit `b13a3ca`. Local Go tests/vet have not been run. CI does not block Stage 415.

## Status

IMPLEMENTED; VALIDATION PENDING.
