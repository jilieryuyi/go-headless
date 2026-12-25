# Stage 786 — Script navigation cancellation and request-event consistency

**Status: plan created; implementation in progress**

## Findings

- `Page.notifyRequest` now requires a navigation generation, but the external-script fetch path still calls it without that argument. This is a compile-time integration defect in the current main snapshot.
- Navigation generation must flow from `Page.Navigate` through `executeDocumentScripts` and `fetchScript` to `notifyRequest`.
- Goja execution uses a context watcher and `Runtime.Interrupt`; cancellation must remain serialized with runtime use and must not leak candidate DOM mutations into the committed page.

## Tasks

- [x] Propagate navigation generation through document script execution, external-script fetch, and request notification.
- [x] External-script OnRequest dispatch uses the same generation guard as navigation requests.
- [x] Add colocated tests for external-script OnRequest and cancellation during an infinite inline script.
- [x] Add a bounded regression assertion for prompt Goja interruption and preservation of the previously committed document (execution not yet run locally).
- [ ] Update roadmap and master plan.
- [ ] Check exact-head Actions; local Go tests/race/vet are unavailable through the current connector path.

## Constraints

- Preserve callback dispatch outside Page locks.
- Do not expose candidate document state before successful commit.
- Keep the generation check as the final guard even when Context cancellation is observed.
- Keep page tests in root `page_test.go` alongside `page.go`.


## Commits

- Navigation generation propagation: ab5eebf125763920696018937ced91e39bf2e529.
- External script request-event generation: 1f03b2e5ff8afb3f85bedde792b7e4f55d0dcc41.
- External script and script cancellation tests: 651e9d220f91335bd486240d2dcd93e8182fd319.
- Local Go tests/race/vet were not run; no passing result is claimed.
