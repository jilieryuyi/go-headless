# Stage 933 — Validate Test262 IDs at the suite execution boundary

**Status: implementation and colocated regression tests committed; exact-head CI pending.**

- [x] Revalidate every externally supplied scheduled-case ID before sorting or executing the suite.
- [x] Reject empty and whitespace-padded IDs, absolute paths, dot segments, repeated separators, and backslash-containing IDs.
- [x] Preserve atomic failure: invalid input returns an empty summary without executing earlier valid cases.
- [x] Keep regression coverage in the existing `js/test262_executor_test.go`; no new test file.
- [ ] Run focused executor/scheduler/discovery tests, full tests, vet, and cross-platform exact-head CI; repair failures.

Implementation: `8618764a2144aee2e3700f71baf55748082ac00a`.
Regression tests: `1d627507b1e8a53a7a4d879e63939bf8c7aca97d`.
