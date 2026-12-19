# Stage 791 — Page.Eval stale notification batch suppression

**Status: regression test committed; exact-head verification pending**

## Context

Stage 790 established that Page.Eval preserves DOM side effects completed before a JavaScript error or context cancellation, and dispatches OnChange after releasing the page runtime lock. Stage 788 already protects lifecycle callback batches from reentrant navigation, while Stage 790 covers a single Eval mutation whose OnChange callback navigates.

Eval buffers one notification per mutation and dispatches that count after execution. A script can therefore queue several notifications for one document. If the first notification callback synchronously navigates to a replacement document, all remaining notifications for the old document must be suppressed. This stage adds a focused regression for that boundary without changing the public API.

## Goals and acceptance criteria

- [ ] Execute multiple DOM mutations in one Page.Eval call and verify each is queued before callbacks run.
- [ ] Have the first OnChange observer synchronously navigate to a replacement document.
- [ ] Verify later observers and remaining queued notifications are not delivered for the stale document.
- [ ] Verify the completed Eval result remains unchanged and the replacement document is active.
- [ ] Keep the regression test in root page_test.go beside page.go.
- [x] Update docs/roadmap.md and docs/development/000-development-plan.md with implementation progress and exact commit references.
- [ ] Record focused/race/full test and vet results only when actually executed; CI queue/failure does not block further work.

## Implementation sequence

1. [x] Inspect Page.Eval notification buffering, notifyChange document-identity checks, and Stage 788–790 regression coverage.
2. [x] Archive this bounded plan before implementation.
3. [ ] Add the multi-mutation/reentrant-navigation regression to root page_test.go.
4. [ ] Run the focused test, go test -race ./..., CGO_ENABLED=0 go test ./..., and CGO_ENABLED=0 go vet ./... when a Go execution environment is available.
5. [ ] Update the master development plan and roadmap; record exact-head Actions status.
6. [ ] Continue to the next Page/Eval lifecycle boundary regardless of CI queue/failure.

## Contract under test

- Eval mutations are not transactional; completed DOM changes remain applied.
- Eval dispatches queued OnChange notifications only after releasing jsMu.
- Once a callback replaces the active document, no further callback or queued notification for the old document is delivered.
- A post-execution callback does not retroactively alter the Eval value/error.

## Constraints

- Preserve the persistent Goja runtime and existing lock ordering.
- Never invoke callbacks while holding jsMu or navMu.
- Do not relocate Page tests into a separate directory; keep page_test.go beside page.go.
- Do not claim local test success when no local Go execution occurred.

## Progress

- Base HEAD: 4740f8c874435b9d593e523beb87be6590adec26.
- Existing exact-head Stage 790 Actions run: 50556572423 (queued when checked on 2026-12-20).
- Local Go tests/race/vet have not been run through the available connector path.

- Regression test commit: [5ffec39](https://github.com/jilieryuyi/go-headless/commit/5ffec393c3f3aedae81ecd9eb1275b1d53938678).
- Master plan update: [0d2a71b](https://github.com/jilieryuyi/go-headless/commit/0d2a71bb6d8c2f312150d51878eff20ec68c192f).
- Roadmap update: [f696d10](https://github.com/jilieryuyi/go-headless/commit/f696d102aaaef9e4db626f75678f89c9db88635e).
- Stage 791 test commit [5ffec39](https://github.com/jilieryuyi/go-headless/commit/5ffec393c3f3aedae81ecd9eb1275b1d53938678) has exact-head Actions run [50556713973](https://github.com/jilieryuyi/go-headless/actions/runs/50556713973) queued (checked 2026-12-20); no conclusion yet. The later documentation-only head has no associated push run. Stage 790 run [50556572423](https://github.com/jilieryuyi/go-headless/actions/runs/50556572423) also remains queued. Local tests/race/vet remain unrun.
- Test execution is pending; no local pass is claimed.
