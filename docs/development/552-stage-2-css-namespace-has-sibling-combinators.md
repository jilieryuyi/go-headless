# Stage 552 — Namespace-aware :has() sibling relative selectors

## Goal
Verify namespace-aware relative selectors using adjacent-sibling (`+`) and general-sibling (`~`) combinators inside `:has()`.

## Scope
- Cover explicit namespace prefixes in adjacent- and general-sibling relative selectors.
- Cover a nested functional selector on a later sibling.
- Verify default namespace behavior for unprefixed sibling type selectors.
- Keep all CSS regressions in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Inspected `matchesCSSHas` sibling-region traversal and relative-selector combinator matching.
- [ ] Add adjacent and general sibling regression cases with interleaved namespaces.
- [ ] Add nested functional and default namespace cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 553 regardless of CI queue/failure.

## Acceptance
- `+` only considers the immediately following element sibling.
- `~` can find a matching later sibling without crossing namespace boundaries.
- Nested functional and default namespace selector matching remains consistent.

## Status
PLANNED.
