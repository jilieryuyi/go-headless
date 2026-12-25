# Stage 496 — Preserve internal comments while trimming var() fallback boundaries

## Goal

Correct the Stage 495 over-broad comment removal. The fallback parser must trim comments only when they occur at the outer argument boundaries, while preserving comments inside nested functions and component values. This keeps token-preserving parser behavior and avoids treating comment contents as delimiters.

## Planned changes

- Add a helper that trims CSS whitespace and leading/trailing comments without deleting interior comments.
- Use the helper for the fallback portion returned by `splitCSSVarArguments`; retain full comment elision for the custom-property name.
- Add focused unit cases for leading/trailing comments, multiple boundary comments, nested function comments, and quoted comment markers.
- Keep tests in root `css_test.go` beside `css.go`.
- Run focused/full tests and vet through CI; failures elsewhere remain tracked and do not block Stage 497.

## Progress

- [x] CI exposed existing parser contract failures: `TestCSSFunctionEndIgnoresCommentedDelimiters` expects interior fallback comments to survive argument splitting.
- [x] Added `trimCSSWhitespaceAndBoundaryComments` and applied it only to the fallback segment; custom-property names retain comment elision.
- [x] Added colocated tests for multiple leading/trailing comments, interior comments, nested function comments, quoted markers, and complete fallback parsing.
- [x] Exact implementation/test-head CI queued: Go [50433866492](https://github.com/jilieryuyi/go-headless/actions/runs/50433866492) (Ubuntu/Windows running, macOS queued) and CSS Fuzz [50433866511](https://github.com/jilieryuyi/go-headless/actions/runs/50433866511) (running). Final conclusions pending.

## Status

IMPLEMENTED; VALIDATION FAILED/IN PROGRESS.
