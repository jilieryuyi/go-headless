# Stage 845 — Initial Test262 `$262` host object

**Status: initial subset implemented and committed; Go execution and exact-head CI verification pending**

## Goal

Introduce a deliberately small, documented Test262 host object for synchronous classic-script tests. Start with the realm's global object and an `evalScript` entry point; do not imply support for the complete Test262 host contract.

## Work items

- [x] Archive the stage plan before implementation.
- [x] Inspect Runtime native-function, object-property, exception, and re-entrant script execution APIs.
- [x] Define a per-Runtime installer that creates `$262` without leaking state across Runtime instances.
- [x] Expose `$262.global` as the current Runtime global object.
- [x] Expose `$262.evalScript(source)` using the same Runtime/global environment and preserve JavaScript errors.
- [x] Reject missing or non-string source arguments according to a documented coercion policy.
- [x] Add colocated tests for global identity, mutations across evalScript, thrown errors, invalid arguments, and Runtime isolation.
- [x] Keep unsupported host features (`createRealm`, agents, detachArrayBuffer, gc, etc.) explicit and unimplemented.
- [ ] Run focused/full/race/vet checks and inspect exact-head CI; CI remains non-blocking.

## Design constraints

- `$262` is installed explicitly by the Test262 execution adapter, not on every general-purpose Runtime by default.
- Each test receives a fresh Runtime; `$262.global` must refer to that exact realm's global object.
- `evalScript` must not create a new Runtime or silently swallow exceptions.
- Avoid claiming official Test262 harness compatibility until behavior is checked against upstream harness expectations.
- Keep implementation and tests together in `js/test262_host.go` and `js/test262_host_test.go`.

## Implementation boundary

Implemented `$262.global` and synchronous `$262.evalScript(string)` for the per-case Runtime. `evalScript` reuses the current Runtime, shares global bindings, and rethrows JavaScript exceptions. The executor installs this host object before running each eligible case. This is an initial subset only; no support is claimed for `$262.createRealm`, agents, `detachArrayBuffer`, `gc`, or the remaining host contract.

## Verification

Colocated tests were added, including executor integration. Source editing through GitHub does not run Go commands. Focused/full/race/vet validation is pending until CI or a local run provides evidence for the exact code head. A failed/queued CI run is recorded but does not stop subsequent planned work.
