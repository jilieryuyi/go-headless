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
- [x] Go [50434724370](https://github.com/jilieryuyi/go-headless/actions/runs/50434724370) passed the new stylesheet-rule and style-element extraction assertions, including simplified parent/child computed values, but the existing public-API inheritance test still failed. Expanded the fixture to include grandchild and sibling overrides, then added direct `Document.ComputedStyle` assertions to the pipeline test to compare the public API with the lower-level computation.
- [x] Diagnosed the apparent stylesheet-pipeline discrepancy: the older inheritance fixture used the Go source escape `\\n` (literal backslash plus `n`) rather than `\n` (an actual newline). With no unescaped newline, the CSS string remained open and the stylesheet correctly yielded zero rules. The new Stage 500 fixture used a real newline and passed the lower-level and public API checks.
- [x] Corrected the original fixture to use an actual LF and removed temporary diagnostic code; production parser behavior did not require another change for this mismatch.
- [x] Go [50434891325](https://github.com/jilieryuyi/go-headless/actions/runs/50434891325) also exposed unrelated existing variable-backed shorthand/malformed-token failures on Ubuntu/Windows. CSS Fuzz [50434891299](https://github.com/jilieryuyi/go-headless/actions/runs/50434891299) passed relative-selector, comment-removal, and custom-property cycle-graph fuzz stages; declaration-scanner fuzz was still running when checked.
- [x] The first public-API validation attempt [50435169411](https://github.com/jilieryuyi/go-headless/actions/runs/50435169411) did not reach tests: an over-broad test-only replacement changed unrelated loop variables, causing compile errors; CSS Fuzz [50435169364](https://github.com/jilieryuyi/go-headless/actions/runs/50435169364) was skipped after the build failure.
- [x] Restored the unrelated test loops and corrected the new API assertions to use the table row variable only within their own loop.
- [ ] Revalidate corrected exact-head Go [50435268341](https://github.com/jilieryuyi/go-headless/actions/runs/50435268341) and CSS Fuzz [50435268297](https://github.com/jilieryuyi/go-headless/actions/runs/50435268297).
- [x] Corrected the test fixture; no further production change was needed because the original source contained a literal backslash-n, not an unescaped newline.
- [x] CSS Fuzz [50435593803](https://github.com/jilieryuyi/go-headless/actions/runs/50435593803) passed all five bounded stages: relative selectors, comment removal, custom-property cycle graphs, declaration scanner, and namespace at-rules.

## Status

IMPLEMENTED; TARGETED BAD-STRING REGRESSIONS PASS; FULL CI STILL HAS UNRELATED FAILURES.
