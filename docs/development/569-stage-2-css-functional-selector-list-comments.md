# Stage 569 — Functional selector-list comments

## Goal
Verify comments are ignored as CSS tokens around selector-list separators and inside nested functional pseudo-class arguments.

## Scope
- Comments around commas in `:is()`, `:where()`, and `:not()` selector lists.
- Comments containing commas, parentheses, or pseudo-like text do not create or remove selector branches.
- Nested functional pseudo-classes retain their selector matching and specificity semantics.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed selector-list parsing and comment handling for `:is()`, `:where()`, and `:not()`.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSFunctionalSelectorListCommentBoundaries` in root `css_test.go` for `:is()`, `:where()`, and `:not()` selector lists.
- [x] Covered comment-contained commas and fake nested `:has()` text; asserted successful parsing and matching.
- [x] No production change indicated; existing selector-list splitting and tokenization already elide comments.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 570.

## Acceptance
- Comments do not alter selector-list branch count or comma splitting.
- Nested pseudo-class parsing remains valid.
- Matching and specificity are unchanged by comment insertion.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50449589796](https://github.com/jilieryuyi/go-headless/actions/runs/50449589796): queued.
- CSS relative-selector Fuzz [50449589827](https://github.com/jilieryuyi/go-headless/actions/runs/50449589827): queued.
- Exact-head validation remains pending; CI delay does not block Stage 570.
