# Stage 861 — Match Test262 async $DONE error truthiness

**Status: implementation committed; exact-head verification pending**

## Context

The bounded async Test262 adapter currently treats every argument other than JavaScript `undefined` as a completion error. Test262's completion callback follows JavaScript truthiness semantics: a falsy argument (including `null`, `false`, numeric zero, and the empty string) does not signal failure, while a truthy value does. The current implementation can therefore reject valid async cases.

## Goals and acceptance criteria

- [x] Archive this plan before implementation and register it in the master plan and roadmap.
- [x] Change `$DONE(error)` handling to use the JavaScript value's `ToBoolean()` semantics.
- [x] Preserve exactly-once completion checks and failure on truthy completion errors.
- [x] Add colocated regressions for undefined, null, false, zero, empty string, truthy string, and Error object arguments in `js/test262_executor_test.go`.
- [ ] Keep synchronous tests free of `$DONE` and preserve existing Promise-job checkpoint/unhandled-rejection behavior.
- [x] Update `js/test262/README.md` with the exact falsy/truthy completion rule.
- [ ] Run focused JS tests and verify exact-head test/vet in cross-platform CI; CI failures are recorded but do not block subsequent stages.

## Progress

- Executor fix: `a02162a980b7a77de503f688459b51232e5eda26`.
- Colocated truthiness regressions: `f8e998a9e45dbbfbe9253d4e0fa7bfc039044a24`.
- README boundary note committed; focused and exact-head CI verification pending.

## Constraints

- Do not change general Promise semantics or the Runtime's job queue.
- Do not introduce timers, browser task queues, or a Node.js event loop.
- Keep tests beside the Test262 executor.
- Do not claim full upstream async Test262 compatibility.

## Implementation outline

1. Inspect the existing Test262 completion callback and JavaScript Value truthiness API.
2. Store the completion error only when its value converts to true.
3. Add a table-driven completion-argument regression test.
4. Update the Test262 integration notes and progress records.
5. Trigger CI, inspect all platform outcomes, and continue regardless of failures.
