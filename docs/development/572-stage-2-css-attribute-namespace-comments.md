# Stage 572 — Attribute namespace selector comments

## Goal
Verify comment removal preserves CSS attribute namespace selector semantics, including escaped namespace prefixes and wildcard/empty namespace forms.

## Scope
- Comments adjacent to namespace separators (`|`) do not corrupt token boundaries.
- Escaped namespace prefixes remain identifiers, not comment delimiters.
- Wildcard and empty namespace matching retain their intended behavior.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute namespace parsing and comment normalization from Stages 565–567.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSAttributeNamespaceCommentBoundaries` in root `css_test.go` for named, escaped, wildcard, and empty namespace prefixes adjacent to comments.
- [x] Verified named/escaped prefixes select SVG attributes, wildcard selects both namespaces, and empty prefix selects only unnamespaced attributes.
- [x] No production change indicated; existing comment stripping and namespace matching cover these cases.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 573.

## Acceptance
- Comment adjacency does not change namespace tokenization.
- Escaped prefixes are decoded correctly.
- Wildcard and empty namespace selectors retain their semantics.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50449806606](https://github.com/jilieryuyi/go-headless/actions/runs/50449806606): queued.
- CSS relative-selector Fuzz [50449806612](https://github.com/jilieryuyi/go-headless/actions/runs/50449806612): in progress.
- Exact-head validation remains pending; CI delay does not block Stage 573.
