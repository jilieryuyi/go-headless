# Stage 527 — Selector comments adjacent to combinators and compound boundaries

## Goal
Verify CSS comments are removed without synthesizing whitespace, while real whitespace and combinators retain their selector-tokenization meaning.

## Scope
- Cover comments between compound-selector fragments (comment removal must not invent a descendant combinator).
- Cover comments immediately before/after explicit child, adjacent-sibling, and general-sibling combinators.
- Cover comments mixed with whitespace around combinators.
- Verify escaped combinator characters remain part of identifiers when comments are adjacent.
- Exercise both `tokenizeCSSSelector` and `parseSelectorList`/serialization.
- Keep tests in root `css_test.go`; change `css.go` only for a demonstrated defect.

## Progress
- [x] Inspected current tokenizer comment removal and combinator tokenization.
- [ ] Add focused comment/combinator adjacency matrix.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 528.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
