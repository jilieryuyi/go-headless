# Stage 848 — Pinned Test262 fixture compatibility probes

**Status: plan archived; fixture selection and implementation in progress**

## Goal

Validate the current metadata/discovery/executor/assertion pipeline against a small, reproducible set of real upstream Test262 tests from the repository's already documented pinned revision, without implying suite conformance.

## Source pin and provenance

- Upstream: https://github.com/tc39/test262
- Revision: `2d7b22ad527737bf5017469aacffb5fa7ba19c60` (the pin already recorded in `js/test262/README.md`)
- Fixtures must retain their original relative paths and upstream copyright/license headers.
- Do not vendor the full upstream suite or dynamically fetch it during tests.

## Scope and acceptance criteria

- [x] Confirm the pinned revision and inspect existing discovery, harness loader, scheduler, executor, and README boundaries.
- [ ] Select a small number of stable, classic-script upstream cases whose features are currently implemented.
- [ ] Vendor selected fixture source under `js/test262/fixtures/<upstream-relative-path>`, preserving headers and path provenance.
- [ ] Add fixture manifest with upstream revision, exact paths, include requirements, and expected support classification.
- [ ] Add Go integration tests that discover fixtures through `fstest.MapFS` or `os.DirFS`, load only explicit includes, and assert actual PASS/FAIL/UNSUPPORTED results.
- [ ] Keep tests beside Test262 implementation in `js/test262_fixture_test.go`.
- [ ] Clearly distinguish upstream fixture probes from broad conformance evidence; unsupported features remain explicit.
- [ ] Update README, master plan, and roadmap with exact fixture inventory and results.
- [ ] Run focused/full/race/vet checks where execution is available; inspect exact-head CI separately. CI does not block further work.

## Out of scope

- Full upstream Test262 checkout or automated updates.
- Async/module/realm/agent tests, complete harness support, and changes that mark unsupported capabilities as PASS.
- Claiming any meaningful percentage of Test262 conformance from this small fixture set.

## Verification record

GitHub source edits do not execute Go commands. Record only actual command and exact-head CI outcomes after implementation.
