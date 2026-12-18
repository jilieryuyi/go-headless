# Stage 193 — CSS comment removal lexical-boundary regression and fuzz coverage

## Goal

Make comment-removal behavior explicit at lexical boundaries and strengthen regression coverage for interactions among escaped characters, quoted strings, malformed strings, unterminated comments, and comment-marker synthesis. Preserve the single-pass contract: removing a comment may join bytes into a new delimiter, and that newly formed delimiter must not be consumed in the same pass.

## Plan and progress

- [x] Audit `stripCSSComments`, its callers, and existing regression/Fuzz coverage.
- [ ] Add table-driven cases for comment boundaries adjacent to escapes, quotes, and malformed line endings.
- [ ] Add a bounded comment-removal Fuzz target asserting determinism, non-expansion, and correct preservation of escaped/quoted regions.
- [ ] Verify inline-style and stylesheet parsing agree on single-pass comment semantics.
- [ ] Verify focused/full tests, vet, three-platform CI, and bounded CSS fuzz; record exact-head results.

## Findings

- `parseCSS` strips stylesheet comments once, then deliberately calls `parseCSSDeclarationsWithoutCommentRemoval`; inline declarations use the same one-pass strip before declaration parsing.
- Re-running comment removal is unsafe because removal can synthesize a `/*` sequence from adjacent source fragments. Existing `TestCSSStylesheetCommentsAreRemovedOnlyOnce` covers one such case.
- Existing Fuzz coverage only checks determinism and non-expansion; it does not assert semantic preservation around escape and quote boundaries.

## Implementation

Pending.

## Verification

Pending exact-head verification.
