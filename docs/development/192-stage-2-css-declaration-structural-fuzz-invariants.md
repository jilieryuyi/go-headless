# Stage 192 — CSS declaration parser structural invariants and malformed-input fuzzing

## Goal

Strengthen declaration-parser fuzz coverage beyond repeatability: every emitted declaration must have a valid property identifier and a structurally valid, non-empty value. Exercise malformed nesting, dangling escapes, comments, strings, and invalid UTF-8 through the same parser path.

## Plan and progress

- [x] Audit the existing declaration fuzz target; it checks repeatability but not invariants of emitted declarations.
- [ ] Add a dedicated declaration-structure fuzz target with bounded inputs and malformed-input seeds.
- [ ] Assert deterministic output, valid emitted property names, non-empty values, and structurally valid values.
- [ ] Add table-driven regression cases for malformed delimiters and dangling escapes that must not be emitted.
- [ ] Verify focused tests, full CGO-disabled tests/vet, three-platform CI, and bounded CSS fuzz; record exact-head results.

## Implementation

Pending.

## Verification

Pending exact-head verification.
