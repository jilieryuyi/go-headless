# Stage 987 — Per-script stylesheet blocking checkpoints

## Goal

Record which applicable stylesheet resources precede each parser-blocking classic script. This creates a deterministic scheduler input without prematurely executing scripts or changing current navigation behavior.

## Implementation

- Extended ScriptRecord with BlockingStylesheetOrders.
- Resource discovery tracks applicable stylesheet resource order as it walks the document in tree order.
- Each parser-blocking classic script receives a snapshot of stylesheet order values encountered before that script.
- Async classic scripts and deferred/module scripts do not receive parser-blocking stylesheet dependencies.
- Stylesheets appearing after a script are excluded from that earlier script's blocker list.
- Existing stylesheet media, disabled, alternate, template-inert, and foreign-content filters remain in effect.

## Regression coverage

All tests remain in page_pipeline_test.go.

- A parser-blocking inline script sees only preceding stylesheet orders.
- An async script has no parser-blocking stylesheet dependencies.
- A later parser-blocking classic script sees both earlier and intervening applicable stylesheets.
- Resource order remains document-order stable across stylesheets and external scripts.

## Scope and scheduler contract

This stage records dependencies only; it does not implement stylesheet loading checkpoints or alter the current behavior, which loads discovered stylesheets before executing scripts. The incremental scheduler must resolve each recorded stylesheet order against the candidate's loaded stylesheet results and wait only for the blockers belonging to the script currently paused by the parser.

## Acceptance criteria

- [x] Track applicable preceding stylesheet resource order during document-order discovery.
- [x] Attach blocker snapshots only to parser-blocking classic scripts.
- [x] Exclude later stylesheets and async/deferred scripts from parser-blocking dependencies.
- [x] Add colocated regression coverage for blocker sets and resource order.
- [ ] Add a navigation-owned stylesheet checkpoint resolver for each paused script.
- [ ] Fetch and execute external classic scripts at parser pauses under existing resource budgets.
- [ ] Integrate parser session continuation with candidate navigation commit/cancellation.
- [ ] Validate focused/full tests, vet, race, CGO-disabled checks, and Linux/macOS/Windows CI.

## Validation status

Changes are committed directly to main. Exact-head Actions run is queued; see [the latest workflow runs](https://github.com/jilieryuyi/go-headless/actions). No test result is claimed.
