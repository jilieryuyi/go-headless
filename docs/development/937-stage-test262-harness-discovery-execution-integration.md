# Stage 937 — Integrate Test262 discovery, harness loading, and execution

**Status: integration regression test committed; exact-head CI pending.**

- [x] Extend the existing discovery-to-execution integration fixture with a declared harness include.
- [x] Load the include through `loadTest262Includes` from the synthetic harness filesystem.
- [x] Pass the loaded source into `executeTest262Suite` and make the passing case depend on its exported global.
- [x] Preserve the existing PASS/SKIP/UNSUPPORTED/FAIL result and count assertions.
- [x] Keep the integration test in `js/test262_discovery_test.go`; no new test file.
- [ ] Run focused discovery/harness/executor tests and exact-head CI on Linux, Windows, and macOS.

Test commit: 1d6877d89665803daf16e0d2514767330b9f521a.
