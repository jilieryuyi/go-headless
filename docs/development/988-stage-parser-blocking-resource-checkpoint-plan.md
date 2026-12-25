# Stage 988 — Parser-blocking resource checkpoint plan

## Goal

Turn the stylesheet order snapshots recorded in Stage 987 into an explicit per-script resource checkpoint plan. This separates scheduling decisions from navigation-owned I/O and gives the next integration stage a stable, testable input.

## Implementation

- Added `ScriptResourceCheckpoint` as the immutable-by-convention plan for one parser-blocking classic script.
- Added `BuildScriptResourceCheckpoints(ResourceDiscovery)` to resolve each script's preceding stylesheet order list against discovered stylesheet requests.
- Attach an external classic-script request when the parser-blocking script has a valid discovered request.
- Exclude async, defer, module, and unsupported/data-block scripts from parser-blocking checkpoints.
- Preserve the script's own document/resource order and copy the stylesheet-order slice so the checkpoint does not alias mutable record metadata.
- The helper performs no network I/O. Fetching, response validation, byte-budget accounting, and cancellation remain owned by the navigation candidate.

## Regression coverage

All tests remain grouped in `page_pipeline_test.go`.

- A parser-blocking external classic script receives only stylesheets before its own position.
- The external script request is attached to the matching checkpoint.
- A stylesheet after the script is not included.
- Async and defer scripts do not create parser-blocking checkpoints.

## Remaining integration

- Navigation still parses the complete response before resource discovery and currently loads all external stylesheets before executing the script plan.
- The checkpoint plan is not yet wired into `Navigate`; it does not claim parser-time execution semantics.
- Next, drive the resumable parser session from the navigation candidate, resolve each checkpoint at the matching yielded script, fetch only pending preceding stylesheets and the blocking script through the shared ResourceFetcher/ResourceBudget, execute in the candidate's shared JS runtime, and resume the same parser state.
- Preserve stylesheet imports, media applicability, redirects, HTTP status handling, cancellation, per-resource limits, total navigation budget, and candidate commit isolation.
- Async/defer/module execution queues remain separate follow-up work; module execution is still unsupported.

## Acceptance criteria

- [x] Build a deterministic checkpoint per parser-blocking classic script.
- [x] Resolve stylesheet dependencies by resource order and exclude later stylesheets.
- [x] Attach matching external classic-script requests.
- [x] Exclude async/defer/module/unsupported scripts from parser-blocking checkpoints.
- [x] Add colocated regression coverage.
- [ ] Integrate checkpoint execution with resumable parser sessions in navigation.
- [ ] Validate focused/full tests, vet, race, CGO-disabled checks, and Linux/macOS/Windows CI.

## Validation status

Changes are committed directly to `main`. Exact-head CI is queued; see [the latest workflow runs](https://github.com/jilieryuyi/go-headless/actions). No test result is claimed.
