# Stage 568 — Functional pseudo argument comments

## Goal
Verify comments are consistently removed before parsing CSS functional pseudo-class arguments that use selector lists, nth formulas, or language ranges.

## Scope
- Comments inside `:nth-child(... of ...)` and `:nth-last-child(... of ...)` do not alter formula or selector-list parsing.
- Comments inside `:lang()` do not alter comma-separated language ranges.
- Comment contents containing commas, parentheses, and pseudo-like text are ignored as comment tokens.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Inspected comment removal in nth-argument normalization and language-range parsing.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSFunctionalPseudoCommentBoundaries` in root `css_test.go` for nth-child, nth-last-child, and lang functional arguments.
- [x] Covered commas, parentheses, and fake nested `:has()` text inside comments; all selectors are asserted to parse and match.
- [x] No production change indicated; existing nth and language-range normalization strips comments before argument parsing.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 569.

## Acceptance
- Comments do not split nth formulas or `of` selector lists.
- Comments do not create extra `:lang()` ranges.
- Resulting selectors parse and match with expected specificity.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50449521472](https://github.com/jilieryuyi/go-headless/actions/runs/50449521472): queued.
- CSS relative-selector Fuzz [50449521475](https://github.com/jilieryuyi/go-headless/actions/runs/50449521475): queued.
- Exact-head validation remains pending; CI delay does not block Stage 569.
