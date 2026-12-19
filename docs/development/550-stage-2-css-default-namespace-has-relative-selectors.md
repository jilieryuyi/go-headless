# Stage 550 — Default namespace propagation through :has() relative selectors

## Goal
Verify stylesheet default element namespace context reaches relative selector candidates evaluated by `:has()`, including nested functional selectors and combinators.

## Scope
- Cover direct-child and descendant relative selectors containing unprefixed type selectors under a default namespace.
- Cover a nested `:is()` selector inside `:has()`.
- Include an attribute-only relative selector as a control proving default element namespaces do not constrain attribute selectors.
- Keep all CSS regressions in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Inspected `matchesCSSHas` and `matchesCSSRelativeSelector`; relative candidates use namespace-aware compound matching.
- [x] Added direct-child and descendant relative selector cases using interleaved HTML and SVG descendants.
- [x] Added nested `:is()` and attribute-only relative selector control cases.
- [x] No production-code defect demonstrated; existing namespace-aware relative matching is retained.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 551 regardless of CI queue/failure.

## Acceptance
- Unprefixed type selectors inside `:has()` honor the stylesheet default namespace.
- Nested functional selector arguments preserve the same namespace context.
- Attribute-only relative selectors remain namespace agnostic.

## Status
IMPLEMENTED; VALIDATION PENDING.

## Source correction
The appended Go test initially contained an escaped raw-string delimiter from the write payload. It was corrected in a follow-up commit before CI validation.
