# Stage 428 — CSS variable-backed border shorthand token validation

## Goal

Audit width-like token detection in substituted `border` shorthand values so malformed or unsupported tokens do not create incorrect width longhands.

## Planned changes

- Cover supported named/length width tokens and mixed style/color tokens.
- Cover function-valued width tokens such as `calc(...)` where supported by the existing length parser.
- Ensure invalid width-like tokens do not create width candidates.
- Keep tests in root `css_test.go`; change implementation only for demonstrated defects.
- Track Go CI and CSS fuzz independently. CI does not block Stage 429.

## Progress

- [x] Stage 426 prevents ambiguous multiple-width extraction.
- [x] Stage 427 verifies source-order and importance propagation.
- [x] Add `TestCSSVarBorderShorthandRecognizesNamedWidthTokens` in root `css_test.go` (`8d1ad71`), covering `thin`, `medium`, `thick`, supported pixel lengths, and rejection of a negative pixel token.
- [x] Source review found `expandCSSDeclaration` only used `layoutLengthValue`, which accepts non-negative `px` values (and zero) but omitted the CSS named border-width keywords.
- [x] Add `isCSSBorderWidthComponent` and recognize `thin`/`medium`/`thick` case-insensitively while retaining the existing supported pixel-length subset (`775254d`). The current layout length parser does not support `calc()`, so no claim of calc support is made.
- [ ] Go CI [50422901260](https://github.com/jilieryuyi/go-headless/actions/runs/50422901260) and CSS fuzz [50422901333](https://github.com/jilieryuyi/go-headless/actions/runs/50422901333) are queued for implementation commit `775254d`. Local Go tests/vet have not been run. CI does not block Stage 429.

## Status

IMPLEMENTED; VALIDATION PENDING.
