# Stage 801 — Caller cancellation during redirect policy callback

**Status: regression tests committed; exact-head verification pending**

## Context

Stage 800 covers a newer navigation superseding an older redirect candidate while `CheckRedirect` is paused. This stage covers caller-owned context cancellation at the same boundary and verifies that the failed candidate cannot notify callbacks or disturb the last committed page.

## Goals and acceptance criteria

- [ ] Commit a stable baseline and capture Document identity, URL, title, status, headers, and Runtime state.
- [ ] Pause a redirect chain inside a custom `CheckRedirect` callback using channels.
- [ ] Cancel the caller context while paused, release the callback, and require `Navigate` to return an error matching `context.Canceled`.
- [ ] Verify no OnRequest/OnChange/OnLoad callback for the canceled candidate.
- [ ] Verify baseline document metadata and Runtime remain unchanged and usable.
- [x] Add `TestPageRedirectPolicyRejectionPreservesCommittedState` for explicit caller redirect-policy rejection.
- [ ] Keep tests in root `page_test.go`; update archive, master plan, and roadmap.

## Implementation sequence

1. [x] Inspect navigation cancellation and redirect coverage.
2. [x] Archive this plan before implementation.
3. [ ] Add channel-gated caller cancellation regression.
4. [ ] Add policy rejection regression if it provides distinct coverage.
5. [ ] Change production code only if a reproducible invariant violation appears.
6. [ ] Record exact Actions status and local test limitations; CI queue/failure does not block progress.

## Constraints

- Use channel barriers, not sleeps.
- Synchronize callback counters if accessed concurrently.
- Preserve custom HTTP client's redirect policy and behavior.
- Do not claim tests passed unless actually executed.
## Progress

- Regression tests committed: [87ad9a6](https://github.com/jilieryuyi/go-headless/commit/87ad9a6f1f3d03c72dabe485bbc49b60ff4626d4).
- Caller cancellation test verifies context.Canceled, committed Document/URL/title/status/headers/Runtime preservation, and zero candidate callbacks.
- Policy rejection test verifies the policy error, committed Document/URL/title preservation, and zero candidate callbacks.
- Local Go focused/race/full tests and vet remain unrun; exact-head Actions status pending.

## CI and validation

- Regression-head Actions run [50558099551](https://github.com/jilieryuyi/go-headless/actions/runs/50558099551) is queued (run 7028); master-plan run [50558121921](https://github.com/jilieryuyi/go-headless/actions/runs/50558121921) is queued (run 7030). No workflow run was returned for roadmap commit `b19ecb3d2cd7c5b7a0c60ea2a309d9398cd3d476`.
- Local Go focused/race/full tests and vet were not executed; no passing result is claimed.
