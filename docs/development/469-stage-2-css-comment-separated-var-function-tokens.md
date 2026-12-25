# Stage 469 — Comment-separated CSS var() function tokens

## Goal

Verify that comments between the `var` identifier and its opening parenthesis are handled consistently by dependency graph extraction and runtime substitution. Such comments are removed during CSS token processing and must not hide a real dependency edge.

## Planned changes

- Audit `findCSSVarFunctionOpen`, `cssCustomPropertyReferences`, and `resolveCSSVariablesWithCycle` handling of comments after the function identifier.
- Add a two-node custom-property cycle where both var() function tokens contain comments before their opening parentheses; the cycle must be detected and inherited values restored.
- Add an acyclic comment-separated var() reference and a normal-property consumer to verify substitution.
- Add a nested fallback case with comments around nested function tokens to verify both graph discovery and runtime fallback behavior.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 470.

## Progress

- [x] Audit `findCSSVarFunctionOpen`: it consumes comments after the complete identifier before checking for `(`; both `cssCustomPropertyReferences` and runtime substitution use this scanner.
- [x] Add `TestCSSCommentSeparatedVarFunctionTokens` in root `css_test.go`, covering a two-node cycle, an acyclic nested fallback reference, and an ordinary-property consumer with comments between function identifiers and opening parentheses.
- [x] No implementation change indicated by source audit; graph extraction and runtime substitution share the comment-aware function-token scanner.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `5b6373e4e74e2550fd15e4034316682c02b64f03` checked; workflow runs: CSS Fuzz in_progress [50428729279](https://github.com/jilieryuyi/go-headless/actions/runs/50428729279); Go queued [50428729283](https://github.com/jilieryuyi/go-headless/actions/runs/50428729283).

## Status

IMPLEMENTED; VALIDATION PENDING.
