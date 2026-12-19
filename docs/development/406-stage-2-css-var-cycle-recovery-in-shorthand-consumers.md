# Stage 406 — CSS custom-property cycle recovery in shorthand consumers

## Goal

Verify that custom-property dependency cycles and fallback recovery remain correct when the consuming declaration is a shorthand that is expanded only after computed-value substitution.

## Planned changes

- Verify an outer use-site `var()` fallback can recover a cyclic custom property and its multi-component fallback is expanded into shorthand longhands.
- Verify a fallback nested inside a cyclic custom-property definition cannot break that cycle; the shorthand declaration becomes invalid at computed-value time and modeled initial longhands remain.
- Verify a shorthand on a descendant can consume an inherited custom property whose value resolves through a parent-defined fallback.
- Verify independent non-cyclic custom properties remain usable when another custom property on the same element participates in a cycle.
- Keep tests in root `css_test.go`; avoid duplicate declarations.
- Modify `css.go` only if integration tests expose a regression in the existing dependency graph or deferred shorthand expansion.

## Progress

- [x] Audit cycle graph construction and resolution: fallback references contribute dependency edges; cycles invalidate participating custom properties; an outer use-site fallback may recover.
- [ ] Add focused root `css_test.go` integration regressions for cyclic shorthand consumers, inherited custom properties, and unrelated valid variables.
- [ ] Fix any defect exposed by the tests and retain exact shorthand candidate metadata.
- [ ] Record exact-head Go CI and CSS fuzz status; local Go test/vet evidence must be stated separately. CI does not block Stage 407.

## Status

IN PROGRESS.
