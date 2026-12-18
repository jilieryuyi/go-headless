# Stage 236 — CSS :checked fixture applicability

## Goal

Correct legacy CSS regression fixtures so checked inputs explicitly use a checkbox type, matching the already-implemented and documented :checked applicability contract.

## Plan and progress

- [x] Inspect Stage 235 CI baseline failures and their exact assertions.
- [x] Confirm :checked is intentionally limited to checkbox/radio inputs and selected options.
- [x] Correct the two root css_test.go fixtures that currently use an implicit text input.
- [ ] Run focused/full tests and vet; record exact-head CI status.

## Scope

- Test-only correction; do not broaden :checked to ordinary text inputs.
- Keep all CSS tests in root css_test.go.
- Continue Stage 235 validation independently; CI failures do not block subsequent increments.

## Baseline

- Stage 234 test CI run 50288967706 failed on Ubuntu and Windows because the fixtures expected an implicit text input to match :checked.
- The same run exposed a separate numeric range validity composition failure, addressed in Stage 235.

## Commits

- Plan: pending.
- Test correction: 7d9b3fab71c1df486786fe37b941c4aeca2f9b8a.
- Verification: pending.
