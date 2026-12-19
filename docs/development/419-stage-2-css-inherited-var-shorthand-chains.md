# Stage 419 — CSS inherited custom-property chains in shorthand substitution

## Goal

Verify that variable-backed shorthand expansion consumes the final computed custom-property value across multi-hop references and inheritance, and that a locally invalid winning custom property follows the established inherited/invalid recovery rules without disturbing competing longhands.

## Planned changes

- Test a two-hop custom-property chain feeding a box-model shorthand.
- Test a child consuming a parent-defined chain through inheritance.
- Test a child-local invalid winning custom property and a shorthand fallback.
- Test independent longhand cascade against the expanded shorthand.
- Keep tests in root `css_test.go`; modify implementation only for a reproduced defect.

## Progress

- [x] Reviewed custom-property resolution order, cycle invalidation, and deferred shorthand expansion in `css.go`.
- [ ] Add focused computed-style regression coverage.
- [ ] Fix demonstrated defect if present; record Go CI and CSS fuzz independently. CI does not block Stage 420.

## Status

PLANNED.
