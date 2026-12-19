# Stage 426 — CSS variable-backed border shorthand expansion boundaries

## Goal

Audit the supported `border` shorthand width extraction when custom properties are substituted, ensuring unrelated tokens and invalid values do not produce incorrect border-width longhands.

## Planned changes

- Test variable-backed border shorthand with a supported width token mixed with style/color tokens.
- Test a substituted value with no width token and confirm no border-width expansion occurs.
- Test invalid multi-width ambiguity and preserve current documented subset behavior.
- Keep tests in root `css_test.go`; change implementation only for a demonstrated defect.
- Track Go CI and CSS fuzz independently. CI does not block Stage 427.

## Progress

- [x] Stages 423–425 validated box-model shorthand component counts, pre-expansion invalidation, and cascade metadata.
- [ ] Add focused variable-backed `border` expansion regressions.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
