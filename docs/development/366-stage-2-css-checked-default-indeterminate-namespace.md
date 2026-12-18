# Stage 366 — HTML namespace applicability for checked/default/indeterminate pseudo-classes

## Goal

Ensure `:checked`, `:default`, and `:indeterminate` only interpret HTML form controls and progress elements as such. Foreign SVG / MathML elements with matching local tag names must not inherit HTML pseudo-class behavior, while real HTML elements at integration points remain supported.

## Planned changes

- Add an HTML-namespace applicability guard for the three pseudo-classes in the CSS structural pseudo matcher.
- Add colocated regression tests for SVG / MathML tag-name lookalikes and HTML elements inside `foreignObject` / `annotation-xml encoding="text/html"`.
- Keep all tests in `css_default_state_test.go`; no separate test directory.

## Progress

- [x] Inspect `css.go` checked/default/indeterminate matching and `css_default_state_test.go`.
- [x] Confirm the current branches dispatch by local tag name without an HTML namespace check.
- [ ] Add the namespace guard and colocated regression coverage.
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [ ] Verify exact-head CI on Ubuntu, Windows, and macOS; CI does not block Stage 367.
- [ ] Update the plan, roadmap, and this record with commits and validation.

## Status

PLANNED; IMPLEMENTATION NOT YET COMMITTED.
