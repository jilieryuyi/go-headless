# Stage 737 — CSS `:dir()` default-`auto` behavior for `bdi`

**Status: PLANNED**

## Context

HTML `bdi` elements default to automatic directionality even when the `dir` attribute is omitted. Existing CSS directionality fixtures cover non-empty Hebrew content and inherited descendant behavior, but do not explicitly cover empty or neutral-only `bdi` content inside an RTL ancestor. The HTML directionality algorithm falls back to LTR when automatic directionality finds no strong character.

## Scope and acceptance criteria

- [ ] Add selector integration fixtures for empty and neutral-only `bdi` elements nested under an RTL ancestor.
- [ ] Verify both match `:dir(ltr)` and do not match `:dir(rtl)`.
- [ ] Add mixed-script and neutral-prefix cases to lock down first-strong behavior for the default-`auto` `bdi` state.
- [ ] Keep all regressions in root `css_test.go`; change production code only if a real mismatch is reproduced.
- [ ] Track Go Test/Vet and CSS fuzz independently; do not block later work on CI delays or failures.

## Implementation plan

1. Archive this plan before modifying tests.
2. Extend the existing CSS directionality integration fixture and selector expectation table.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; update this record, master plan, and roadmap.

## Progress

- [x] Plan archived before implementation.
- [ ] Add default-`auto` `bdi` fallback and ordering cases.
- [ ] Record exact-head CI outcomes.
