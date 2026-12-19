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
- [ ] Add regression tests proving lower-priority longhands incorrectly survive an invalid later shorthand.
- [ ] Implement the smallest metadata-preserving recovery fix.
- [ ] Record local test/vet evidence when available.
- [ ] Record exact-head CI results independently.

## Status

PLANNED.
