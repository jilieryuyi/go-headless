# Stage 924 — Cover symlinked Test262 directory entries

**Status: colocated regression test committed; exact-head CI pending.**

- [x] Extend symlink regression coverage from JavaScript file entries to directory entries.
- [x] Verify discovery rejects a symlinked directory before traversing an outside target.
- [x] Keep coverage in the existing js/test262_discovery_test.go; no new test file or implementation change.
- [ ] Verify focused JS tests and exact-head CI across Ubuntu, macOS, and Windows; fix failures and continue development.

Regression test: df3b7473afabccd6441bfb501cdbf32092a4723e.
