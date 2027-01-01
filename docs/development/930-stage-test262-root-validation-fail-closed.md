# Stage 930 — Fail closed on unverifiable Test262 roots

**Status: implementation and colocated regression test committed; exact-head CI pending.**

- [x] Stop ignoring filesystem errors while reading root parent components for symlink validation.
- [x] Return a contextual error rather than continuing to Stat/WalkDir when root safety cannot be established.
- [x] Add a custom-filesystem regression where Stat could otherwise see a valid root but parent ReadDir fails.
- [x] Verify no cases are returned when root validation is incomplete.
- [x] Keep regression coverage in the existing js/test262_discovery_test.go.
- [ ] Run focused discovery tests, full tests and vet; inspect exact-head CI and repair failures while continuing development.

Implementation: 4f36f3310c5dfc596a75c892a7dc1f5ee1fe9d51.
Regression test: 8266900fc52a0bb1babe0c1d68ef3fddce5b5aae.
