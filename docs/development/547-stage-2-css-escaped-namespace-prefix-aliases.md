# Stage 547 — Escaped namespace prefix aliases and decoded binding identity

## Goal
Verify escaped namespace prefix spellings are decoded before namespace binding lookup and that equivalent spellings share one binding identity.

## Scope
- Declare a namespace using a hexadecimal-escaped prefix and reference it using the plain spelling.
- Reference the same namespace using an escaped selector prefix.
- Redeclare the decoded prefix through its plain spelling and verify last-declaration behavior applies across spellings.
- Keep all CSS regressions in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Reviewed existing escaped identifier and namespace redeclaration coverage.
- [ ] Add escaped declaration/selector alias regressions.
- [ ] Verify mixed escaped/plain redeclaration updates one decoded prefix binding.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 548 regardless of CI queue/failure.

## Acceptance
- Escaped and plain spellings that decode to the same CSS identifier resolve to the same namespace prefix.
- Redeclaration through an equivalent spelling updates the same binding.
- Distinct decoded identifiers remain distinct.

## Status
PLANNED.
