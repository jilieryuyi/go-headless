# Stage 430 — CSS variable-backed border shorthand style and color token isolation

## Goal

Ensure style and color tokens in variable-backed `border` shorthand do not get mistaken for width components, and that the unique width token is extracted regardless of token order.

## Planned changes

- Cover width before and after style/color tokens.
- Cover named color, hexadecimal color, and supported style keywords.
- Ensure style/color-only declarations do not synthesize width longhands.
- Keep tests in root `css_test.go`; change implementation only for demonstrated defects.
- Track Go CI and CSS fuzz independently. CI does not block Stage 431.

## Progress

- [x] Stages 428–429 cover named width keywords, non-negative pixel lengths, unitless zero, and case-insensitive matching.
- [x] Add `TestCSSVarBorderShorthandWidthExtractionIgnoresStyleAndColorOrder` in root `css_test.go` (`2cd9766`), covering width-first, width-last, hex-color-before-width, and style/color-only substitutions.
- [x] Existing width-token classification already ignores supported style/color tokens and extracts a unique width regardless of token order; no implementation change was required.
- [ ] Go CI [50423029410](https://github.com/jilieryuyi/go-headless/actions/runs/50423029410) is queued for the stage plan commit; test commit run not yet reflected in latest Actions listing. CSS fuzz [50422990908](https://github.com/jilieryuyi/go-headless/actions/runs/50422990908) is in progress. Local Go tests/vet have not been run. CI does not block Stage 431.

## Status

IMPLEMENTED; VALIDATION PENDING.
