# Stage 928 — Verify Test262 scheduler contract

**Status: colocated scheduler regressions committed; exact-head CI pending.**

- [x] Verify explicit case skips take precedence over unsupported requirements.
- [x] Verify feature skips take precedence over unsupported requirements.
- [x] Verify unsupported feature, flag, and include reasons retain metadata order.
- [x] Keep tests in the existing js/test262_scheduler_test.go.
- [ ] Run focused scheduler/discovery tests, full tests and vet; inspect exact-head CI and repair failures without blocking continued development.

Regression tests: c1af741ff5cf44f7138115183ae43b4d2cf38447.
