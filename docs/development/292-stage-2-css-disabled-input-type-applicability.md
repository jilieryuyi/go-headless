# Stage 292 — Disabled-state input-type applicability matrix

## Goal

Lock down that `:enabled` and `:disabled` apply to every input type, including missing, empty, and unknown type values, without conflating input-type applicability with constraint-validation or readonly applicability.

## Plan and progress

- [x] Inspect the `:enabled` / `:disabled` matcher and confirm it gates by the input element, not by input type.
- [x] Review existing disabled-state and input-type test coverage.
- [x] Add a colocated input-type matrix to `css_disabled_state_test.go`.
- [x] Cover direct disabled attributes and disabled-fieldset inheritance for text, hidden, checkbox, submit, missing, empty, and unknown input types.
- [x] Cover missing, empty, and unknown type fallback without treating these as non-input elements.
- [ ] Run focused/full CGO-disabled tests and vet; record exact-head cross-platform CI independently. The GitHub commit-workflow lookup returned no run for the test commit; no local Go execution is available in this session.
- [x] Update roadmap and stage record with implementation and verification evidence.

## Scope

Static HTML attribute state only. Runtime IDL property changes and form submission behavior remain out of scope. Tests stay beside the CSS pseudo-class implementation in the repository root.

## Status

IMPLEMENTATION AND REGRESSION TESTS COMMITTED; VALIDATION PENDING. Test commit: [5d39720b](https://github.com/jilieryuyi/go-headless/commit/5d39720bfe0e2b6a7f2f61e4d3a356c86309a805). Added 42 selector expectations: 21 positive matches and 21 negative matches across direct and fieldset-inherited states. Exact test-commit Actions run [50312450894](https://github.com/jilieryuyi/go-headless/actions/runs/50312450894) is queued; no test/vet success is claimed. No test/vet or CI success is claimed. CI queue/failure does not block the next development increment.
