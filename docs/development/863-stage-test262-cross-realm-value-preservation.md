# Stage 863 — Preserve Test262 cross-Realm values and thrown objects

**Status: regression tests committed; exact-head verification pending**

## Context

The bounded Test262 host implements `$262.createRealm()` and child-Realm `evalScript`. Existing tests cover independent globals/intrinsics and exception messages, but do not explicitly assert that returned object identity, child-realm prototypes, and thrown JavaScript object identity survive the host callback boundary.

## Goals and acceptance criteria

- [x] Archive this plan and register it in the master plan and roadmap before implementation.
- [x] Verify `evalScript` returns child-Realm objects without cloning or losing their identity.
- [x] Verify an object thrown by child-Realm `evalScript` can be caught in the parent with identity and child-Realm constructor/prototype intact.
- [x] Verify primitive return values and `undefined` remain correctly represented.
- [x] Add colocated host regressions in `js/test262_host_test.go`.
- [x] Document the verified cross-Realm boundary without claiming full Realm/agent support.
- [ ] Run focused JS tests and exact-head cross-platform CI; CI failures remain non-blocking.

## Progress

- Cross-Realm regression tests: `67bbd552cb3deffe2e872758bfad36cde4a51622`.
- Host implementation required no change: the existing bridge already preserves the child Runtime's values and thrown exception value; tests now make this contract explicit.
- README boundary note committed; focused and exact-head CI verification pending.

## Constraints

- Do not add module loaders, agents, shared memory, or browser task queues.
- Do not clone cross-Realm objects to the parent Realm.
- Keep host tests next to `test262_host.go`.
- Preserve the opt-in, per-Test262-case host installation model.

## Implementation outline

1. Add regression tests for returned child-Realm object identity and primitive/undefined values.
2. Add a parent-catches-child-thrown-object identity/prototype regression.
3. Change implementation only if the new tests expose a real boundary defect.
4. Update Test262 documentation and progress records.
5. Trigger CI, inspect exact-head results, and continue regardless of CI outcome.
