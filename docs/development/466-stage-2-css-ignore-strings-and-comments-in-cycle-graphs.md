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

- [x] Audit `cssCustomPropertyReferences`: comments are skipped with `skipCSSComment`, and quoted strings are consumed as opaque spans before `findCSSVarFunctionOpen` is called.
- [x] Add `TestCSSCustomPropertyCycleGraphIgnoresStringsAndComments` in root `css_test.go`, covering literal var()-looking string content, commented-out references, and genuine acyclic references.
- [x] No implementation change indicated by source audit; dependency extraction already excludes comments and quoted strings.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `e75e852b440cc699cee80a65d6253bcd59df3108` checked; current push workflow status: Go queued [50428359590](https://github.com/jilieryuyi/go-headless/actions/runs/50428359590); CSS Fuzz in_progress [50428359621](https://github.com/jilieryuyi/go-headless/actions/runs/50428359621).

## Status

IMPLEMENTED; VALIDATION PENDING.
