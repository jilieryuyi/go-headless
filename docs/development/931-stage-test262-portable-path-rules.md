# Stage 931 — Verify portable Test262 filesystem path rules

**Status: colocated regression coverage committed; exact-head CI pending.**

- [x] Expand invalid-root coverage for dot segments, repeated separators, and absolute paths.
- [x] Verify io/fs slash-separated path semantics are platform-independent.
- [x] Verify a backslash is treated as an ordinary path-component character, not silently rewritten as a platform separator.
- [x] Keep coverage in the existing js/test262_discovery_test.go.
- [ ] Run focused discovery tests and cross-platform CI (Linux, macOS, Windows); fix failures and continue development.

Regression test: b5167a8ef52cc845f4f8d1eb86c5f5c75ea04326.
