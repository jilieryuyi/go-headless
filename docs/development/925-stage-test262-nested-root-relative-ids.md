# Stage 925 — Verify nested Test262 discovery roots

**Status: colocated regression test committed; exact-head CI pending.**

- [x] Verify discovery under a multi-component root returns IDs relative to that root, not repository-relative paths.
- [x] Verify nested harness content remains excluded and result ordering remains deterministic.
- [x] Keep the regression in the existing js/test262_discovery_test.go.
- [ ] Run focused JS tests and inspect exact-head CI; repair failures without blocking subsequent development.

Regression test: a14d7fcd0589fa183b029c95943cbfc866542b04.
