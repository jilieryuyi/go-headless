# Stage 923 — Reject symlink components in Test262 roots

**Status: implementation and colocated regression test committed; exact-head CI pending.**

- [x] Extend root validation from the final path component to every component in the supplied root.
- [x] Reject symlinked ancestors before filesystem Stat or recursive walking can traverse them.
- [x] Add an ancestor-symlink regression to the existing js/test262_discovery_test.go.
- [ ] Verify focused JS tests and exact-head CI across Ubuntu, macOS, and Windows; repair failures and continue development.

Implementation: da06cade67d220a375b0e525479e3241cf167133; regression test: e81eb2b83dc36b5a2a68b599b07b5a67ab109c5f.
