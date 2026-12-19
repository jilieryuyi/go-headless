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
- [ ] Add stylesheet-to-computed-style regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 534.
- [ ] Clean stale duplicate PLANNED entries for completed Stages 530–532 in docs/roadmap.md.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
