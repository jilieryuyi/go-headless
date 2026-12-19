# Stage 499 — Align comment-separated var() tests with CSS function-token boundaries

## Goal

Correct the regression fixture that currently expects whitespace-separated `var` and `(` tokens to be treated as a function. CSS comments are removed during tokenization, but whitespace remains: `var/**/(...)` forms a function token, while `var /* comment */ (...)` does not.

## Planned changes

- Change positive fixtures to use comments directly adjacent to the function name/open parenthesis.
- Add a negative regression proving whitespace-separated `var` and `(` are not treated as a var() function and do not create custom-property dependency edges.
- Preserve coverage for comments embedded in function names and nested fallback functions.
- Keep tests beside `css.go` in root `css_test.go`.
- Track Go and CSS Fuzz CI; continue to Stage 500 regardless of unrelated failures.

## Progress

- [x] CI run [50434011493](https://github.com/jilieryuyi/go-headless/actions/runs/50434011493) showed `TestCSSCommentSeparatedVarFunctionTokens` failing because the fixture used whitespace around comments and expected function-token joining.
- [ ] Correct positive fixtures to comment-adjacent token syntax.
- [ ] Add negative whitespace-separated token coverage.
- [ ] Record exact-head CI.

## Status

PLANNED.
