# Stage 793 — Reentrant Page.Eval from OnChange callbacks

**Status: regression test committed; exact-head verification pending**

## Context

`Page.Eval` releases `jsMu` before dispatching buffered OnChange callbacks. This permits callbacks to call Page APIs, including Eval, without deadlocking the persistent Goja Runtime. Eval temporarily replaces `Document.onChange` while collecting mutation notifications and restores the previous hook before callback dispatch. Nested Eval from an OnChange callback is therefore an important boundary: it must use the same Runtime safely, dispatch its own mutation notifications, and not corrupt the outer Eval result or notification hook.

## Goals and acceptance criteria

- [ ] Add a regression where an OnChange callback performs a nested `Page.Eval` that mutates the same active document.
- [ ] Verify nested Eval completes without deadlock and returns its own value.
- [ ] Verify nested mutation notifications are dispatched and callback recursion is bounded by an explicit test guard.
- [ ] Verify the outer Eval result remains unchanged after nested callback work.
- [ ] Verify later independent DOM mutations still trigger OnChange, proving the temporary document hook was restored.
- [ ] Keep tests in root `page_test.go` beside `page.go`.
- [x] Update master plan, roadmap, and stage archive with regression commit and exact-head CI status.

## Implementation sequence

1. [x] Inspect Eval's `doc.onChange` hook save/restore, jsMu release point, and existing callback reentrancy tests.
2. [x] Archive this bounded plan before implementation.
3. [ ] Add nested-Eval-from-OnChange regression in root `page_test.go`.
4. [ ] Run focused tests, race tests, full CGO-disabled tests, and vet when a Go environment is available.
5. [ ] Record exact-head Actions status and update all plan records.
6. [ ] Continue to the next Page/Eval boundary regardless of queued or failed CI.

## Contract

- User callbacks execute outside `jsMu` and may call Page.Eval synchronously.
- Nested Eval uses the same persistent Runtime only after the outer RunString and interrupt watcher have fully completed.
- Each Eval restores the previous `Document.onChange` hook before dispatching callbacks.
- Nested callback work does not rewrite the already-computed outer Eval result.

## Constraints

- Preserve current Runtime serialization and interrupt watcher join ordering.
- Do not invoke callbacks while holding `jsMu` or `navMu`.
- Do not add a second Runtime or change the public API without a demonstrated need.
- Keep Page tests colocated in root `page_test.go`.
- CI queue/failure does not block subsequent development.

## Progress

- Base HEAD: `43abe45fb745299fd544c307b4d39a9af50920ad`.
- Stage 792 exact-head Actions run [50556848060](https://github.com/jilieryuyi/go-headless/actions/runs/50556848060) was queued when checked on 2026-12-20; local Go tests/race/vet are not available through the current connector path.

- Regression test commit: [ae92081](https://github.com/jilieryuyi/go-headless/commit/ae920816eb30a6ba630d620bb695f90a05370950).
- Test execution is pending; no local Go pass is claimed.

- Master plan update: [11f4d61](https://github.com/jilieryuyi/go-headless/commit/11f4d61dfecffe94a8564d638ddcb55ff28e814e).
- Roadmap update: [182b0e5](https://github.com/jilieryuyi/go-headless/commit/182b0e56b4c2e3c9725008362245958e26293375).
- Stage 793 exact-head Actions run [50556951887](https://github.com/jilieryuyi/go-headless/actions/runs/50556951887) is queued (checked 2026-12-20); no conclusion yet. Stage 792 exact-head run [50556848060](https://github.com/jilieryuyi/go-headless/actions/runs/50556848060) also remains queued.
- Local focused/race/full tests and vet are unrun; no local pass is claimed.
