# Stage 942 — Test262 agent prerequisites and lifecycle design

**Status: dependency audit and implementation plan documented; implementation intentionally gated on shared-memory prerequisites.**

## Findings

- The current Test262 host installs `global`, `evalScript`, `createRealm`, `detachArrayBuffer`, and `gc`; it does not install `$262.agent`.
- The JavaScript engine exposes a single-owner Runtime model. Runtime execution and most configuration APIs are not safe for concurrent use.
- The current source tree has no demonstrated `SharedArrayBuffer` or `Atomics` implementation. Agent messaging cannot be implemented correctly by passing ordinary JavaScript objects between independent Runtime instances.
- A goroutine per agent is not sufficient: each Runtime must remain owned by one execution goroutine, with cancellation, startup failure, message delivery, report collection, and shutdown coordinated outside the Runtime.

## Dependency-ordered plan

- [x] Audit the existing Test262 host surface and Runtime ownership/interruption contracts.
- [x] Confirm the repository does not yet expose SharedArrayBuffer/Atomics support as a usable agent foundation.
- [x] Record the reason a no-op or object-copying agent stub would be semantically incorrect.
- [ ] Implement and test SharedArrayBuffer storage with explicit cross-Runtime ownership and lifetime rules.
- [ ] Implement the required Atomics operations and blocking/wakeup semantics over shared storage.
- [ ] Define an agent coordinator that never calls a Runtime concurrently and has deterministic shutdown.
- [ ] Implement the Test262 agent API surface: start, broadcast, getReport, sleep, monotonicNow, and leaving, matching the pinned Test262 harness contract.
- [ ] Add same-file host tests for agent isolation, shared-memory visibility, message ordering, timeout, interruption, and cleanup.
- [ ] Run focused tests, full Go tests, race tests, vet, and exact-head cross-platform CI.

## Lifecycle and safety invariants

1. Every agent Runtime has exactly one owner goroutine for its full lifetime.
2. Cross-agent communication uses explicit coordinator-owned queues and shared-memory primitives; JavaScript objects are never directly shared across Runtime instances.
3. Agent startup reports initialization failures to the coordinator and cannot leave an untracked goroutine behind.
4. Broadcast snapshots recipients and defines ordering; reports are queued and consumed without concurrent Runtime access.
5. Sleep and blocking Atomics waits must be interruptible by shutdown and bounded by the host's test timeout.
6. Leaving is idempotent; shutdown releases queues, waiters, and agent goroutines.
7. Host API conformance is measured against the repository's pinned Test262 harness, not an assumed API subset.

## Next implementation stage

Stage 943 should start with SharedArrayBuffer semantics and cross-Runtime shared backing storage. Do not start with `$262.agent` surface methods until those primitives and their tests exist.
