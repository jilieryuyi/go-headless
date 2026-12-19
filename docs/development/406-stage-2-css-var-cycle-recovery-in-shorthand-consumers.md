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
- [x] Add `TestCSSVarBackedShorthandCycleRecoveryAndInheritance` in root `css_test.go` (test commit `19762d5`). covering use-site fallback recovery from a cycle, internal fallback invalidation, inherited custom-property fallback resolution, and unrelated valid variables.
- [x] Existing dependency graph and deferred shorthand expansion passed code-path audit; no implementation defect was identified, so `css.go` remains unchanged.
- [ ] Verify Go CI [50420067428](https://github.com/jilieryuyi/go-headless/actions/runs/50420067428) and CSS fuzz [50420067316](https://github.com/jilieryuyi/go-headless/actions/runs/50420067316), both queued for test commit `19762d5`. Stage 405 Go CI [50419937553](https://github.com/jilieryuyi/go-headless/actions/runs/50419937553) remains queued and CSS fuzz [50419937612](https://github.com/jilieryuyi/go-headless/actions/runs/50419937612) is in progress. Local Go test/vet have not been run. CI does not block Stage 407.

## Status

IMPLEMENTED; VALIDATION PENDING.
