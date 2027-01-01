# Stage 991 — Candidate-owned parser checkpoint handler

## Goal

Implement the navigation-owned dependency and execution handler used when the resumable HTML parser yields a parser-blocking classic script.

## Implementation

- Added `Page.handleParserBlockingCheckpoint` to prepare the checkpoint's preceding external stylesheets and then execute its script in the persistent JS realm.
- Reuses the navigation `ResourceFetcher`, `ResourceBudget`, request observer path, CSS processor, CSS import expansion/cache, and candidate resource/style/script collections.
- Resolves CSS imports before parsing the expanded stylesheet and records prepared rules against the original live DOM node.
- Added `prepareInlineStylesBeforeParserScript`, which prepares only inline style elements encountered before the yielded script, honors viewport media matching, and skips already-prepared nodes.
- External classic scripts are fetched through the existing bounded `fetchScriptForCandidateWithLimit` path, including redirects, HTTP status validation, request notification, and candidate resource retention.
- The script is executed only after all preceding stylesheet dependencies have been fetched and parsed successfully.
- Added loader/base URL validation and cancellation checks during dependency traversal.

## Regression coverage

Tests remain colocated in `page_pipeline_test.go`:

- External stylesheet, nested CSS import, preceding inline style, and external script are processed in dependency order.
- The script executor receives the live Document and persistent Runtime only after CSS preparation succeeds.
- Failed preceding stylesheet HTTP status prevents script execution.

## Remaining integration

- This stage adds and tests the candidate-owned handler but does not yet change `Page.Navigate` to construct `HTMLDocumentParserSession` or call `runParserBlockingScriptSession`.
- The existing whole-document parser and batch resource/script pipeline remain the active navigation path.
- Next stage must wire the resumable path into Navigate, avoid duplicate stylesheet and parser-blocking script work, preserve async/defer behavior, and keep the non-resumable custom parser fallback intact.
- Validate focused/full Go tests, vet, race, CGO-disabled checks, and all platform CI. Do not infer success from queued workflows.

## Acceptance criteria

- [x] Load preceding external stylesheets with the navigation's shared resource budget.
- [x] Expand CSS imports before script execution.
- [x] Prepare preceding inline style blocks at the parser checkpoint.
- [x] Fetch external parser-blocking classic scripts through the existing bounded script loader.
- [x] Execute only after stylesheet preparation succeeds, in the persistent realm.
- [x] Add colocated dependency-order and failure-path regression tests.
- [ ] Wire the handler into `Page.Navigate` through the resumable parser session.
- [ ] Avoid duplicate CSS/script execution and preserve async/defer and custom-parser fallback behavior.
