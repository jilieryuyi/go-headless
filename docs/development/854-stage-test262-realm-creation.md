# Stage 854 — Test262 Realm creation through $262.createRealm

**Status: planned; implementation in progress**

## Goal

Extend the project-owned Test262 host object with isolated Realm creation. A created Realm must own an independent Runtime/global environment and expose the bounded synchronous host operations already supported by this project.

## Scope and acceptance criteria

- [x] Archive this stage plan before implementation.
- [ ] Add `$262.createRealm()` to every installed Test262 host object.
- [ ] Return a Realm host object exposing its own `global`, `evalScript`, and recursive `createRealm`.
- [ ] Ensure each Realm uses a distinct Runtime and does not leak global bindings to its parent or siblings.
- [ ] Preserve JavaScript exception identity when `evalScript` throws.
- [ ] Add colocated tests in `js/test262_host_test.go` for creation, global identity, parent/sibling isolation, nested creation, and exception propagation.
- [ ] Update Test262 support documentation and the development roadmap.
- [ ] Inspect exact-head CI; CI failures/queued runs remain non-blocking.

## Design constraints

- Reuse the existing Runtime isolation boundary; do not emulate a Realm by swapping globals in one Runtime.
- Keep the host API deliberately bounded. Do not claim full Test262 Realm support (agent, detachArrayBuffer, HTMLDDA, cross-Realm transfer semantics, etc.).
- Keep implementation and tests together in `js/`.
- Preserve caller-owned Runtime lifecycle and avoid sharing mutable JavaScript objects across Runtime instances.

## Implementation record

Implementation and verification progress will be recorded here as work proceeds.

## Verification

- Focused Go tests: pending (local Go execution is not available in the GitHub file-editing workflow).
- Full tests/race/vet: pending.
- Exact-head GitHub Actions: pending; failures do not block subsequent stages.
