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
- [ ] Add cascade and importance regressions for variable-backed border shorthand.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
