# Stage 585 — Attribute specificity cascade ordering

## Goal
Verify cascade ordering behaves correctly when competing declarations differ by ID, attribute, and type specificity, and when attribute specificity ties fall back to source order.

## Scope
- ID selector outranks attribute selector.
- Attribute selector outranks type selector.
- Equal-specificity attribute selectors resolve by source order.
- Importance remains a separate cascade dimension.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed specificity comparison and cascade ordering logic.
- [x] Archived this plan before implementation.
- [ ] Add and validate cascade precedence cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 586.

## Acceptance
- ID > attribute > type specificity ordering is honored.
- Equal attribute specificity uses source order.
- `!important` precedence remains independent of selector specificity.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
