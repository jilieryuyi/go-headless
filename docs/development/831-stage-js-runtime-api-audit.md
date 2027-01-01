# Stage 831 — JavaScript runtime API and ownership audit

**Status: audit documented; implementation planning in progress**

## Goal

Establish the smallest stable boundary between the repository-owned ECMAScript engine in `js/` and browser embedding code before introducing a new engine facade. Preserve the imported Goja-compatible API while making runtime ownership, execution, cancellation, jobs, and host integration explicit.

## Repository findings

- `js/` is a first-class local package with upstream Goja source, colocated tests, MIT license, and provenance metadata.
- The package is declared as `goja` and imported by the browser package as `github.com/jilieryuyi/go-headless/js`.
- `Page` owns one active `*js.Runtime`; `Page.jsMu` serializes evaluation and navigation commit.
- Navigation creates a candidate runtime and DOM bridge, executes supported classic scripts, and commits the document/runtime/bridge together only after successful execution.
- `Page.Eval` exports results before releasing the page runtime lock and restores the document mutation hook before notifying observers.
- The engine runtime contains mutable VM state, parser options, interrupt state, and a Promise job queue. It must be treated as single-owner and not concurrently entered.
- Runtime execution drains queued Promise jobs at the top-level return boundary; this is not yet a browser event loop and does not establish HTML task-source ordering.
- Browser DOM bindings live outside the ECMAScript core in the root package, which is the desired separation to retain.

## Decisions

1. Keep the imported `goja` API source-compatible during the first engine evolution increments; do not rename packages or mass-rewrite upstream internals.
2. Introduce any future embedder abstraction in a separate local package/API layer, not by mixing browser host objects into `js/` core.
3. Keep each Runtime bound to one owning execution sequence. Page-level serialization remains required until an explicit executor abstraction is implemented and tested.
4. Context interruption must not be mistaken for general thread safety; cancellation and teardown need dedicated lifecycle tests.
5. Promise jobs currently drained at runtime top-level completion are a primitive, not a complete HTML event loop. Browser task scheduling will be a later milestone.
6. Preserve tests beside their implementation package; Page/DOM integration tests remain beside the Page module.

## Work items

- [x] Inspect local source ownership, package imports, license, and provenance.
- [x] Trace Page runtime creation, navigation commit, Eval locking, and mutation callback ordering.
- [x] Identify mutable runtime state and current Promise job-drain boundary.
- [ ] Define a narrow embedder-facing runtime contract without breaking current public APIs.
- [ ] Add contract tests for runtime isolation, sequential persistence, interruption, and failed execution recovery.
- [ ] Add Page integration tests for navigation replacement and runtime lifecycle invariants.
- [ ] Run focused JS tests, full CGO-disabled tests, race tests, and vet; record exact-head CI independently.

## Acceptance criteria

- The engine/host boundary is documented and represented by tests before it becomes a compatibility promise.
- Runtime ownership and supported concurrency are unambiguous.
- Page navigation remains transactional: a failed candidate cannot replace the active document or realm.
- Cancellation and Promise job behavior are described accurately; no browser event-loop compatibility is claimed.
- All new JS engine tests are located under `js/`; Page integration tests remain with Page tests.

## Verification

- Source audit: completed from `js/runtime.go`, `js/runtime_test.go`, `js/UPSTREAM.md`, `page.go`, and `go.mod`.
- Automated tests: not run in this audit-only checkpoint.
- CI: pending; CI failure or queueing does not block the next development increment.
