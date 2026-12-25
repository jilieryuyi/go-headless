# Stage 784 — Cancel superseded in-flight navigations

**Status: implementation and colocated regression test committed; exact-head CI pending**

## Goal

Avoid spending network, body-read, and script-execution work on a navigation after a newer navigation intent has superseded it. Keep the generation check as the final commit guard; cancellation is an optimization and prompt shutdown mechanism, not a replacement for correctness checks.

## Tasks

- [x] Store a cancellation function for the current navigation on Page.
- [x] A newer validated navigation cancels the previous candidate and installs its derived context.
- [x] Use the derived context for HTTP request and script execution; cleanup is generation-guarded.
- [x] Add TestPageNewNavigationCancelsSupersededRequest in root page_test.go.
- [ ] Update roadmap and master development plan.
- [ ] Check exact-head Actions; local Go tests/race/vet are unavailable through current connector path. CI does not block further work.

## Correctness constraints

- Keep `navSeq` checks before callbacks and commit: cancellation can race with response delivery or script execution.
- Do not cancel a prior navigation until the new URL has passed validation and a new request context can be established.
- Never hold `navMu` while running user callbacks or waiting for HTTP/script work.
- Cleanup must clear `navCancel` only if the exiting navigation is still the current generation.


## Commits

- Implementation: ba7a974b33dee7183158934b8dfa0edb26f9d228.
- Regression test: afea059713a8a130467efafa85de573c04c8d814.
- Local Go tests/race/vet were not run; no passing result is claimed.
