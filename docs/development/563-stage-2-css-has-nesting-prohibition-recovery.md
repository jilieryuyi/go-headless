# Stage 563 — Nested `:has()` prohibition and forgiving recovery

## Goal
Lock down the selector grammar rule that `:has()` cannot be nested inside another `:has()`, including its interaction with forgiving relative-selector lists.

## Scope
- A relative branch containing nested `:has()` is invalid and discarded by the outer forgiving relative list.
- A separate valid relative branch remains usable.
- An outer `:has()` containing only nested-`:has()` branches is rejected.
- Keep CSS tests colocated in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Inspected `normalizeCSSCompound` and `containsCSSHasPseudo`; nested `:has()` is explicitly rejected.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSHasNestedHasForgivingRecovery` in root `css_test.go`.
- [x] Verified nested `:has()` branches are rejected while a valid sibling relative branch survives; all-nested branches are rejected.
- [x] No production-code change made; existing `containsCSSHasPseudo` behavior is covered. CI validation remains pending.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 564.

## Acceptance
- Nested `:has()` relative branches are discarded.
- A valid sibling relative branch still matches.
- All-invalid outer `:has()` selectors are rejected.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50449010964](https://github.com/jilieryuyi/go-headless/actions/runs/50449010964): queued.
- CSS relative-selector Fuzz [50449010842](https://github.com/jilieryuyi/go-headless/actions/runs/50449010842): queued.
- CI delays do not block Stage 564.
