# Stage 797 — Rejected navigation intents do not supersede active navigation

**Status: regression test committed; exact-head verification pending**

## Context

`Page.Navigate` validates the URL and scheme before incrementing `navSeq` or replacing `navCancel`. This is an important lifecycle contract: an invalid navigation request is rejected locally and must not supersede a valid navigation already in flight. Add deterministic regression coverage so future refactors do not move intent registration ahead of validation.

## Goals and acceptance criteria

- [ ] Start a valid navigation whose HTTP response is gated.
- [ ] While it is in flight, attempt navigation with an unsupported scheme and malformed URL.
- [ ] Verify both invalid calls return validation errors without canceling or superseding the valid request.
- [ ] Release the valid response and verify it commits successfully.
- [ ] Verify final URL, title, Document, status, and response metadata belong to the valid navigation.
- [ ] Verify lifecycle callbacks occur exactly once for the valid navigation and never for rejected intents.
- [ ] Keep test in root `page_test.go`; update stage archive, master plan, and roadmap.

## Implementation sequence

1. [x] Inspect URL validation order relative to `navSeq` and `navCancel` registration.
2. [x] Archive this focused plan before adding the test.
3. [ ] Add channel-gated HTTP regression without timing-only synchronization.
4. [ ] Change production code only if validation unexpectedly mutates active navigation state.
5. [ ] Record exact-head CI status and test limitations; CI queue/failure does not block development.

## Contract

- Invalid URL syntax and unsupported schemes are rejected before a new navigation intent is registered.
- A rejected navigation attempt does not cancel or supersede a valid in-flight navigation.
- Only valid navigation intents advance the generation and replace the active cancellation handle.

## Constraints

- Preserve current validation-before-registration behavior.
- Use channel synchronization; avoid sleeps.
- Keep tests colocated in root `page_test.go`.
- CI queue/failure does not block continued work.

## Progress

- Base HEAD: `97674d0b4a4c3bf9cf039d81a38392e3a234f47c`.
- Stage 796 regression-head Actions run [50557468946](https://github.com/jilieryuyi/go-headless/actions/runs/50557468946) was queued at last check.
- Local Go focused/race/full tests and vet are not available through the current connector path.

- Regression test commit: [7ff0e05](https://github.com/jilieryuyi/go-headless/commit/7ff0e05620b79dcd095f66c73161d496ee9065e4).
- Test verifies both unsupported scheme and malformed URL are rejected while the valid request later commits with exactly one OnRequest and one OnLoad callback.
- Exact-head Actions status pending; local Go tests/race/vet remain unrun.

- Regression-head Actions run [50557560971](https://github.com/jilieryuyi/go-headless/actions/runs/50557560971) is queued (run 6995); master-plan commit run [50557579365](https://github.com/jilieryuyi/go-headless/actions/runs/50557579365) is queued (run 6997). No local test pass is claimed.
