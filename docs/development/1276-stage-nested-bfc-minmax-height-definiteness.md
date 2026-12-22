# Stage 1276 — nested BFC min/max-height definiteness interaction

## Goal

Close the remaining regression boundary between percentage min/max-height constraints and percentage-height definiteness on an auto-height nested BFC.

## Scope

- Reuse the existing layout regression suite in `layout_test.go`; do not add a test file.
- Exercise an auto-height nested BFC whose percentage min-height and percentage max-height both resolve against a definite ancestor.
- Verify the CSS min-over-max rule for the BFC's used height.
- Verify that the min/max constraints do not turn the BFC's auto specified height into a definite containing-block height for its descendants.
- Keep the descendant percentage height unresolved and preserve its natural in-flow content height.

## Acceptance

- [ ] Add the combined regression to `layout_test.go`.
- [ ] Assert the nested BFC's constrained used height and content height.
- [ ] Assert the descendant percentage height remains auto despite the BFC's min/max constraints.
- [ ] Run the focused regression locally.
- [ ] Run the full local Go test suite and vet.
- CI results are intentionally ignored.

## Status

**PLANNED — implementation and validation not yet started.**

This stage complements Stages 1270–1273 (auto-height definiteness under individual and combined min/max constraints) and Stage 1275 (descendant percentages under a constrained *specified* height). It must not change production layout behavior unless the new regression demonstrates a source-level defect.
