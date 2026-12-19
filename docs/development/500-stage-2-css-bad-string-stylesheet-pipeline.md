# Stage 500 — Trace bad-string custom properties through stylesheet parsing

## Goal

Diagnose and fix the remaining end-to-end failure where direct declaration parsing retains custom-property bad-string values, but `Document.ComputedStyle` still drops those values and their sibling declarations. The investigation must cover the full embedded-style pipeline from HTML text extraction through CSS rule/block scanning, declaration parsing, cascade, and computed custom-property inheritance.

## Planned changes

- Add a focused regression that inspects parsed stylesheet rules and computed styles for the same LF/CR/form-feed fixtures.
- Identify the first pipeline stage where the custom-property declaration or subsequent declarations disappear.
- Fix only that stage, preserving ordinary-property bad-string recovery and existing block-boundary behavior.
- Keep tests in root `css_test.go` beside `css.go`.
- Record exact-head Go and CSS Fuzz outcomes; CI failures do not block Stage 501.

## Progress

- [x] Stage 498 direct declaration-scanner tests pass, but exact-head Go [50434262042](https://github.com/jilieryuyi/go-headless/actions/runs/50434262042) still fails the existing end-to-end computed-style tests for bad-string custom-property inheritance.
- [x] Stage 499 corrected invalid whitespace-separated var() fixtures and added explicit negative token-boundary tests.
- [x] Added `TestCSSStylesheetParserKeepsBadStringCustomPropertyAndFollowingRules` to inspect the stylesheet-rule parser output independently of HTML document construction.
- [x] Go [50434724370](https://github.com/jilieryuyi/go-headless/actions/runs/50434724370) passed the new stylesheet-rule and style-element extraction assertions, including simplified parent/child computed values, but the broader existing inheritance fixture still failed. Expanded the pipeline fixture to include the grandchild and sibling override cases. Latest Go [50434891325](https://github.com/jilieryuyi/go-headless/actions/runs/50434891325) and CSS Fuzz [50434891299](https://github.com/jilieryuyi/go-headless/actions/runs/50434891299) are running for the expanded case.
- [ ] Implement the narrow integration fix and verify on CI.

## Status

PLANNED.
