# Stage 1481 — hidden siblings adjacent to flattened BFC boundaries

- [x] Add top-edge coverage where a hidden leading sibling precedes a BFC promoted through nested `display:contents`, followed by another in-flow block.
- [x] Add bottom-edge coverage where a hidden trailing sibling follows a BFC promoted through `display:contents`, preceded by another in-flow block.
- [x] Assert hidden siblings do not allow margin-strut collection to skip across the BFC boundary.
- [x] Use opposing extreme hidden-sibling margins (+500px top / -600px bottom) to verify neither positive nor negative extrema leak into either outer edge.
- [x] Keep regression cases in the existing `layout_test.go`.
- [ ] Run focused and full local Go tests.
- CI results are intentionally ignored.

**Validation:** grouped regression now uses mixed-sign extreme margins on the `display:none` sibling and still requires the outer edge extrema to remain `(+12px, 0)`. Test and documentation changes committed; local execution remains pending. Production layout code is unchanged.
