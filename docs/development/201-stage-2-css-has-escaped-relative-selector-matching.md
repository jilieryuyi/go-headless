# Stage 201 — CSS :has() escaped relative-selector matching

## Goal

Verify that escaped identifier punctuation remains opaque to selector tokenization and normalization inside the relative-selector grammar used by `:has()`, including mixed child and sibling combinators.

## Plan and progress

- [x] Audit the existing `:has()` relative-selector parser, serializer, and matcher; confirm the implementation delegates compound matching to the shared CSS matcher.
- [ ] Add a DOM-level regression for escaped class and ID punctuation across child and adjacent/general-sibling combinators.
- [ ] Check both authored and normalized selector strings against the same DOM node.
- [ ] Add the focused regression as a seed to the existing selector normalization Fuzz target.
- [ ] Run focused/full tests, vet, three-platform CI, and bounded selector Fuzz; record exact-head results without blocking subsequent stages.

## Constraints

- Keep implementation in `css.go` and all selector tests/Fuzz seeds together in root `css_test.go`.
- Do not alter selector semantics unless a regression demonstrates a production defect.
- Preserve existing forgiving/unforgiving selector-list behavior.
- Record failures accurately; a queued or failed CI job is not acceptance evidence and must not stop independent development.

## Initial audit

The relative-selector parser inserts a synthetic anchor compound and delegates the remaining compounds to `normalizeCSSCompound`; matching delegates to `matchesCSSCompound`. The current Stage 200 coverage checks escaped ID specificity in a direct-child `:has()` case, but does not exercise escaped class and ID identifiers together across a sibling combinator, nor compare authored and serialized relative-selector forms at the DOM-matching boundary.

## Verification

Pending implementation and exact-head CI.
