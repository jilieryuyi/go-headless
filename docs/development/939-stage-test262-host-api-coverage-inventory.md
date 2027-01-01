# Stage 939 — Test262 $262 Host API coverage inventory

**Status: source-reviewed inventory committed; implementation gaps remain open.**

This inventory describes the repository's current `js/test262_host.go` implementation. It is deliberately conservative: an API is marked implemented only when the host implementation and tests demonstrate it. Runtime features elsewhere in the engine do not automatically count as Test262 host integration.

| Host API | Current status | Evidence / gap |
|---|---|---|
| `$262.global` | Implemented | References the current Realm's global object; covered by `TestTest262HostGlobalReferencesCurrentRuntime`. |
| `$262.evalScript(source)` | Implemented subset | Requires a JavaScript string, evaluates in the owning Realm's global environment, preserves JavaScript-thrown values; covered by host tests. |
| `$262.createRealm()` | Implemented subset | Creates an independent Runtime/Realm and returns its host object; tests cover isolation, nested creation, intrinsics, result identity and thrown-value identity. |
| `$262.detachArrayBuffer(buffer)` | Implemented subset (Stage 940) | Detaches an ArrayBuffer through the existing engine primitive; validates the argument and tolerates repeat detachment. Covered by host tests. |
| `$262.gc()` | Implemented subset (Stage 941) | Calls the Go runtime garbage collector; covered by host tests for availability, invocation, and undefined return. |
| `$262.agent` | Not implemented by the Test262 host | No agent object is installed. Shared-memory/agent tests remain outside the currently demonstrated host surface. |

## Implementation constraints and next work

- [x] Inspect the actual host installer and existing host tests.
- [x] Separate host integration from engine capabilities that may exist elsewhere.
- [x] Record unsupported APIs explicitly rather than installing misleading no-op stubs.
- [ ] Review ArrayBuffer detach primitives and define correct cross-Realm behavior before implementing `detachArrayBuffer`.
- [x] Expose `$262.gc()` through `runtime.GC()`; do not promise deterministic finalizer timing.
- [x] Audit agent lifecycle, synchronization, and cleanup prerequisites in Stage 942; implementation remains gated on SharedArrayBuffer/Atomics.
- [ ] Add focused tests to the existing `js/test262_host_test.go` as each API is implemented.
- [ ] Link each implemented API to relevant Test262 test coverage and CI evidence.

## Acceptance criteria

A host API is complete only when its argument validation, observable semantics, error behavior, Realm interaction, and cleanup/lifecycle behavior are tested. Unsupported APIs remain explicitly listed until that bar is met.

Source reviewed: `js/test262_host.go`, `js/test262_host_test.go`.
