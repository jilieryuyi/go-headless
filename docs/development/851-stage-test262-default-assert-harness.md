# Stage 851 — Test262 default assertion harness injection

**Status: plan archived; implementation in progress**

## Goal

Match the standard Test262 execution boundary more closely by making the baseline `assert.js` harness available to ordinary non-raw tests without requiring every fixture to declare it as an explicit include. Keep raw tests isolated from all harness source and preserve caller-supplied harness precedence.

## Scope and acceptance criteria

- [ ] Archive this plan before implementation.
- [ ] Inspect executor include ordering, raw-flag handling, pinned fixture integration, and existing harness precedence tests.
- [ ] Inject the project-maintained baseline `assert.js` source for non-raw tests only.
- [ ] Prefer caller-supplied `Includes["assert.js"]` over the built-in subset.
- [ ] Avoid loading `assert.js` twice when it is also explicitly listed in metadata includes.
- [ ] Preserve explicit loading and missing-include behavior for all other harness resources.
- [ ] Ensure raw tests receive no baseline or explicit harness source; reject raw tests that request injected includes.
- [ ] Add executor tests for implicit baseline availability, caller override, no duplicate injection, and raw isolation.
- [ ] Simplify pinned fixture integration to use the normal baseline contract rather than mutating fixture metadata.
- [ ] Keep implementation and tests colocated in `js/test262_executor.go`, `js/test262_executor_test.go`, and `js/test262_fixture_test.go`.
- [ ] Update Test262 support documentation and this stage's progress/verification record.
- [ ] Run focused/full/race/vet checks where available and inspect exact-head Actions separately. CI does not block subsequent work.

## Design constraints

- Only `assert.js` is a project-maintained implicit baseline in this stage. Do not claim complete Test262 harness compatibility or implicitly load other harness files.
- Caller-provided `assert.js` source takes precedence over the built-in subset.
- Explicit include ordering remains deterministic; baseline `assert.js` is available before test source.
- Raw tests must not receive any harness prelude. A raw test that declares includes is unsupported rather than silently modified.
- Do not add async/module/realm/agent support or broaden the executor's supported flags.

## Verification record

GitHub source edits do not execute Go commands. Record only actual Go command output or completed exact-head Actions results. Queued workflows are not passes, and verification status must not block independent follow-up work.
