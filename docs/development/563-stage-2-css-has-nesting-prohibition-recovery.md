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
- [ ] Add and validate recovery tests.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 564.

## Acceptance
- Nested `:has()` relative branches are discarded.
- A valid sibling relative branch still matches.
- All-invalid outer `:has()` selectors are rejected.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
