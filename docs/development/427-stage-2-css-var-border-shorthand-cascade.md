# Stage 427 — CSS variable-backed border shorthand width cascade

## Goal

Verify that width longhands extracted from a valid variable-backed `border` shorthand preserve the shorthand's source order and importance when competing with explicit `border-*-width` declarations.

## Planned changes

- Test variable-backed border shorthand before and after explicit width longhands.
- Test important shorthand against normal longhand and important longhand against normal shorthand.
- Confirm values with no unique width component do not inject width candidates.
- Keep tests in root `css_test.go`; change implementation only for demonstrated defects.
- Track Go CI and CSS fuzz independently. CI does not block Stage 428.

## Progress

- [x] Stage 426 limited border width extraction to exactly one width-like component.
- [x] Add `TestCSSVarBorderShorthandPreservesWidthCascadeMetadata` in root `css_test.go` (`f3fda39`), covering both source orders and both directions of `!important` precedence for extracted `border-left-width`.
- [x] Reviewed `applyCandidate` metadata propagation: extracted border width candidates preserve importance, specificity, and source order; no further implementation change was required.
- [ ] Go CI [50422677458](https://github.com/jilieryuyi/go-headless/actions/runs/50422677458) and CSS fuzz [50422677394](https://github.com/jilieryuyi/go-headless/actions/runs/50422677394) are queued for test commit `f3fda39`. Local Go tests/vet have not been run. CI does not block Stage 428.

## Status

IMPLEMENTED; VALIDATION PENDING.
