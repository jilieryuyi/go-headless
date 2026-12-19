# Stage 472 — Unterminated comments invalidate var() without leaking delimiters

## Goal

Verify that an unterminated CSS comment inside a var() function consumes the remainder of the value, does not expose delimiter-looking bytes as syntax, does not create dependency edges, and makes the affected declaration invalid. Confirm unrelated valid custom properties remain usable.

## Planned changes

- Audit `skipCSSComment`, `findCSSFunctionEnd`, `cssCustomPropertyReferences`, and runtime substitution for unterminated-comment handling.
- Add direct scanner coverage proving an unterminated comment prevents a later ')' from closing the function.
- Add a computed-style regression where an unterminated comment occurs inside a local custom-property var() value; verify inherited value restoration and a dependent use-site fallback.
- Add an independent valid reference and a quoted comment-looking string as controls.
- Keep tests in root `css_test.go`; modify implementation only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 473.

## Progress

- [ ] Audit unterminated-comment behavior in function-end scanning, dependency extraction, and runtime substitution.
- [ ] Add direct scanner and computed-style regression tests in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
