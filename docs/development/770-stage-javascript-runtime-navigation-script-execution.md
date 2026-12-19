# Stage 770 — JavaScript runtime and navigation script execution

**Status: IMPLEMENTED — exact-head CI verification pending**

## Context

Stage 769 introduced Page.OnLoad before a JavaScript runtime existed. Stage 770 now adds an initial Goja integration so supported classic page scripts execute before OnLoad. The runtime is intentionally a subset of browser JavaScript.

The repository currently targets Go 1.23 and requires CGO-disabled builds on Linux, macOS and Windows. The runtime dependency must preserve those constraints. A pinned Goja revision whose module declares Go 1.20 is the preferred initial candidate; do not upgrade the module's Go directive just to consume a newer runtime.

## Scope and acceptance criteria

- [x] Add an internal JavaScript runtime adapter with one runtime instance per Page navigation/document; do not expose the third-party runtime in the public API.
- [x] Pin Goja `v0.0.0-20250630131328-58d95d85e994` (module Go 1.20, pure Go) while retaining this project's Go 1.23 directive.
- [x] Execute supported classic JavaScript scripts sequentially in document order after HTML parsing and before Page.OnLoad.
- [x] Support inline and HTTP(S) external classic scripts through the page HTTP client; bound source bytes and respect navigation context cancellation.
- [x] Route external script requests through Page.OnRequest with independent readable request/response snapshots.
- [x] Provide a deliberately small DOM bridge: document lookup/query, element attributes/text/HTML; JS mutations use public Element methods and are queued for Page.OnChange after document commit.
- [x] Reject module scripts explicitly; ignore non-executable data-block MIME types; return contextual navigation errors for script runtime failures.
- [x] Keep the previous committed page state intact until parsing and supported script execution succeed.
- [x] Add colocated regression tests in page_test.go and document_test.go for inline/external execution, DOM access/mutation, OnRequest, OnLoad ordering, module rejection and script errors.
- [x] Move OnLoad dispatch until all supported classic scripts have completed.
- [x] Document the runtime boundary, supported script subset, error handling and remaining browser semantics in README.md and docs/architecture.md.

## Implementation sequence

1. [x] Inspect the current Go version, Page navigation flow, DOM API, existing event hooks and CI requirements.
2. [x] Archive this plan and update the master plan / roadmap before implementation.
3. [x] Add the pinned runtime dependency and internal runtime adapter with context cancellation and execution limits.
4. [x] Add script extraction, external source loading and sequential execution; keep external script requests within the existing network hook pipeline.
5. [x] Add minimal document/element bindings and ensure JS-originated DOM changes use public mutation methods.
6. [x] Add colocated tests for inline/external execution, DOM mutation, request hook and OnLoad ordering; [x] add context interruption regression coverage.
7. [x] Update architecture and public documentation; clearly list unsupported script features.
8. [ ] Run focused tests, CGO_ENABLED=0 go test ./..., and CGO_ENABLED=0 go vet ./...; record CI status and continue independent of CI failures.

## Design constraints and non-goals

- Keep Go 1.23 compatibility and CGO_ENABLED=0 support.
- Never launch or embed Chrome, Chromium, Firefox, or WebKit.
- No Node.js globals, filesystem access, process access, or unrestricted host-object reflection.
- No full HTML parser-time execution model, event loop, timers, workers, module loader, fetch/XHR, or layout/render integration in this first increment unless a later stage explicitly plans them.
- The initial DOM bridge is intentionally a subset, not a claim of full WHATWG DOM conformance.
- Runtime instances are page/navigation-owned and must not be used concurrently.
- Bound script source size, call stack, and execution time; context cancellation must interrupt long-running JavaScript.
- A script error must be surfaced as a navigation error with script URL/source context. The old page state remains intact until the new document and supported script phase succeeds.

## Progress

- [x] Plan archived before implementation.
- [x] Goja dependency pinned at `v0.0.0-20250630131328-58d95d85e994`; its module declares Go 1.20, and this project remains Go 1.23.
- [x] Added inline/external classic script execution, bounded execution, Context interruption, DOM bridge, script request hooks, and OnLoad-after-script ordering.
- [x] Added colocated regression tests in `page_test.go` and `document_test.go`.
- [x] Updated README and architecture pipeline.
- [ ] Exact code/documentation head `6cf6c6ebbb400780d019d04f9acf1714080a0fb4`: Actions run [50502413039](https://github.com/jilieryuyi/go-headless/actions/runs/50502413039) is queued.
- [ ] Run results for CGO-disabled Go Test/Vet on Ubuntu, macOS and Windows are pending. This environment cannot run the repository's Go toolchain locally.
