# Stage 193 — CSS comment removal lexical-boundary regression and fuzz coverage

## Goal

Make comment-removal behavior explicit at lexical boundaries and strengthen regression coverage for interactions among escaped characters, quoted strings, malformed strings, unterminated comments, and comment-marker synthesis. Preserve the single-pass contract: removing a comment may join bytes into a new delimiter, and that newly formed delimiter must not be consumed in the same pass.

## Plan and progress

- [x] Audit `stripCSSComments`, its callers, and existing regression/Fuzz coverage.
- [x] Add table-driven cases for comment boundaries adjacent to escapes, quotes, and malformed line endings.
- [x] Add a bounded comment-removal Fuzz target asserting determinism, non-expansion, and preservation seeds for escaped/quoted regions.
- [x] Add an inline-style/stylesheet parity regression for single-pass comment semantics.
- [ ] Verify focused/full tests, vet, three-platform CI, and bounded CSS fuzz; record exact-head results.

## Findings

- `parseCSS` strips stylesheet comments once, then deliberately calls `parseCSSDeclarationsWithoutCommentRemoval`; inline declarations use the same one-pass strip before declaration parsing.
- Re-running comment removal is unsafe because removal can synthesize a `/*` sequence from adjacent source fragments. Existing `TestCSSStylesheetCommentsAreRemovedOnlyOnce` covers one such case.
- Existing Fuzz coverage only checks determinism and non-expansion; it does not assert semantic preservation around escape and quote boundaries.

## Implementation

- Added `TestStripCSSCommentsPreservesEscapeAndStringBoundaries` covering escaped slash openers, escaped quotes, quoted comment markers, comment removal joining identifier bytes, synthesized comment delimiters, unterminated comments, and recovery after malformed string newlines.
- Added `TestCSSCommentRemovalSinglePassMatchesInlineAndStylesheetDeclarations` to keep inline and stylesheet custom-property handling aligned.
- Added `FuzzCSSCommentRemovalLexicalBoundaries` with a 4096-byte bound, deterministic-output and non-expansion invariants, and lexical-boundary seeds. It explicitly documents why idempotence is not an invariant: comment deletion can synthesize a new opener.
- All tests remain in root `css_test.go`; no implementation change was needed because the audit found the one-pass implementation and call sites already consistent.

## Verification

- Regression/Fuzz commit: `f613df6e9acc15bdf4d04d28ecaf4e40ea6dc672`.
- Corrected escaped-boundary fixture commit / current code-test head: `db02a50d9ff183ee2d645c142b57b0b040f3565e`.
- Exact-head CI and bounded fuzz are pending. Local Go tests/vet were not run in this GitHub-only editing session.
