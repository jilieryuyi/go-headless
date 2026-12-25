# Stage 851 — Test262 default assertion harness injection

**Status: implementation and colocated tests committed; verification pending**

## Goal

Match the standard Test262 execution boundary more closely by making the baseline `assert.js` harness available to ordinary non-raw tests without requiring every fixture to declare it as an explicit include. Keep raw tests isolated from all harness source and preserve caller-supplied harness precedence.

## Scope and acceptance criteria

- [x] Archive this plan before implementation.
- [x] Inspect executor include ordering, raw-flag handling, pinned fixture integration, and existing harness precedence tests.
- [x] Inject the project-maintained baseline `assert.js` source for non-raw tests only.
- [x] Prefer caller-supplied `Includes["assert.js"]` over the built-in subset.
- [x] Avoid loading `assert.js` twice when it is also explicitly listed in metadata includes.
- [x] Preserve explicit loading and missing-include behavior for all other harness resources.
- [x] Ensure raw tests receive no baseline or explicit harness source; reject raw tests that request injected includes.
- [x] Add executor tests for implicit baseline availability, caller override, no duplicate injection, and raw isolation.
- [x] Simplify pinned fixture integration to use the normal baseline contract rather than mutating fixture metadata.
- [x] Keep implementation and tests colocated in `js/test262_executor.go`, `js/test262_executor_test.go`, and `js/test262_fixture_test.go`.
- [x] Update Test262 support documentation and this stage's progress/verification record.
- [ ] Run focused/full/race/vet checks where available and inspect exact-head Actions separately. CI does not block subsequent work.

## Design constraints

- Only `assert.js` is a project-maintained implicit baseline in this stage. Do not claim complete Test262 harness compatibility or implicitly load other harness files.
- Caller-provided `assert.js` source takes precedence over the built-in subset.
- Explicit include ordering remains deterministic; baseline `assert.js` is available before test source.
- Raw tests must not receive any harness prelude. A raw test that declares includes is unsupported rather than silently modified.
- Do not add async/module/realm/agent support or broaden the executor's supported flags.

## Verification record

GitHub source edits do not execute Go commands. Record only actual Go command output or completed exact-head Actions results. Queued workflows are not passes, and verification status must not block independent follow-up work.


## Implementation progress

- [x] Ordinary non-raw Test262 scripts now receive baseline `assert.js` before the test source.
- [x] Caller-provided `assert.js` overrides the built-in subset.
- [x] An explicit `assert.js` metadata include does not cause duplicate evaluation.
- [x] Raw scripts receive no implicit harness and remain unsupported when they declare includes.
- [x] Pinned fixture integration now runs without mutating fixture metadata.
- [x] Added colocated tests for baseline availability, override precedence, single evaluation, and raw isolation.
- [x] Updated Test262 and fixture documentation.

## Verification update

- Source and tests are committed on `main`; local Go commands have not been run in this environment.
- Exact tested HEAD: `2ac4076d608e546e44a706ca06b3c658eb4a0621`.
- Exact-head Go Actions run: [50589739529](https://github.com/jilieryuyi/go-headless/actions/runs/50589739529), status `queued`, conclusion `null`.
- No local `go test`, `go test -race`, or `go vet` command was executed in this environment.
- Verification remains pending and does not block independent subsequent development.
