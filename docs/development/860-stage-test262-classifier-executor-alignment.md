# Stage 860 — Align Test262 scheduling with executor support boundaries

**Status: implementation committed; focused and exact-head CI verification pending**

## Context

The Test262 metadata classifier currently accepts negative phases `parse`, `resolution`, and `runtime` as supported when the caller's capability maps satisfy declared features/flags/includes. The executor, however, explicitly returns UNSUPPORTED for resolution-negative cases because no module linker exists, for async negative tests because the bounded `$DONE` adapter does not implement them, and for module scripts because module execution is not implemented. This can produce READY cases that can only become UNSUPPORTED at execution time.

## Goals and acceptance criteria

- [x] Archive this plan and update the master plan/roadmap before implementation.
- [x] Make classification reject resolution-phase negatives until a module linker exists.
- [x] Make classification reject async negative cases until the async negative protocol is implemented.
- [x] Make classification reject module scripts regardless of caller-supplied flag capability, matching executor behavior.
- [x] Reject raw tests that declare harness includes at scheduling time, matching executor behavior.
- [x] Add colocated classifier regressions in `js/test262_metadata_test.go`.
- [ ] Keep executor behavior and PASS/FAIL semantics unchanged.
- [x] Document the exact classifier/executor support boundary in `js/test262/README.md`.
- [ ] Run focused JS tests and rely on cross-platform CI for full test/vet; CI failures must not block later work.

## Constraints

- Do not mark unsupported tests as SKIP; retain UNSUPPORTED with explicit reasons.
- Do not claim resolution/module/async-negative support before the corresponding runtime/linker exists.
- Do not weaken existing supported parse-negative and synchronous runtime-negative behavior.
- Keep tests beside the Test262 metadata/scheduler implementation.

## Implementation outline

1. Inspect metadata and scheduler tests to preserve existing conventions.
2. Extend `classifyTest262` with executor-level structural constraints independent of caller feature capabilities.
3. Add tests for resolution-negative, async-negative, module, and raw-with-includes combinations, plus supported parse/runtime negatives.
4. Update Test262 README and progress archives.
5. Trigger CI and continue work regardless of its outcome.


## Progress

- Implementation: `cb7eded4cbd4a02a8e3639bd7d376ed3a3c5817d`.
- Colocated classifier regressions: `2326ce675246f1f9de102703fa03f40069443263`.
- README boundary documentation committed in the subsequent documentation update. Exact-head test/vet remains pending.

- CI run [50690527308](https://github.com/jilieryuyi/go-headless/actions/runs/50690527308) found the existing TestClassifyTest262Capabilities expected-reasons assertion was changed by a redundant async-negative reason when async was already unsupported. The classifier now adds the structural async-negative reason only when the async flag itself is capability-supported, preserving deterministic non-duplicate reasons. Fix: c0e77068e85d2fd980ca0636ce1d9fb2a7679359. Exact-head focused/full CI pending.
