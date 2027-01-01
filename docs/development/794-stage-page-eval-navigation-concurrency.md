# Stage 794 — Page.Eval and Navigate concurrency/document consistency

**Status: concurrency regression committed; exact-head verification pending**

## Context

`Page.Eval` serializes access to the persistent Goja Runtime and active Document with `jsMu`. `Page.Navigate` performs network fetch and candidate script execution before taking `navMu` and `jsMu` to commit a new document. A navigation may therefore overlap an active Eval while waiting to commit. Eval's buffered change notifications are dispatched after releasing `jsMu`, so a concurrent commit can make the Eval's Document stale before notification dispatch.

## Goals and acceptance criteria

- [ ] Add a deterministic overlap regression: keep an Eval running after a DOM mutation while a navigation response becomes ready to commit.
- [ ] Verify Eval cancellation/termination releases Runtime serialization so navigation can commit without deadlock.
- [ ] Verify the old Document retains only its own pre-commit mutation and is not mistaken for the newly committed Document.
- [ ] Verify the replacement document's URL, title, and DOM are internally consistent after commit.
- [ ] Verify a subsequent Eval executes against the replacement document and not the old Runtime/Document.
- [x] Keep notification-order assertions out of this overlap test; callback dispatch and navigation commit have no total order guarantee once Eval releases `jsMu`.
- [ ] Keep tests in root `page_test.go` beside `page.go`.
- [ ] Update master plan, roadmap, and this archive with commit and exact-head CI status.

## Implementation sequence

1. [x] Inspect Navigate's candidate fetch/parse/script/commit sequence and Eval's jsMu/notification boundary.
2. [x] Archive this bounded plan before implementation.
3. [ ] Add a gated HTTP-server concurrency regression with explicit synchronization (no timing-only ordering assumptions).
4. [ ] If the test exposes a concrete race or stale-state defect, make the smallest production fix and add a focused regression.
5. [ ] Run focused/race/full CGO-disabled tests and vet when a Go environment is available.
6. [ ] Record exact-head Actions status and update master plan/roadmap; continue regardless of queued/failed CI.

## Contract

- The active Runtime and Document are replaced together under `jsMu` at navigation commit.
- An Eval already executing on the old document is serialized before that commit; it must not corrupt the replacement Runtime.
- After navigation commit, subsequent Eval must use the replacement Document/Runtime.
- Eval's post-execution notification is best-effort with respect to a concurrent navigation: if the document is already stale when `notifyChange` checks it, the notification is dropped.
- There is no strict global ordering between callback dispatch and a concurrent navigation commit after Eval releases `jsMu`; do not assert one without explicit synchronization.

## Constraints

- Preserve `navMu`/`jsMu` lock ordering; never hold both in the reverse order.
- Never call user callbacks while holding `jsMu` or `navMu`.
- Avoid sleeps as the sole concurrency synchronization mechanism.
- Keep Page tests colocated in root `page_test.go`.
- CI queue/failure does not block subsequent development.

## Progress

- Base HEAD: `efad26254141fb83af4d25536d4a59d197296f93`.
- Stage 793 exact-head Actions run [50556951887](https://github.com/jilieryuyi/go-headless/actions/runs/50556951887) was queued when checked on 2026-12-20; local Go tests/race/vet are not available through the current connector path.

- Regression test commits: [ad63110](https://github.com/jilieryuyi/go-headless/commit/ad6311077b4ca41a684175fb946a7be742a75704), [9c8c3ce](https://github.com/jilieryuyi/go-headless/commit/9c8c3ce08cbbf84c42e49a77f2fba511771879ee), and final overlap-order refinement [d70f23f](https://github.com/jilieryuyi/go-headless/commit/d70f23f31a1fdb2ef54e5561619fb0287aca39af).
- Test execution is pending; no local pass is claimed.

- Final regression-head Actions run [50557186261](https://github.com/jilieryuyi/go-headless/actions/runs/50557186261) is queued (checked 2026-12-20); no conclusion yet. Earlier regression-head run [50557116239](https://github.com/jilieryuyi/go-headless/actions/runs/50557116239) is also queued.
- Master plan update: [20fa839](https://github.com/jilieryuyi/go-headless/commit/20fa839f4155c097cc6b06b07b8a2c80240f7888).
- Roadmap update: [2d011f3](https://github.com/jilieryuyi/go-headless/commit/2d011f37e0e978c3f5341b00b6e289d5d730dd43).
- Local focused/race/full tests and vet remain unrun; no local pass is claimed.
