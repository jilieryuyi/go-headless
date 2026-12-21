# Stage 927 — Verify Test262 discovery read-error propagation

**Status: colocated regression test committed; exact-head CI pending.**

- [x] Inject a filesystem Open/read failure for a later JavaScript case while an earlier valid case has already been discovered.
- [x] Verify the returned error identifies the relative case path and underlying read failure.
- [x] Verify no partial discovery result escapes on read failure.
- [x] Keep the custom filesystem and regression in the existing js/test262_discovery_test.go.
- [ ] Run focused JS tests, full tests and vet; inspect exact-head CI and repair failures without stopping subsequent work.

Regression test: 62420e96bf501387cac20f71496e7e6f3b797fa0.
