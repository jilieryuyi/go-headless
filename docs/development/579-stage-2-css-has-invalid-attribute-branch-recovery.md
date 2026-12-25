# Stage 579 — Invalid attribute branches in `:has()`

## Goal
Verify malformed attribute-selector branches are discarded by `:has()` forgiving relative-selector list parsing without suppressing valid sibling branches.

## Scope
- Invalid attribute branch plus valid relative sibling.
- All-invalid `:has()` relative lists are rejected.
- Following CSS rules remain parseable after invalid `:has()` selectors.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute-selector failure handling inside `parseCSSRelativeSelectorList`.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSHasInvalidAttributeBranchRecovery` in root `css_test.go`.
- [x] Verified a valid `.target` branch survives a malformed attribute branch, an all-invalid `:has()` rule is dropped, and a following `#after` rule remains parsed.
- [x] No production change indicated; current forgiving-list and stylesheet recovery behavior satisfy the cases.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 580.

## Acceptance
- A malformed attribute branch does not suppress a valid sibling relative branch.
- All-invalid `:has()` is rejected.
- Later valid stylesheet rules remain available.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50450348661](https://github.com/jilieryuyi/go-headless/actions/runs/50450348661): queued.
- CSS relative-selector Fuzz [50450348707](https://github.com/jilieryuyi/go-headless/actions/runs/50450348707): queued.
- Exact-head validation remains pending; CI delay does not block Stage 580.
