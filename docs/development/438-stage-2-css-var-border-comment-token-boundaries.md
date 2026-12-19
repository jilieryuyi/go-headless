# Stage 438 — CSS variable-backed border shorthand comment/token boundaries

## Goal

Verify that CSS comment removal preserves token adjacency semantics before border-width extraction, including tokens introduced by nested `var()` fallback substitution.

## Planned changes

- Cover comments between adjacent identifier-like components where comment removal must not synthesize whitespace.
- Cover comments adjacent to existing whitespace where the original whitespace must continue to delimit components.
- Repeat both cases through a custom-property fallback used by `border`.
- Assert that only a standalone supported width token produces the four border-width longhands.
- Keep regression tests in root `css_test.go`, next to the CSS module tests.
- Modify `css.go` only if the tests expose a concrete tokenizer/resolver defect.
- Track Go CI and CSS fuzz independently; CI failure or queueing does not block Stage 439.

## Progress

- [x] Audit `stripCSSComments`: comments are removed without synthesizing whitespace.
- [x] Audit `splitCSSWhitespace`: only actual CSS whitespace separates top-level components.
- [x] Audit `expandCSSDeclaration`: border width extraction operates on the post-substitution token list.
- [x] Add `TestCSSVarBorderShorthandCommentRemovalPreservesTokenBoundaries` in root `css_test.go` for comment-joined tokens, comment-adjacent whitespace, and both cases through variable fallback.
- [x] Source audit confirms comment removal does not synthesize whitespace and the existing tokenizer preserves the expected boundaries; no `css.go` change was justified by this matrix.
- [ ] Record focused/full tests and vet when execution evidence is available.
- [ ] Record exact-head Go CI and CSS fuzz results independently.

## Status

IMPLEMENTED; VALIDATION PENDING.
