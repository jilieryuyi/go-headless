# Stage 574 — Attribute namespace name normalization

## Goal
Verify namespace-qualified attribute selectors preserve HTML/foreign-content name-case rules when comments and escaped local-name characters are present.

## Scope
- Mixed-case local attribute names in HTML and foreign-content namespaces.
- Escaped local-name punctuation adjacent to namespace separators/comments.
- Ensure case-insensitive handling does not leak across namespace boundaries.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed namespace-qualified attribute matching and existing namespace-sensitive case behavior.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSAttributeNamespaceNameNormalizationWithComments` in root `css_test.go` for comment-bearing namespaced `viewBox`, case-mismatched `viewbox`, escaped `view\42 ox`, and escaped HTML `data\2d state`.
- [x] Verified foreign-content namespace attribute names remain case-sensitive and CSS escapes decode to the intended local names.
- [x] No production change indicated; existing namespace-aware matching and escape decoding cover these cases.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 575.

## Acceptance
- HTML attribute matching retains its defined case behavior.
- Foreign-content attribute names retain case sensitivity.
- Escaped local-name characters and comment boundaries do not corrupt namespace parsing.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50449969072](https://github.com/jilieryuyi/go-headless/actions/runs/50449969072): queued.
- CSS relative-selector Fuzz [50449969223](https://github.com/jilieryuyi/go-headless/actions/runs/50449969223): queued.
- Exact-head validation remains pending; CI delay does not block Stage 575.
