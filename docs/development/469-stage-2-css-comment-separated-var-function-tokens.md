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

- [ ] Audit comment handling between function identifiers and opening parentheses.
- [ ] Add comment-separated cycle, acyclic reference, and nested-fallback regression cases in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
