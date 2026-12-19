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
- [x] Add `TestCSSVarBackedShorthandInvalidAtComputedValueRetainsCascadePosition` and `TestCSSVarBackedBorderInvalidAtComputedValueDoesNotRevealEarlierWidth` in root `css_test.go`.
- [x] Cover unresolved shorthand, invalid fallback, important invalid shorthand, later important longhand, and modeled border-width shorthand behavior.
- [x] Fix `css.go`: invalid variable-backed supported shorthands now apply `unset` to modeled longhands with original importance, specificity, and source-order metadata; border shorthand explicitly resets the modeled width longhands.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact latest test-head CI: [Go 50425654706](https://github.com/jilieryuyi/go-headless/actions/runs/50425654706) queued; [CSS has relative-selector fuzz 50425654827](https://github.com/jilieryuyi/go-headless/actions/runs/50425654827) in_progress. CI does not block Stage 446.

## Status

IMPLEMENTED; VALIDATION PENDING.
