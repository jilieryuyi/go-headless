# Stage 922 — Reject symlinked Test262 discovery roots

**Status: implementation and colocated regression test committed; exact-head CI pending.**

- [x] Audit the root-path boundary separately from symlink entries encountered during recursive walking.
- [x] Inspect the root's parent directory entry before fs.Stat can follow a symbolic link.
- [x] Reject a symlink supplied as the Test262 discovery root.
- [x] Add the regression to the existing js/test262_discovery_test.go; do not create another test file.
- [ ] Verify focused JS tests and exact-head CI on Ubuntu, macOS, and Windows; fix failures and continue development.

Implementation and test commits are recorded in the repository history. CI remains non-blocking.
