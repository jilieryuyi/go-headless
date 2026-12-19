# Stage 412 — CSS comments and var() token-stream boundaries

## Goal

Verify that CSS comments surrounding and separating `var()` tokens do not create false function matches, hide real references, or change fallback argument boundaries during custom-property substitution and dependency scanning.

## Planned changes

- Test comments before/after a real `var()` function and between a function identifier and its opening parenthesis.
- Test comment-like text inside quoted strings remains literal and does not create dependencies.
- Test comments inside fallback argument lists do not expose nested commas or hide nested real `var()` references.
- Add a document-level regression for a comment adjacent to a custom-property reference.
- Keep all CSS tests in root `css_test.go`; modify `css.go` only if tests demonstrate a defect.

## Progress

- [x] Audited the resolver, function-boundary scanner, fallback splitter, and existing escaped-identifier tests; escaped function names and nested functions already have direct coverage, but CSS comment token boundaries do not have a focused resolver/dependency integration test.
- [ ] Add focused resolver, dependency-scanner, and computed-style tests in root `css_test.go`.
- [ ] Fix only demonstrated defects and run focused tests where execution is available.
- [ ] Record exact-head Go CI and CSS fuzz independently; CI does not block Stage 413.

## Status

PLANNED.
