# Stage 533 — Stylesheet cascade integration for comment-aware functional selectors

## Goal
Validate that comment-aware functional selectors work through the actual stylesheet pipeline: HTML style extraction, CSS rule parsing, selector matching, cascade, and computed-style lookup.

## Scope
- Add a document containing a style element with :nth-child(An+B of ...) and :lang() selectors containing comments.
- Verify matching declarations are applied only to the intended elements.
- Verify quoted comment-like text inside functional selector strings does not become a valid selector after stylesheet parsing.
- Cover a nested :has() relative selector with comment-separated compound fragments.
- Keep CSS tests in root css_test.go; change production code only when the integration tests demonstrate a defect.

## Progress
- [x] Inspected parseCSS, collectCSSRules, computeNodeStyleCached, and existing functional-selector integration tests.
- [x] Added a document/style-element integration fixture covering comment-aware `:nth-child()`, `:lang()`, and `:has()` rules.
- [x] Verified declarations reach the expected nodes through `collectCSSRules` and `computeNodeStyle`.
- [x] Verified a quoted comment-like `:lang()` selector is rejected by the stylesheet pipeline.
- [x] No additional production defect demonstrated; no production code changed in this stage.
- [x] Removed stale duplicate PLANNED entries for completed Stages 530–532 from the roadmap.
- [x] Exact-commit Go run [4580](https://github.com/jilieryuyi/go-headless/actions/runs/50443368425): Ubuntu and Windows test/vet steps passed; macOS remained queued at last check.
- [x] Exact-commit CSS Fuzz run [758](https://github.com/jilieryuyi/go-headless/actions/runs/50443368449) was running its relative-selector fuzz phase at last check.
- [ ] Complete macOS and remaining CSS Fuzz phases; CI failures/queue delays do not block Stage 534.

## Status
IMPLEMENTED; VALIDATION PENDING.
