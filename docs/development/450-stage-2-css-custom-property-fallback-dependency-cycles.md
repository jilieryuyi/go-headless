# Stage 450 — CSS custom-property cycles through fallback dependencies

## Goal

Strengthen regression coverage for custom-property dependency cycles whose references occur inside nested `var()` fallback arguments. Verify that cycle invalidation is isolated to participating properties, inherited computed values are restored where available, and consumers can use their own fallback.

## Planned changes

- Audit `cssCustomPropertyReferences`, `findCSSCustomPropertyCycles`, and custom-property inheritance recovery before changing implementation.
- Add focused cases for a self-cycle reachable only through a nested fallback and a mutual cycle whose edges occur in fallback arguments.
- Verify cyclic local declarations recover inherited custom-property values without invalidating unrelated custom properties.
- Verify an ordinary property consuming an invalid cyclic custom property can use its own `var()` fallback.
- Keep all tests in root `css_test.go`; modify `css.go` only when a focused regression demonstrates a defect.
- Run focused tests, full tests, and `go vet` when execution is available; record exact results. Check CI on the exact test commit.
- CI failures, queued jobs, or unavailable local execution do not block the next development stage.

## Progress

- [ ] Audit dependency graph and inheritance recovery paths.
- [ ] Add focused fallback-cycle regression tests in root `css_test.go`.
- [ ] Fix implementation only if a regression demonstrates incorrect behavior.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI status and update roadmap.

## Status

PLANNED.
