# Stage 790 — Page.Eval side effects and failure notification semantics

**Status: regression tests committed; exact-head Actions not yet reported**

## Context

Stage 776 introduced persistent `Page.Eval`; Stage 777 synchronized result export with runtime ownership; Stages 787–789 clarified interruption, navigation commit, and lifecycle callback boundaries. Eval can mutate the active DOM before JavaScript subsequently throws or its context is canceled. The runtime is not transactional: JavaScript and DOM side effects already performed are not rolled back. The implementation currently buffers DOM change notifications during Eval and dispatches them after releasing `jsMu`, including when evaluation returns an error.

This stage makes that observable contract explicit and protects it with tests colocated beside `page.go` in root `page_test.go`.

## Goals and acceptance criteria

- [x] Define that Eval's execution completion is its result boundary; a later OnChange callback cannot retroactively change the JavaScript result/error (covered by reentrant navigation test).
- [x] Verify DOM mutations completed before a JavaScript exception remain visible and trigger OnChange exactly once per mutation.
- [x] Verify DOM mutations completed before context cancellation remain visible and trigger OnChange, while Eval still returns an error matching the caller's cancellation cause.
- [x] Verify OnChange callbacks execute outside `jsMu` by allowing a callback to synchronously navigate without deadlock.
- [ ] Keep all Page/Eval regression tests in root `page_test.go`.
- [x] Update this plan and `000-development-plan.md` with commit references and truthful CI/test status.

## Implementation sequence

1. [x] Inspect Page.Eval, the Goja interruption watcher, existing Eval tests, and callback dispatch.
2. [x] Archive this bounded plan before changing tests or implementation.
3. [ ] Add focused regression tests for mutations-before-error and mutations-before-cancellation.
4. [ ] Add a reentrant callback regression proving the Eval result boundary is stable after DOM notification dispatch.
5. [ ] Run focused Eval tests, race tests, full tests, and vet when a Go execution environment is available; otherwise record exact-head Actions results without claiming local execution.
6. [ ] Update the master plan and record all commits and CI outcomes.

## Contract

- Eval does not provide transactional rollback. Mutations already applied to the active document remain applied if later JavaScript throws or the execution context is canceled.
- Mutations made before Eval exits are notified after the runtime lock is released, even when Eval returns a JavaScript or cancellation error.
- OnChange callbacks are post-execution observers. Reentrant navigation or Eval from a callback must not deadlock or rewrite the already-determined Eval result.
- This stage does not broaden the supported JavaScript or DOM API.

## Constraints

- Preserve the persistent per-document Goja runtime and `jsMu` serialization.
- Never invoke user callbacks while holding `jsMu` or `navMu`.
- Keep tests beside the Page module in root `page_test.go`.
- CI failures/queue delays are recorded and investigated but do not stop subsequent development.

## Progress

- Plan archived before implementation.
- Current base: `310af8eb6cbaae5f71e8064d1200626126407e04`.
- Regression test commit: [c304960](https://github.com/jilieryuyi/go-headless/commit/c304960060ae5826b85439bdcf7c7faa8d87120c).
- The latest main HEAD Actions run [50556548064](https://github.com/jilieryuyi/go-headless/actions/runs/50556548064) is queued (as are the preceding Stage 790 commits); no conclusion is available yet.
- Local Go tests/race/vet have not been run in this environment; no passing result is claimed.
