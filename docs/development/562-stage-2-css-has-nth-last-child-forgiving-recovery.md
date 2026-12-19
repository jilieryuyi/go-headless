# Stage 562 — Forgiving recovery inside nested nth-last-child selectors

## Goal
Exercise interaction between the forgiving relative-selector list accepted by `:has()` and the unforgiving `of` selector list accepted by `:nth-last-child()`.

## Scope
- A `:has()` branch containing an invalid nested nth-last-child `of` list must be discarded while a separate valid relative branch survives.
- A relative branch whose nested nth-last-child argument is invalid must not become a valid branch merely because another nested alternative exists.
- If every relative branch is invalid, the containing `:has()` selector is rejected.
- Keep CSS tests in root `css_test.go`; modify production code only when demonstrated by a regression.

## Progress
- [x] Reviewed existing relative-selector parsing and forgiving/unforgiving selector-list handling.
- [x] Archived this plan before implementation.
- [ ] Add and validate colocated recovery tests.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 563.

## Acceptance
- Invalid nested nth-last-child selector lists do not leak into valid matching branches.
- A valid sibling relative branch still works when another branch is discarded.
- An all-invalid `:has()` is rejected.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
