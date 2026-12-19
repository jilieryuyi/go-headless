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
- [ ] Add escaped-name dependency graph and computed-style integration tests.
- [ ] Fix only demonstrated defects; record exact-head Go CI and CSS fuzz independently. CI does not block Stage 414.

## Status

PLANNED.
