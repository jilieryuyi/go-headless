# Stage 990 — Persistent JavaScript realm for parser pauses

## Goal

Prepare the JavaScript execution side for real navigation-time parser pauses. Every parser-blocking classic script in one navigation must execute in one persistent JS realm connected to the same live Document.

## Implementation

- Added `parserScriptExecutionSession`, which owns one Goja runtime and one DOM bridge for a resumable parser lifecycle.
- Added `Page.newParserScriptExecutionSession` to initialize the realm and select the configured `ScriptExecutor` (or the default Goja executor).
- Added `parserScriptExecutionSession.Execute` for already-prepared parser-blocking classic script source.
- Reuses the same Runtime, DOM bridge, Document, and base URL across executions.
- Records successful lifecycle inputs in the navigation candidate's script execution list.
- Enforces per-script and aggregate inline/external source limits, checks cancellation, and applies the script execution timeout.
- Rejects async/defer/module/unsupported records at this parser-blocking-only boundary.
- Resource fetching remains outside this type. The future navigation checkpoint handler must fetch external scripts with `fetchScriptForCandidateWithLimit` and pass the fetched source to `Execute`.

## Regression coverage

Tests remain in `page_pipeline_test.go`:

- Two script executions receive the same non-nil runtime handle and the same live Document.
- Candidate script records preserve execution order.
- Async scripts are rejected by the parser-blocking session.
- Oversized script source is rejected before execution.

## Remaining integration

- `Page.Navigate` still follows the whole-document parse and batch stylesheet preparation path; the new persistent realm is not yet wired into it.
- Next, build the candidate-owned checkpoint handler: resolve and load preceding stylesheets and imports, fetch external script source with the existing bounded fetch path, then call this execution session from `runParserBlockingScriptSession`.
- Integrate embedded style preparation at the parser boundary so earlier inline `<style>` elements are active before a blocking script.
- Preserve navigation supersession, cancellation, candidate isolation, request observers, redirects, status validation, byte budgets, image resource loading, and non-resumable parser fallback.
- After integration, remove the duplicate whole-document script execution path for resumable navigations while preserving its fallback behavior for custom parsers.

## Acceptance criteria

- [x] Create one JS realm and DOM bridge per parser execution session.
- [x] Reuse that realm and live Document across multiple parser-blocking script executions.
- [x] Keep script execution behind the existing injectable ScriptExecutor.
- [x] Enforce script size, aggregate source, cancellation, and execution timeout boundaries.
- [x] Add colocated regression tests.
- [ ] Add a navigation-owned checkpoint handler for CSS/import and external script loading.
- [ ] Connect the handler and persistent realm to the resumable parser driver in `Page.Navigate`.
- [ ] Preserve legacy parser fallback and all candidate/resource invariants; validate focused/full tests, vet, race, CGO-disabled checks, and all platform CI.

## Validation status

Changes are committed directly to `main`. Exact-head CI is queued; no test result is claimed.
