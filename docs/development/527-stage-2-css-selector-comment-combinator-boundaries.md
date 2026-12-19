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
- [x] Added tokenizer cases for comments joining compound fragments without inventing descendant whitespace.
- [x] Covered comments adjacent to child, adjacent-sibling, and general-sibling combinators.
- [x] Covered real whitespace around comments and combinators, plus escaped `>` adjacent to a real `+` combinator.
- [x] Added parser/serializer integration checks for compound, descendant, and explicit combinator relationships.
- [x] No production-code defect demonstrated by inspection; production code remains unchanged.
- [x] Exact-commit Go run [4529](https://github.com/jilieryuyi/go-headless/actions/runs/50442254409): Ubuntu and Windows passed; macOS remained queued at last check.
- [x] Exact-commit CSS Fuzz run [746](https://github.com/jilieryuyi/go-headless/actions/runs/50442254470) was in progress at last check.
- [ ] Complete macOS and CSS Fuzz validation.

## Status
IMPLEMENTED; VALIDATION PENDING.
