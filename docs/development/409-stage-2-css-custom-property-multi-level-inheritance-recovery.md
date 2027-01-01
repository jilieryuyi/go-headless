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
- [x] Add `TestCSSCustomPropertyInvalidOverridesRecoverAcrossMultipleInheritanceLevels` in root `css_test.go` (`61c758e`) covering invalid intermediate overrides, explicit `inherit`/`unset`, `initial` plus use-site fallback, and later stylesheet source order.
- [x] Existing inheritance/cascade implementation matches the targeted cases by code inspection; no `css.go` change was justified.
- [ ] Go CI [50420561435](https://github.com/jilieryuyi/go-headless/actions/runs/50420561435) and CSS fuzz [50420561476](https://github.com/jilieryuyi/go-headless/actions/runs/50420561476) are queued for `61c758e`. Local Go tests/vet have not been run in this environment. CI does not block Stage 410.

## Status

IMPLEMENTED; VALIDATION PENDING.
