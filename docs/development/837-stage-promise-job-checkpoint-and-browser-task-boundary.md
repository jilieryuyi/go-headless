# Stage 837 — ECMAScript Promise jobs and browser task-queue boundary

**Status: plan recorded; regression coverage in progress**

## Goal

Document and test the current ECMAScript Promise job semantics in the local JS engine, while explicitly distinguishing them from a browser event loop with tasks, rendering updates, timers, and DOM events.

## Source audit

- Runtime.leave drains the internal Promise job queue synchronously when top-level execution returns normally, including jobs queued by earlier jobs.
- Runtime.leaveAbrupt clears pending jobs on top-level interruption.
- Page.Eval invokes RunString under Page.jsMu and exports the result before releasing the lock.
- The current integration has no browser task queue, timer APIs, animation frames, or event-loop turn scheduler. Promise job draining alone must not be described as full browser event-loop support.

## Work items

- [x] Audit Promise job draining and abrupt-exit cleanup in the owned JS engine.
- [ ] Add Page.Eval regression coverage proving queued Promise callbacks have run before Eval returns.
- [ ] Verify nested Promise jobs are drained in the same checkpoint.
- [ ] Verify a rejected script execution does not leak pending Promise jobs into the next Eval.
- [ ] Document that timers/tasks/rendering are not implemented and require a separate host scheduler.
- [ ] Run focused/full tests, race, vet and CGO-disabled validation; record exact-head CI independently.

## Constraints

- Keep Page.Eval integration tests in page_test.go.
- Do not implement timers or a task queue as part of this stage.
- Do not alter ECMAScript Promise semantics to simulate browser tasks.
- Keep all Runtime operations serialized by Page.jsMu.

## Acceptance

Tests establish the current Promise checkpoint behavior and interruption cleanup, while documentation clearly states that no browser task loop or rendering scheduler exists yet.
