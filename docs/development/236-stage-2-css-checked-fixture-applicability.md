# Stage 236 — CSS :checked fixture applicability

## Goal

Correct legacy CSS regression fixtures so checked inputs explicitly use a checkbox type, matching the already-implemented and documented :checked applicability contract.

## Plan and progress

- [x] Inspect Stage 235 CI baseline failures and their exact assertions.
- [x] Confirm :checked is intentionally limited to checkbox/radio inputs and selected options.
- [x] Correct the two root css_test.go fixtures that currently use an implicit text input.
- [x] Confirm both corrected :checked fixtures pass in subsequent full-suite CI logs.
- [ ] Complete exact-head cross-platform CI; Stage 236 run 50289357993 was blocked only by the separate Stage 237 default-button fixture, while descendant run 50289453012 passed Ubuntu tests/vet.

## Scope

- Test-only correction; do not broaden :checked to ordinary text inputs.
- Keep all CSS tests in root css_test.go.
- Continue Stage 235 validation independently; CI failures do not block subsequent increments.

## Baseline

- Stage 234 test CI run 50288967706 failed on Ubuntu and Windows because the fixtures expected an implicit text input to match :checked.
- The same run exposed a separate numeric range validity composition failure, addressed in Stage 235.

## Commits

- Plan: 7c35354caf37f5d3a839d07616550d704ab0c67d.
- Test correction: 7d9b3fab71c1df486786fe37b941c4aeca2f9b8a.
- Verification: :checked fixtures passed on Ubuntu and Windows in run 50289357993; that run failed only on the separate outer-default assertion. Descendant run 50289453012 passed Ubuntu and Windows tests/vet; macOS remains queued.
