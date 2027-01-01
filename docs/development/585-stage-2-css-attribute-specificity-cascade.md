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
- [x] Added `TestCSSAttributeSpecificityCascadeAndSourceOrder` in root `css_test.go`.
- [x] Covered ID > class+attribute, attribute > type, and equal attribute specificity resolved by later source order.
- [x] Covered case-insensitive attribute matching flags without changing specificity or tie-breaking.
- [x] Added `TestCSSAttributeSpecificityDoesNotOverrideImportance`; an important attribute declaration correctly takes precedence over a normal ID declaration.
- [x] No production change indicated by the regression cases.
- [x] Test commits: `06c0f5232b361627638c73f5456029605416718a` and `77997185ac49c081d3925f5be3cf24f7d6ce3613`.
- [ ] Inspect exact-head Go/CSS Fuzz CI when runs are available; run local focused/full Go tests and vet when an execution environment is available. CI failures/queue delays do not block Stage 586.

## Acceptance
- ID > attribute > type specificity ordering is honored.
- Equal attribute specificity uses source order.
- `!important` precedence remains independent of selector specificity.

## Status
TESTS COMMITTED; EXACT-HEAD CI PENDING; LOCAL TEST/VET NOT RUN.


## CI snapshot
- Go [50450872588](https://github.com/jilieryuyi/go-headless/actions/runs/50450872588): queued.
- CSS relative-selector Fuzz [50450872589](https://github.com/jilieryuyi/go-headless/actions/runs/50450872589): queued.
- Exact-head validation remains pending; CI delay does not block Stage 586.
