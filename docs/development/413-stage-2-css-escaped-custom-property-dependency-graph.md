# Stage 413 — CSS custom-property escaped-name dependency graph consistency

## Goal

Ensure escaped custom-property names resolve identically in declaration parsing, dependency graph construction, cycle detection, and computed-value substitution.

## Planned changes

- Add a graph regression where differently escaped spellings refer to the same decoded custom-property name.
- Cover a cycle whose edge uses an escaped reference and verify every decoded cycle member is invalidated.
- Cover an acyclic escaped reference inside a nested fallback and verify ordinary use-site recovery.
- Keep tests in root `css_test.go`; modify `css.go` only if graph and resolver behavior diverge.

## Progress

- [x] Stage 412 now handles comments around `var()`, comments between function name and opener, and comments containing delimiter-like punctuation.
- [x] Add `TestCSSCustomPropertyCycleGraphDecodesEscapedReferenceNames` in root `css_test.go` (`81ee2c7`, assertion refinement `cfa7417`) covering escaped cycle edges, non-cycle dependents, independent properties, and acyclic escaped fallback references.
- [x] Add `TestCSSComputedStyleResolvesEscapedCustomPropertyCycleNames` in root `css_test.go` (`81ee2c7`) for escaped declarations/references, cycle invalidation, and outer use-site fallback recovery.
- [x] Graph and resolver both decode escaped identifiers to the same canonical custom-property names; no `css.go` change was justified.
- [ ] Go CI [50421084146](https://github.com/jilieryuyi/go-headless/actions/runs/50421084146) and CSS fuzz [50421084206](https://github.com/jilieryuyi/go-headless/actions/runs/50421084206) are queued for final test commit `cfa7417`. Local Go tests/vet have not been run. CI does not block Stage 414.

## Status

IMPLEMENTED; VALIDATION PENDING.
