# Stage 801 — Caller cancellation during redirect policy callback

**Status: plan archived; regression implementation pending**

## Context

Stage 800 covers a newer navigation superseding an older redirect candidate while `CheckRedirect` is paused. This stage covers caller-owned context cancellation at the same boundary and verifies that the failed candidate cannot notify callbacks or disturb the last committed page.

## Goals and acceptance criteria

- [ ] Commit a stable baseline and capture Document identity, URL, title, status, headers, and Runtime state.
- [ ] Pause a redirect chain inside a custom `CheckRedirect` callback using channels.
- [ ] Cancel the caller context while paused, release the callback, and require `Navigate` to return an error matching `context.Canceled`.
- [ ] Verify no OnRequest/OnChange/OnLoad callback for the canceled candidate.
- [ ] Verify baseline document metadata and Runtime remain unchanged and usable.
- [ ] Add a second regression for a caller `CheckRedirect` policy rejection, if the same fixture can exercise it deterministically without ambiguous redirect behavior.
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