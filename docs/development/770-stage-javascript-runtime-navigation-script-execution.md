# Stage 770 — JavaScript runtime and navigation script execution

**Status: PLANNED — implementation not started**

## Context

Stage 769 introduced Page.OnLoad, but the repository currently has no JavaScript runtime. OnLoad therefore fires after HTML parsing and document installation only. This stage begins the runtime integration so that page scripts execute before OnLoad.

The repository currently targets Go 1.23 and requires CGO-disabled builds on Linux, macOS and Windows. The runtime dependency must preserve those constraints. A pinned Goja revision whose module declares Go 1.20 is the preferred initial candidate; do not upgrade the module's Go directive just to consume a newer runtime.

## Scope and acceptance criteria

- [ ] Add a small internal JavaScript runtime adapter with one runtime instance per Page navigation/document; do not expose the third-party runtime in the public API.
- [ ] Pin a Go 1.23-compatible, pure-Go runtime revision and record the rationale/version in go.mod and architecture docs.
- [ ] Execute supported classic JavaScript scripts in document order after HTML parsing and before Page.OnLoad.
- [ ] Support inline classic scripts and same-origin/HTTP(S) external classic scripts through the page HTTP client; bound source bytes and respect navigation context cancellation.
- [ ] Route external script requests through the existing Page.OnRequest hook with independent readable request/response snapshots.
- [ ] Provide a deliberately small DOM bridge: document lookup/query, element attributes/text/HTML and supported mutation operations; mutation must continue to trigger Page.OnChange.
- [ ] Define behavior for unsupported module scripts, invalid script MIME types, and script runtime errors. Do not silently claim unsupported scripts executed.
- [ ] Prevent a failed script from corrupting the previous committed page document; document the chosen navigation error behavior.
- [ ] Add colocated regression tests: script execution/lifecycle/network tests in page_test.go; DOM bridge and script-driven mutation tests in document_test.go.
- [ ] Move OnLoad dispatch until all supported blocking scripts for the navigation have completed.
- [ ] Document the runtime boundary, supported script subset, error handling and remaining browser semantics in README.md and docs/architecture.md.

## Implementation sequence

1. [x] Inspect the current Go version, Page navigation flow, DOM API, existing event hooks and CI requirements.
2. [x] Archive this plan and update the master plan / roadmap before implementation.
3. [ ] Add the pinned runtime dependency and internal runtime adapter with context cancellation and execution limits.
4. [ ] Add script extraction, source loading and ordered execution; keep external script requests within the existing network hook pipeline.
5. [ ] Add minimal document/element bindings and ensure JS-originated DOM changes use public mutation methods.
6. [ ] Add colocated tests for execution order, DOM mutation, external resource hook, cancellation, errors and OnLoad ordering.
7. [ ] Update architecture and public documentation; clearly list unsupported script features.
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
