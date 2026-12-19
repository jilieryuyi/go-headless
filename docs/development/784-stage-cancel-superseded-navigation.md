# Stage 784 — Cancel superseded in-flight navigations

**Status: plan created; implementation in progress**

## Goal

Avoid spending network, body-read, and script-execution work on a navigation after a newer navigation intent has superseded it. Keep the generation check as the final commit guard; cancellation is an optimization and prompt shutdown mechanism, not a replacement for correctness checks.

## Tasks

- [ ] Store a cancellation function for the current navigation on Page.
- [ ] When a valid newer navigation starts, cancel the previous candidate and install its own derived context.
- [ ] Use the derived context for HTTP request and script execution; release the current cancellation handle when that navigation exits without clearing a newer handle.
- [ ] Add colocated regression test proving a newer navigation cancels the older in-flight HTTP request while the newer navigation commits.
- [ ] Update roadmap and master development plan.
- [ ] Check exact-head Actions; local Go tests/race/vet are unavailable through current connector path. CI does not block further work.

## Correctness constraints

- Keep `navSeq` checks before callbacks and commit: cancellation can race with response delivery or script execution.
- Do not cancel a prior navigation until the new URL has passed validation and a new request context can be established.
- Never hold `navMu` while running user callbacks or waiting for HTTP/script work.
- Cleanup must clear `navCancel` only if the exiting navigation is still the current generation.
