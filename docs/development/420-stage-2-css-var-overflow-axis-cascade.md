# Stage 420 — CSS var()-backed overflow shorthand axis cascade

## Goal

Verify that variable-backed `overflow` shorthand expansion produces both axis candidates with the originating declaration's cascade metadata, and that axis-specific declarations win or lose according to importance and source order.

## Planned changes

- Test a two-value variable-backed overflow shorthand against later normal axis declarations.
- Test important shorthand against normal axis declarations.
- Test important axis declarations against important shorthand expansion.
- Verify both axes independently.
- Keep tests in root `css_test.go`; fix only a demonstrated defect.

## Progress

- [x] Stage 419 added coverage for inherited and multi-hop custom-property chains feeding box-model shorthands.
- [x] Add `TestCSSVarBackedOverflowShorthandValidatesAfterSubstitution` in root `css_test.go` (`118acdf`, `ab29073`), covering valid two-axis substitution, later axis-specific override, important shorthand propagation, and invalid three-component substitution.
- [x] Reproduced a defect: substituted `overflow` values bypassed `validCSSPropertyValue`, allowing invalid shorthand text into computed style. Fixed computed-value assignment to validate the resolved value before storing it (`776ae63`). Invalid shorthand no longer overrides the initial shorthand value or expanded axis candidates.
- [ ] Go CI [50421951245](https://github.com/jilieryuyi/go-headless/actions/runs/50421951245) and CSS fuzz [50421951253](https://github.com/jilieryuyi/go-headless/actions/runs/50421951253) are queued for implementation commit `776ae63`. Local Go tests/vet have not been run. CI does not block Stage 421.

## Status

IMPLEMENTED; VALIDATION PENDING.
