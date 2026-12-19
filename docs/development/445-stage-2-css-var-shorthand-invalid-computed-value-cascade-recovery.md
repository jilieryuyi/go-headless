# Stage 445 — CSS variable-backed shorthand invalid-at-computed-value cascade recovery

## Goal

Ensure a variable-backed shorthand that becomes invalid at computed-value time still occupies its cascade position for the shorthand's supported longhand expansion; lower-priority longhand declarations must not incorrectly reappear.

## Planned changes

- Add a regression where a valid longhand precedes a later unresolved variable-backed shorthand.
- Cover invalid fallback and important declarations, and verify a later higher-priority valid longhand still wins.
- Inspect the supported shorthand expansion path and map invalid computed values to the CSS unset behavior for affected longhands, retaining original cascade metadata.
- Keep tests in root `css_test.go`; modify `css.go` only as required by failing regression tests.
- CI does not block Stage 446.

## Progress

- [x] Audit current variable-backed shorthand resolution and identify that failed substitution currently skips expansion entirely.
- [x] Add `TestCSSVarBackedShorthandInvalidAtComputedValueRetainsCascadePosition` in root `css_test.go`; cover unresolved shorthand, invalid fallback, important invalid shorthand, and a later important longhand.
- [x] Reproduced the cascade gap: failed substitution previously skipped shorthand expansion, allowing an earlier longhand candidate to survive.
- [x] Update `css.go`: when a variable-backed supported shorthand is invalid at computed-value time, expand `unset` to its supported longhands and apply the original importance, specificity, and source-order metadata.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact implementation-head CI: [Go 50425545089](https://github.com/jilieryuyi/go-headless/actions/runs/50425545089) queued; [CSS has relative-selector fuzz 50425545172](https://github.com/jilieryuyi/go-headless/actions/runs/50425545172) queued. CI does not block Stage 446.

## Status

IMPLEMENTED; VALIDATION PENDING.
