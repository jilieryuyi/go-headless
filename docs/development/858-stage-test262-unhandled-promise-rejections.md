# Stage 858 — Detect unhandled Promise rejections in async Test262 cases

**Status: implementation and colocated regression tests committed; exact-head verification pending**

## Context

Stage 855 introduced a bounded $DONE completion adapter that drains the Runtime's Promise-job checkpoint. The in-repo JavaScript engine already exposes an internal Promise rejection tracker with PromiseRejectionReject and PromiseRejectionHandle notifications. The Test262 executor currently ignores these notifications, so an async test can call $DONE() and incorrectly PASS while leaving a rejected Promise unhandled.

## Goals and acceptance criteria

- [x] Archive this plan before implementation.
- [x] Install a per-case rejection tracker only for async Test262 cases.
- [x] Record newly unhandled rejected Promises and remove them when a rejection handler is attached.
- [ ] After the existing Promise-job checkpoint and $DONE validation, fail async cases that retain unhandled rejections.
- [ ] Cover bare rejected Promises, handled rejections, late handler attachment during Promise jobs, and chained rejections in colocated js/test262_executor_test.go.
- [x] Keep synchronous Test262 cases unchanged and avoid introducing timers, browser task queues, or wall-clock waiting.
- [ ] Document the exact bounded rejection-checkpoint semantics in js/test262/README.md.
- [x] Update the master plan and roadmap; exact-head CI remains pending.

## Constraints

- Do not change general Promise scheduling or rejection behavior in the JS engine.
- Use the engine's existing rejection tracker; do not infer rejections from console text or scan globals.
- Each Test262 case gets an isolated Runtime and tracker state.
- This is a bounded end-of-checkpoint check, not full browser/Node unhandled-rejection event timing.

## Progress

- Base HEAD: cb8307868ab2f4d00eff665b5437455b7410b814.
- Inspection confirmed Promise.reject emits PromiseRejectionReject and Promise.addReactions emits PromiseRejectionHandle through Runtime.promiseRejectionTracker.
- Implementation commits: `1daf449c6e3680bd861441a19ce565e435ef4258` (tracker and fail classification), `96bda90260334fb69d49cb2f4d7394887ab6ddb9` (colocated regression tests), and `37c61b49811b08bab27adaf81a8ffaee5f7c77de` (support documentation).
- Stage 857's exact-head full test/vet validation remains pending and is tracked independently; run [50689429797](https://github.com/jilieryuyi/go-headless/actions/runs/50689429797) is queued for the Stage 857 multipart type correction.


- CI evidence: run [50689520615](https://github.com/jilieryuyi/go-headless/actions/runs/50689520615) checked out the Stage 858 implementation and tests. The `js` package and its subpackages passed; the overall run failed in unrelated root CSS `:dir(auto)` tests, tracked by Stage 859. Full repository acceptance remains pending.
