# Stage 732 — CSS `:dir(auto)` preformatted text newline coverage

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz pending**

## Context

The HTML Standard specifies first-strong directionality for `dir=auto` and notes paragraph-level bidi handling for `pre` and `textarea`. Existing CSS selector integration coverage exercises textarea values but has no `pre dir=auto` fixture. The current implementation scans descendant text in tree order and treats line breaks as neutral characters; this stage adds regression coverage for newline-delimited preformatted text and does not presume paragraph rendering behavior is represented by the element-level `:dir()` pseudo-class.

## Scope and acceptance criteria

- [x] Add `pre dir=auto` selector integration cases to root `css_test.go` (test commit `76837c08a7f43dca845ec3076afa2eb7df155335`).
- [x] Verify neutral-only first paragraph followed by Hebrew resolves element directionality from the first strong character in tree order.
- [x] Verify Latin in an earlier paragraph wins over later Hebrew, and Hebrew in an earlier paragraph wins over later Latin.
- [x] Verify newline/neutral-only content with no strong characters falls back to LTR.
- [x] No mismatch was exposed; production code remains unchanged.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI status must not gate continued work.

## Implementation plan

1. Archive this plan before changing tests.
2. Add preformatted-text fixtures and selector expectations to the existing CSS directionality integration test.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; independently inspect Stage 731 fuzz status.
4. Update master plan, roadmap, and this stage record.

## Progress

- [x] Plan archived before implementation.
- [ ] Add preformatted newline directionality cases.
- [ ] Record exact-head CI outcomes after runs complete.


## CI

- [x] Go Test/Vet [50491473946](https://github.com/jilieryuyi/go-headless/actions/runs/50491473946) passed on all three platforms.
- [ ] CSS fuzz [50491473936](https://github.com/jilieryuyi/go-headless/actions/runs/50491473936) remains in progress.
