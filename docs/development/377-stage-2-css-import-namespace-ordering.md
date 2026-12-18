# Stage 377 — CSS @import ordering relative to @namespace declarations

## Goal

Enforce the stylesheet prelude ordering constraints around `@charset`, `@import`, and `@namespace` so an import appearing after a namespace declaration cannot be treated as a valid prelude statement or allow later namespace declarations to change selector bindings.

## Audit findings

- Stage 376 correctly prevents `@namespace` declarations after style rules and other non-prelude rules.
- The current `parseCSS` prelude flag still treats every `@import` and `@charset` statement as harmless regardless of ordering.
- In particular, `@import` after `@namespace` leaves the namespace prelude open, so a later `@namespace` can incorrectly update bindings.
- The CSS parser currently ignores imports rather than loading external stylesheets; this stage only enforces ordering and does not add network fetching.
- Tests belong in the existing root `css_test.go`, alongside the CSS parser and namespace tests.

## Planned changes

- Track the import prelude separately from the namespace declaration prelude.
- Permit `@charset` only at the beginning and `@import` only before the first `@namespace` or other non-import rule.
- Keep consecutive valid `@namespace` declarations legal after valid imports.
- Treat a late `@import` as a non-prelude rule, preventing following namespace declarations from changing selector resolution.
- Add colocated tests for valid `@charset` → `@import` → `@namespace` ordering, invalid `@import` after `@namespace`, and namespace snapshot stability.
- Run exact-head Go CI and CSS fuzzing; failures or queued jobs do not block Stage 378.

## Progress

- [x] Audit the current prelude state machine and identify the late-import ordering gap.
- [ ] Implement explicit charset/import/namespace prelude state.
- [ ] Add colocated parser regressions in `css_test.go`.
- [ ] Verify focused/full Go tests, vet, exact-head cross-platform CI, and CSS fuzzing when available.
- [ ] Update the plan, roadmap, and this record with exact commits and validation.

## Status

PLANNED; implementation and regression coverage are the next actions. Stage 376 remains independently pending macOS CI.

