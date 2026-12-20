# Stage 836 — JavaScript Realm allocation and DOM bridge resource baseline

**Status: plan recorded; benchmark implementation in progress**

## Goal

Establish a repeatable allocation baseline for creating a Page-like JavaScript Realm and materializing DOM wrapper objects. Use measurements before designing explicit teardown, caches, pooling, or alternate ownership strategies.

## Source audit

- A navigation creates a fresh Runtime and jsDOMBridge before committing them to Page.
- Bridge wrapper maps are populated lazily by elementValue and retain one wrapper per node for the lifetime of the bridge.
- The bridge and Runtime form an ordinary Go object graph; Go's tracing collector can reclaim unreachable cycles.
- No public Page.Close or Runtime.Close API exists. No asynchronous DOM callbacks/timers are currently installed.
- A benchmark is a measurement baseline, not proof of leak freedom or a substitute for heap profiles.

## Work items

- [x] Audit Realm and wrapper allocation points.
- [ ] Add a benchmark for creating a fresh Runtime/Bridge and materializing wrappers for a fixed DOM fixture.
- [ ] Report allocations and bytes/op with testing.B.ReportAllocs.
- [ ] Document benchmark invocation and interpretation; do not assert brittle allocation counts.
- [ ] Run benchmark with -benchmem and capture a baseline on a known Go version/platform.
- [ ] Later compare heap profiles across repeated navigation after a reliable local runner is available.

## Constraints

- Keep bridge benchmarks in javascript_test.go beside javascript.go.
- Do not force GC, use finalizers, or assert exact heap sizes in unit tests.
- Do not add pooling or public disposal APIs before benchmark/heap-profile evidence and an async callback ownership design.

## Acceptance

A reproducible benchmark reports allocations for fresh Realm + Bridge setup and wrapper materialization over a fixed fixture. Results are recorded as environment-specific baselines, not universal performance guarantees.
