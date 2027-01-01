# Stage 830 — Establish the V8-aligned JavaScript engine roadmap

## Objective

Promote the repository-local `js/` tree from vendored source to a first-class, independently maintained JavaScript engine. Use V8 as the capability, architecture, correctness, tooling, and performance reference. The goal is to build a browser-capable engine in Go that can progressively close documented gaps against V8; this is not a promise to reproduce V8 internals one-for-one or to reach identical performance.

## Baseline (2026-12-20)

- Repository: `jilieryuyi/go-headless`, target branch `main`.
- Baseline commit: `ba5d4aa9d5beb83056f32f38ca38366f0d16de44`.
- Engine: Goja source imported under `js/`, upstream revision `58d95d85e9949a7bad069058977368acf30c72dd`.
- Local root package is currently named `goja`; package naming/API compatibility must be evaluated separately rather than mixed into the source-ownership milestone.
- Engine implementation already has parser, compiler, VM, runtime, object/value model, built-ins, and an upstream regression suite colocated with source.
- Root `Page` and `javascript.go` integrate the local engine. Browser host APIs remain in the go-headless layer.
- Goja Runtime is single-owner / not safe for concurrent use. A page runtime must be serialized onto one execution goroutine or equivalent executor; never call one Runtime concurrently.
- The engine currently relies on Go's memory manager. It does not provide V8's independently managed generational heap, moving/compacting collector, multi-tier optimizing native-code JIT, or full V8 inspector/DevTools stack.

## V8 reference model

Track V8's externally visible capabilities and architectural lessons in separate workstreams:

1. **Language front end and semantics** — parsing, early errors, ECMAScript semantics, modules, built-ins, and Test262 conformance.
2. **Execution pipeline** — parser/compiler, bytecode execution, profiling/type feedback, inline caches, baseline optimization, and optional higher-tier optimization.
3. **Runtime and object model** — isolates/contexts, realms, object shapes, property access, functions, promises, jobs, and host callbacks.
4. **Memory and GC** — allocation accounting, reachability, weak references/finalization, pause/throughput measurement, and bounded resource policies.
5. **Embedding API** — explicit handles/value conversion, host functions/objects, exception boundaries, interruption, lifecycle, and deterministic cleanup.
6. **Diagnostics** — source locations, stack traces, CPU/heap profiles, debugger protocol, tracing, and performance counters.
7. **WebAssembly** — separate optional capability track after JavaScript runtime and memory boundaries are stable.
8. **Browser host integration** — Window/Document/DOM bindings, event loop and task sources, timers, fetch/network, URL, storage, workers, and page lifecycle. Keep browser APIs out of ECMAScript core where possible.

V8 reference materials:
- High-level architecture and execution tiers: https://chromium.googlesource.com/v8/v8.git/+/refs/heads/main/docs/overview.md
- Ignition interpreter: https://v8.dev/docs/ignition
- TurboFan/Turboshaft compiler: https://github.com/v8/v8/blob/main/docs/compiler/turbofan/compiler-turbofan.md
- V8 garbage collection (Orinoco): https://chromium.googlesource.com/v8/v8/+/HEAD/docs/heap/garbage-collection.md
- Built-ins architecture: https://github.com/v8/v8/blob/main/docs/builtins/architecture.md

## Architectural guardrails

- `js/` owns ECMAScript language semantics and engine runtime. Browser host integration must be a separate layer with a narrow, testable embedding contract.
- Preserve the imported Goja source provenance and MIT license. Record upstream syncs, local patches, and compatibility decisions; never overwrite local work with an upstream snapshot.
- Keep engine tests beside the implementation in `js/`; keep Page/DOM/browser integration tests in the matching root module test file (currently `page_test.go`).
- A Runtime is single-thread-affine. Multi-page concurrency means separate Runtime instances, not concurrent access to one Runtime.
- The first memory-management strategy is measured use of Go GC plus engine-level accounting, limits, and leak tests. Do not start a custom moving GC before proving that Go GC is the limiting factor and designing safe references/barriers.
- Implement portable bytecode optimizations and inline caches before considering native JIT. Native code generation is a separate feasibility decision because Go runtime integration, executable memory, security, portability, and debugging are substantial constraints.
- Never claim V8 compatibility from a handful of tests. Track ECMAScript edition/features and Test262 pass/fail/skip counts by exact commit.
- Never treat Node.js APIs as browser APIs. No automatic adoption of `goja_nodejs` or Node compatibility shims.
- Resource exhaustion controls (execution interruption, stack/depth limits, allocation budgets, host API timeouts) are security requirements, not optional performance work.

## Phased roadmap and exit criteria

### JS-0 — Ownership and inventory (current; source imported)
- [x] Import Goja source, tests, fixtures, and MIT license under `js/`.
- [x] Repoint project imports to the local engine.
- [ ] Record exact local-vs-upstream patch baseline and engine API inventory.
- Exit: clean provenance, reproducible source inventory, no external Goja runtime dependency.

### JS-1 — Engine boundary and runtime lifecycle
- [ ] Define an internal engine-facing interface for compile/evaluate/call, values, exceptions, jobs, interrupt, and close without exposing Goja internals to Page.
- [ ] Define one Runtime per Page (or explicitly documented realm model), one execution owner, safe close, cancellation, and panic/exception translation.
- [ ] Separate engine core, embedder adapters, and browser host APIs; preserve existing public Page API.
- [ ] Add lifecycle, concurrent-page isolation, cancellation, close, and cross-page leak tests.
- Exit: no direct Goja-specific types leak into Page's public API; race tests prove independent Pages can run concurrently while each Runtime remains serialized.

### JS-2 — ECMAScript correctness and compatibility
- [ ] Add Test262 harness with pinned upstream revision and reproducible feature filters.
- [ ] Maintain feature matrix by ECMAScript edition and proposal; classify pass/fail/skip/unsupported.
- [ ] Fix semantic gaps in parser, compiler, VM, built-ins, coercion, descriptors, proxies, promises, async/generators, Unicode, RegExp, and numeric behavior.
- [ ] Add differential tests against V8/Node for deterministic language-only cases.
- Exit: every supported feature has conformance evidence; no unsupported feature is silently represented as supported.

### JS-3 — Execution pipeline and optimization
- [ ] Document current parser/compiler/VM pipeline and bytecode format.
- [ ] Add bytecode inspection/disassembly and execution counters.
- [ ] Add profiling feedback for hot functions and property access.
- [ ] Implement hidden-class/shape-like object layouts or a measured equivalent, then monomorphic/polymorphic inline caches.
- [ ] Optimize common built-ins and property/call paths with portable fast paths.
- [ ] Evaluate a baseline compiler and mid-tier optimizer only after benchmark evidence; native JIT remains a separately approved design.
- Exit: benchmark suite demonstrates repeatable improvements without semantic regressions; optimization can deopt/fall back safely.

### JS-4 — Runtime scheduling and asynchronous semantics
- [ ] Implement an explicit host-driven job queue and Promise microtask checkpoint semantics.
- [ ] Integrate timers and task sources through a browser scheduler, not ad-hoc goroutines.
- [ ] Define event-loop ordering across script execution, microtasks, DOM events, network completions, and rendering checkpoints.
- [ ] Cover rejection tracking, async functions, async iteration, and cancellation behavior.
- Exit: deterministic event-loop tests and browser-reference ordering fixtures pass.

### JS-5 — Memory, GC observability, and safety
- [ ] Add allocation/object counters, heap profiles, per-Page resource budgets, and deterministic teardown.
- [ ] Test object retention and Go↔JS↔DOM reference cycles; fix leaks at wrapper/host boundaries.
- [ ] Add execution interruption, recursion/stack limits, host-call deadlines, and memory/operation budgets.
- [ ] Measure Go GC pause/throughput before deciding whether custom heap/collector work is justified.
- Exit: resource-limit tests are deterministic; no cross-Page retention; memory strategy is backed by benchmark/profile evidence.

### JS-6 — Built-ins, modules, and source tooling
- [ ] Track built-in conformance and missing standard intrinsics.
- [ ] Implement ECMAScript module parsing, linking, resolution, live bindings, cycles, and dynamic import.
- [ ] Add source maps, precise stack traces, compile caching, and optional startup snapshots.
- Exit: module graph fixtures and tooling diagnostics are stable and deterministic.

### JS-7 — Diagnostics and developer tooling
- [ ] Add structured runtime errors and stack traces with source/line/column.
- [ ] Add CPU profiling, heap snapshots/profiles, trace events, and engine counters.
- [ ] Define an inspector/debugger protocol compatible with a documented subset of Chrome DevTools Protocol.
- Exit: scripts can be inspected and profiled without changing their semantics; tooling protocol coverage is documented.

### JS-8 — Browser host capability
- [ ] Define Window/Document/Node/Element wrapper ownership and identity/lifetime rules.
- [ ] Complete DOM reflection and Web IDL-like conversion/exception behavior.
- [ ] Integrate event propagation, MutationObserver, timers, fetch/XHR, URL, storage, history/location, navigator, and page lifecycle.
- [ ] Add browser API compatibility tests and differential fixtures against Chromium.
- Exit: each API has a support matrix and tests; browser APIs remain separate from ECMAScript core.

### JS-9 — Optional advanced engine tracks
- [ ] Evaluate WebAssembly support and JS/Wasm interoperability.
- [ ] Evaluate workers/shared memory only after agent/realm and memory models are stable.
- [ ] Revisit baseline/mid-tier/native JIT only with a written portability/security/maintenance case.
- Exit: each optional track has an independent proposal, risk analysis, and measurable acceptance criteria.

## Benchmark and conformance policy

Maintain a pinned, reproducible suite:
- Correctness: upstream engine tests, Test262 selected/full profiles, differential tests against a pinned V8 build.
- Performance: JetStream 2 (where harness-compatible), Speedometer only for browser-integrated workloads, plus focused parse/compile/run/property/call/Promise/RegExp/DOM-bridge benchmarks.
- Runtime: startup latency, throughput, peak heap, allocation rate, GC pause, cancellation latency, per-Page memory, and multi-Page scaling.
- Report machine, OS, Go version, V8 version, warm-up, iteration count, median and spread. Never compare results from different machines as a regression claim.
- Baseline results first; optimization goals are derived from measured data, not invented percentage targets.

## Immediate next increment

Stage 831 should inventory the current `js.Runtime`/Program/Value APIs and current Page integration, then design JS-1's minimal runtime lifecycle boundary. Do not combine that refactor with broad ECMAScript semantic changes.

## Verification status

Planning only. This stage updates the engineering roadmap; it does not claim any new engine implementation or test result. The V8 architecture links above are reference material, not compatibility evidence.
