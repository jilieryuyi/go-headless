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
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head Go CI [50424388438](https://github.com/jilieryuyi/go-headless/actions/runs/50424388438) and CSS fuzz [50424388460](https://github.com/jilieryuyi/go-headless/actions/runs/50424388460) are both queued for `1037ae712d7370f4f424adfe8e36cbae18e6717a`. The earlier test commit's Go CI [50424334846](https://github.com/jilieryuyi/go-headless/actions/runs/50424334846) remains queued and CSS fuzz [50424334795](https://github.com/jilieryuyi/go-headless/actions/runs/50424334795) remains in progress. CI does not block Stage 439.

## Status

IMPLEMENTED; VALIDATION PENDING.
