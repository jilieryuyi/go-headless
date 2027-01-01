# Stage 1005 — Native queueMicrotask jobs and exception separation

## Goal

Implement `queueMicrotask(callback)` as a native ECMAScript job rather than a Promise reaction. Promise reactions and native microtasks share the FIFO job queue, but callback exceptions must not be converted into Promise rejections.

## Changes

- Added `Runtime.EnqueueJob`, an owner-thread API for placing host-created jobs in the same FIFO queue drained by `RunJobs`.
- Replaced the `Promise.resolve().then(callback)` shim with a native `queueMicrotask` binding.
- Validate the callback as callable and throw a TypeError for invalid arguments.
- Invoke callbacks with an undefined `this` value.
- Capture thrown callback errors separately from Promise rejection tracking. A throwing microtask does not abort the remaining jobs in the checkpoint.
- Bound retained exception diagnostics to 100 entries per event loop; further exceptions increment a dropped-diagnostic counter instead of growing memory without limit.
- Added regression coverage in the existing `page_pipeline_test.go` for exception separation, FIFO continuation, and Promise interleaving.

## Current boundaries

- The diagnostics are currently retained on the event-loop object; they are not yet dispatched through a public Page/browser `error` or `unhandledrejection` event surface.
- Stage 1004 now captures Reject/Handle lifecycle diagnostics at microtask checkpoints; public browser event dispatch remains a separate follow-up.
- Post-navigation async completions still need an explicit persistent Runtime owner/pump. This stage does not create a background goroutine or violate Runtime ownership.

## Validation

- [x] Replace Promise-based shim with native FIFO jobs.
- [x] Preserve FIFO order with Promise reactions and nested microtasks.
- [x] Capture callback exceptions independently and continue draining later jobs.
- [x] Bound retained diagnostics.
- [x] Keep related regression tests in `page_pipeline_test.go`.
- [ ] Run focused and full Go tests, race detector, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
- [ ] Add Page/browser error delivery and tests once the persistent Runtime ownership model is defined.
