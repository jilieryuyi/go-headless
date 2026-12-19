# Stage 466 — Ignore strings and comments in CSS dependency graphs

## Goal

Ensure custom-property dependency extraction ignores var()-looking text inside quoted strings and CSS comments. Such text is not a function token and must not create false dependency edges or false cycles.

## Planned changes

- Audit quote and comment skipping in `cssCustomPropertyReferences` and compare with runtime variable substitution.
- Add a quoted-string control where literal `var(--name)` text must remain literal while a property references that quoted custom property.
- Add a comment control where a commented-out `var()` reference must not create a cycle.
- Add an ordinary acyclic dependency control to ensure real references are still extracted.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 467.

## Progress

- [ ] Audit quote/comment handling in dependency extraction.
- [ ] Add quoted-string, comment, and real-reference regression cases in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
