# Stage 495 — Normalize comments at CSS var() fallback boundaries

## Goal

Fix the focused fallback-token defect reported by the Go suite: comments at the beginning of a `var()` fallback leave leading whitespace in the substituted value, despite the existing contract that comment-only boundary syntax is removed before fallback evaluation.

## Planned changes

- Add/retain regression cases for comments immediately after the fallback comma, including comments containing comma/closing delimiters.
- Normalize comments before trimming only the fallback's outer CSS whitespace; preserve whitespace and comment-like text inside quoted strings and nested component values.
- Keep tests beside `css.go` in root `css_test.go`.
- Run focused/full tests and vet when CI becomes available; do not block Stage 496 on unrelated failures.

## Progress

- [x] Identified failing cases in Go run [50433573000](https://github.com/jilieryuyi/go-headless/actions/runs/50433573000): `TestCSSVarCommentsDoNotBreakFunctionTokensOrDependencyScanning` and `TestCSSVarCommentsInsideArgumentNamesAreIgnored` produce a leading space in fallback substitution.
- [x] Updated `splitCSSVarArguments` to remove comments before trimming fallback boundary whitespace; comment removal remains quote-aware, so quoted comment-like text is preserved.
- [ ] Verify focused/full tests and vet on the exact implementation head.

## Status

PLANNED.
