# Stage 984 — Resumable parser session adapter boundary

## Goal

Expose the fork's incremental parser through the existing navigation-owned parser abstraction without yet changing navigation scheduling or when scripts execute.

## Implementation

- Added the optional `ResumableHTMLDocumentParser` extension and `HTMLDocumentParserSession` contract.
- Implemented `html5DocumentParser.NewSession` using the pinned internal HTML5 parser session and the existing context-aware reader.
- Added `newDocumentFromRoot` so the public `Document` wrapper and returned script `Element` reference the exact same live HTML5 node tree owned by the parser session.
- `NextScript` returns a normal engine `Element` wrapper and checks cancellation before and after advancing the parser.
- Kept `HTMLDocumentParser.Parse` and the existing Page navigation flow on whole-document parsing. The optional session interface is not selected by navigation yet.

## Regression coverage

- Verify the returned script Element is owned by the same Document wrapper returned from the session.
- Mutate the live script node at the pause boundary and verify the mutation remains visible after parser continuation.
- Verify the live document exposes nodes before the script but not following markup until continuation.
- Verify cancellation between session creation and the first parser step is propagated.

All tests remain in `page_pipeline_test.go`.

## Scheduling constraints before navigation integration

Page navigation currently prepares document resources and stylesheets before script execution. Integrating parser-time execution must not simply run a blocking script immediately when the parser yields: stylesheets that precede the script can delay its execution, external classic scripts require bounded fetching and redirect/error handling, and async/defer scripts need separate scheduling. The next integration design must preserve these existing resource budgets and candidate-commit guarantees.

## Acceptance criteria

- [x] Add an optional resumable parser interface without breaking existing HTMLDocumentParser implementations.
- [x] Adapt the live parser tree to the existing Document/Element wrappers without copying or detaching nodes.
- [x] Preserve cancellation checks around each parser continuation.
- [x] Add colocated live-DOM mutation and cancellation regressions.
- [ ] Design resource discovery/loading checkpoints that allow preceding stylesheets to gate parser-blocking scripts.
- [ ] Define classic, async, defer, module, and template-inert script classification at parser pause points.
- [ ] Integrate parser sessions into navigation with candidate isolation and existing resource/script byte budgets intact.
- [ ] Validate navigation behavior, full tests, vet, race, CGO-disabled tests, and exact-head Linux/macOS/Windows CI.

## Validation status

The code and tests are committed on `main`. Exact-head Actions runs for the live-DOM adapter and cancellation tests are queued; see [the latest workflow runs](https://github.com/jilieryuyi/go-headless/actions).
