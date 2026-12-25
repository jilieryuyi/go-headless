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
- [x] Add `TestCSSVarBackedShorthandCascadeSpecificityAndStylesheetOrder` in root `css_test.go`.
- [x] Cover stronger longhand and stronger shorthand specificity, equal-specificity ordering across separate style blocks in both directions, and important shorthand/longhand conflicts.
- [x] Audit confirms expanded candidates carry `important`, `specificity`, `order`, and `declarationOrder`; no implementation defect demonstrated, so no `css.go` change.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head CI: [Go 50425416035](https://github.com/jilieryuyi/go-headless/actions/runs/50425416035) queued. CI does not block Stage 445.

## Status

IMPLEMENTED; VALIDATION PENDING.
