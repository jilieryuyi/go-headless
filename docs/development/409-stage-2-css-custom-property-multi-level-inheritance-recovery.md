# Stage 409 — CSS custom-property multi-level inheritance recovery

## Goal

Exercise computed custom-property inheritance through multiple DOM levels when intermediate declarations become invalid at computed-value time, and verify the interaction with CSS-wide keywords and stylesheet source order.

## Planned changes

- Add a parent/child/grandchild integration case where invalid local custom-property declarations inherit the nearest ancestor's computed value and descendants consume it through `var()`.
- Cover explicit `inherit`, `unset`, and `initial` boundaries for custom properties, including use-site fallback after `initial` makes a custom property unavailable.
- Split competing declarations across separate `style` elements to verify stylesheet source order participates in the cascade before invalid-at-computed-value recovery.
- Keep tests in root `css_test.go`; change `css.go` only if a regression demonstrates a defect.

## Progress

- [x] Confirmed Stage 407 and Stage 408 records both say `IMPLEMENTED; VALIDATION PENDING`; corrected stale `PLANNED` labels in `docs/roadmap.md`.
- [x] Reviewed `computeNodeStyleCached`, `applyCSSWideValue`, and existing custom-property tests; the targeted multi-level + multiple-stylesheet combination is not explicitly covered.
- [ ] Add regression tests to root `css_test.go`.
- [ ] Fix any demonstrated defect and run focused tests where execution is available.
- [ ] Record exact-head Go CI and CSS fuzz status; CI failure or delay does not block Stage 410.

## Status

PLANNED.
