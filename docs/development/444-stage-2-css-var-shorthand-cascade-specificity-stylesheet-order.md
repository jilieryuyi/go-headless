# Stage 444 — CSS variable-backed shorthand cascade specificity and stylesheet order

## Goal

Verify that longhands expanded from variable-backed shorthands retain the originating declaration's cascade metadata across selector specificity, stylesheet boundaries, source order, and importance.

## Planned changes

- Add regression coverage for a higher-specificity longhand overriding a variable-backed shorthand.
- Add inverse coverage where a higher-specificity variable-backed shorthand overrides a lower-specificity longhand.
- Verify equal-specificity declarations across separate style blocks follow source order in both directions.
- Verify important variable-backed shorthand/longhand conflicts preserve importance and specificity.
- Keep tests beside the CSS module in root `css_test.go`; modify `css.go` only if a regression test demonstrates a defect.
- CI status is recorded but must not block Stage 445.

## Progress

- [x] Audit `cssCandidate`, `applyCandidate`, and variable-backed shorthand expansion metadata propagation.
- [ ] Add integrated cascade regression tests.
- [ ] Fix any demonstrated defect.
- [ ] Record local test/vet evidence when available.
- [ ] Record exact-head Go CI and CSS fuzz results independently.

## Status

PLANNED.
