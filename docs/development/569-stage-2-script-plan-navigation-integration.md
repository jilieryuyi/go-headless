# Stage 569 — Script plan navigation integration

**Status: ORDERED PLAN CONNECTED; BROWSER SCHEDULING SEMANTICS STILL PENDING**

## Scope

- [x] Route the existing classic-script execution loop through the explicit execution plan.
- [x] Preserve the current sequential execution behavior and document order for compatibility.
- [x] Extend the consolidated page pipeline test to assert the plan's complete ordered view and its scheduling groups.
- [ ] Introduce a parser lifecycle that can pause and resume tokenization around parser-blocking scripts.
- [ ] Implement defer execution after parsing and async execution according to fetch completion.
- [ ] Keep all Goja runtime access serialized; asynchronous fetching must not execute JS from worker goroutines.
- [ ] Run focused/full tests, race, vet, and inspect cross-platform CI.

## Important behavior boundary

The plan is now used by navigation, but only as a stable ordered view. The current DOM is already fully parsed before scripts are discovered, and execution remains sequential. This is an integration seam, not a claim that parser-blocking, async, or defer browser timing is implemented. The next implementation must change parser lifecycle and resource scheduling together rather than merely reorder groups.

Tests remain consolidated in `page_pipeline_test.go` to avoid unnecessary file growth.
