# Stage 365 — HTML namespace applicability for disabled-state pseudo-classes

## Goal

Ensure `:enabled` and `:disabled` apply only to HTML form-associated elements, not foreign-namespace SVG or MathML elements that happen to use the same local tag names. Preserve HTML behavior at SVG `foreignObject` and MathML `annotation-xml encoding="text/html"` integration points.

## Planned changes

- Add namespace guards to disabled-state pseudo-class matching and the shared HTML form-control predicate used by validity aggregation.
- Add regression coverage for foreign SVG / MathML controls and HTML controls parsed at HTML integration points.
- Keep the regression beside the CSS disabled-state implementation tests in `css_disabled_state_test.go`.
- Avoid changing unrelated CSS pseudo-class behavior.

## Progress

- [x] Refresh `main`, inspect `css.go`, `css_disabled_state_test.go`, plan, roadmap, and current Actions status.
- [x] Identify that disabled-state matching currently switches on local tag name without checking HTML namespace.
- [ ] Add the narrow namespace guard and colocated regression test.
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [ ] Validate exact-head CI on Ubuntu, Windows, and macOS; CI does not block Stage 366.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

PLANNED; IMPLEMENTATION NOT YET COMMITTED.
