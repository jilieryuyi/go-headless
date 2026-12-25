# Stage 929 — Verify Test262 discovery directory-walk errors

**Status: colocated regression test committed; exact-head CI pending.**

- [x] Inject a directory ReadDir failure below the Test262 root after a valid case is encountered.
- [x] Verify the error identifies the failing directory and preserves the underlying filesystem error.
- [x] Verify discovery returns no partial result slice after traversal failure.
- [x] Keep the custom filesystem and test in the existing js/test262_discovery_test.go.
- [ ] Run focused discovery tests, full tests and vet; inspect exact-head CI and repair failures while continuing development.

Regression test: 2e8d5a2983e7545fc4930bdea3fd6d8bfb3a423c.
