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
- [ ] Add argument-name comment resolver and dependency-scanner regressions.
- [ ] Fix any demonstrated defect and record exact-head Go CI/CSS fuzz independently. CI does not block Stage 415.

## Status

PLANNED.
