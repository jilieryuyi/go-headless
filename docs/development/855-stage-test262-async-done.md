# Stage 855 — Bounded async Test262 `$DONE` execution

**Status: implementation committed; focused/full verification and exact-head CI pending**

## Goal

Promote a narrow, deterministic subset of Test262 `async` classic-script cases from UNSUPPORTED to executable when completion is delivered through the Runtime's existing Promise-job checkpoint. Do not emulate timers, browser tasks, agents, or a wall-clock timeout in this stage.

## Scope and acceptance criteria

- [x] Archive this stage plan before implementation.
- [x] Install a per-case `$DONE` callback only for tests carrying the `async` flag.
- [x] Track exactly-once completion and preserve a supplied completion error as a test failure.
- [x] Permit async-flagged classic scripts to execute through the existing Runtime Promise-job drain.
- [x] Mark missing `$DONE`, duplicate `$DONE`, and `$DONE(error)` outcomes as FAIL with actionable reasons.
- [x] Keep ordinary synchronous tests unaffected and ensure each case has isolated completion state.
- [x] Add colocated executor tests for fulfilled Promise, nested Promise jobs, missing completion, duplicate completion, `$DONE(error)`, and synchronous-case isolation.
- [x] Document that timers, task queues, async harness helpers, and full upstream async semantics remain unsupported.
- [ ] Inspect exact-head CI; failures/queued runs remain non-blocking.

## Design constraints

- Use the existing Runtime Promise job checkpoint; do not add a browser task loop or timers.
- Do not claim general Test262 async support. Only the `$DONE` completion protocol and jobs drained before the top-level call returns are in scope.
- Keep code and tests in `js/test262_executor.go` / `js/test262_executor_test.go`.
- Keep async completion state per execution; never share it across Runtime instances.

## Implementation record

- [x] `js/test262_executor.go`: accept the `async` flag for classic scripts, install isolated `$DONE` state, and validate exactly-once successful completion after the Runtime Promise-job checkpoint.
- [x] `js/test262_executor_test.go`: add colocated regression coverage for fulfilled/rejected/nested Promise jobs, missing/duplicate completion, error completion, and no `$DONE` leakage to synchronous cases.
- [x] `js/test262/README.md`: document the bounded support and unsupported timer/task/agent semantics.
- [ ] Inspect exact-head CI; failures and queued runs remain non-blocking.

## Verification

- Focused Go tests: pending.
- Full tests/race/vet: pending.
- Exact-head GitHub Actions: run [50688536194](https://github.com/jilieryuyi/go-headless/actions/runs/50688536194) exposed two independent issues: the same malformed `page_test.go` comment (fixed in `9de2beb254dc424dafbbeb1e8e1f6e70955f1137`) and stale tests expecting async to remain unsupported (updated in `daab6d960c81837efc54e7f8b970305c25d37cbf`). The async-specific tests emitted no failures in that run; the two reported JS-package failures were those stale assertions. Exact-head rerun after both fixes pending and non-blocking.
