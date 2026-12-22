# Stage 1481 — hidden siblings adjacent to flattened BFC boundaries

- [x] Add top-edge coverage where a hidden leading sibling precedes a BFC promoted through `display:contents`, followed by another in-flow block.
- [x] Add bottom-edge coverage where a hidden trailing sibling follows a BFC promoted through `display:contents`, preceded by another in-flow block.
- [x] Assert hidden siblings do not allow margin-strut collection to skip across the BFC boundary.
- [x] Keep regression cases in the existing `layout_test.go`.
- [ ] Run focused and full local Go tests.
- CI results are intentionally ignored.

**Validation:** test and documentation changes committed; local execution remains pending. Production layout code is unchanged.
