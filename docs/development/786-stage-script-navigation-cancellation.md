# Stage 786 — Script navigation cancellation and request-event consistency

**Status: plan created; implementation in progress**

## Findings

- `Page.notifyRequest` now requires a navigation generation, but the external-script fetch path still calls it without that argument. This is a compile-time integration defect in the current main snapshot.
- Navigation generation must flow from `Page.Navigate` through `executeDocumentScripts` and `fetchScript` to `notifyRequest`.
- Goja execution uses a context watcher and `Runtime.Interrupt`; cancellation must remain serialized with runtime use and must not leak candidate DOM mutations into the committed page.

## Tasks

- [ ] Propagate navigation generation through document script execution and external-script request notification.
- [ ] Suppress external-script OnRequest callbacks when their navigation has been superseded.
- [ ] Add colocated regression coverage for external script request callbacks and cancellation during an infinite script.
- [ ] Verify runtime interruption returns promptly and candidate document does not commit.
- [ ] Update roadmap and master plan.
- [ ] Check exact-head Actions; local Go tests/race/vet are unavailable through the current connector path.

## Constraints

- Preserve callback dispatch outside Page locks.
- Do not expose candidate document state before successful commit.
- Keep the generation check as the final guard even when Context cancellation is observed.
- Keep page tests in root `page_test.go` alongside `page.go`.
