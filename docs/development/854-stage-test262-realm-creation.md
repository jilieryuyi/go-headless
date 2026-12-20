# Stage 854 — Test262 Realm creation through $262.createRealm

**Status: implementation committed; focused/full verification and exact-head CI pending**

## Goal

Extend the project-owned Test262 host object with isolated Realm creation. A created Realm must own an independent Runtime/global environment and expose the bounded synchronous host operations already supported by this project.

## Scope and acceptance criteria

- [x] Archive this stage plan before implementation.
- [x] Add `$262.createRealm()` to every installed Test262 host object.
- [x] Return a Realm host object exposing its own `global`, `evalScript`, and recursive `createRealm`.
- [x] Ensure each Realm uses a distinct Runtime, independent intrinsic objects, and no global leakage to its parent or siblings.
- [x] Preserve JavaScript exception identity when `evalScript` throws.
- [x] Add colocated tests in `js/test262_host_test.go` for creation, global identity, parent/sibling isolation, nested creation, and exception propagation.
- [x] Update Test262 support documentation and the development roadmap.
- [ ] Inspect exact-head CI; CI failures/queued runs remain non-blocking.

## Design constraints

- Reuse the existing Runtime isolation boundary; do not emulate a Realm by swapping globals in one Runtime.
- Keep the host API deliberately bounded. Do not claim full Test262 Realm support (agent, detachArrayBuffer, HTMLDDA, cross-Realm transfer semantics, etc.).
- Keep implementation and tests together in `js/`.
- Preserve caller-owned Runtime lifecycle and avoid sharing mutable JavaScript objects across Runtime instances.

## Implementation record

- [x] Implementation committed: `js/test262_host.go` now installs `$262.createRealm()` recursively; each invocation allocates a new `Runtime` and returns its `$262` host object.
- [x] Colocated regression tests appended to `js/test262_host_test.go` for parent/child and sibling isolation, nested creation, and thrown TypeError propagation.
- [x] `js/test262/README.md` documents the bounded support and explicitly lists missing full-Realm semantics.
- [ ] Run focused/full/race/vet checks and inspect exact-head Actions.

## Verification

- Focused Go tests: not run in this workflow; pending CI evidence.
- Full tests/race/vet: pending.
- Exact-head GitHub Actions: first run [50688467153](https://github.com/jilieryuyi/go-headless/actions/runs/50688467153) failed before root-package tests due to a pre-existing malformed escaped newline in `page_test.go`, unrelated to Realm changes; repaired in `9de2beb254dc424dafbbeb1e8e1f6e70955f1137`. The same run reported `github.com/jilieryuyi/go-headless/js` tests as `ok`; the Realm host tests therefore passed on that CI attempt. Exact-head rerun after the root fix pending; failures do not block subsequent stages.
