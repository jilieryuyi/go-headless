# Stage 992 — Wire resumable parser checkpoints into navigation

## Goal

Use the resumable HTML5 parser for the default navigation path so parser-blocking classic scripts run at their HTML parsing boundary, while preserving the existing transaction and fallback behavior.

## Implementation

- `Page.Navigate` now detects `ResumableHTMLDocumentParser` and creates a live `HTMLDocumentParserSession` over the fetched response body.
- The default HTML5 parser session is driven through `runParserBlockingScriptSession`; each parser-blocking classic script invokes the candidate-owned Stage 991 checkpoint handler before parsing resumes.
- A single navigation-owned `parserScriptExecutionSession` is created for the live Document and reused for parser-blocking scripts.
- The completed live Document is then used for the normal final resource discovery, image loading, commit, and notification lifecycle.
- Stylesheets already prepared at parser checkpoints are skipped by the post-parse stylesheet pass. Already-prepared inline style nodes are skipped as well.
- The CSS `@import` cache is shared across parser-time and post-parse stylesheet preparation.
- Inline stylesheet media conditions are evaluated at parser and post-parse preparation; explicitly inactive style nodes are marked as prepared-empty so CSS collection does not fall back to applying their raw text.
- `executeDocumentScripts` accepts an optional parser execution session, skips scripts already executed at parser pauses, preserves their original document order numbers, and reuses the same Runtime/DOM bridge for remaining classic scripts (including the existing async/defer post-parse path).
- Custom `HTMLDocumentParser` implementations that do not implement `ResumableHTMLDocumentParser` continue through the existing whole-document `Parse` fallback.

## Regression coverage

Added `TestNavigateUsesResumableParserAndExecutesBlockingScriptsBeforeLaterDOM` in `page_pipeline_test.go`:

- Confirms the preceding external stylesheet is requested before the external parser-blocking script.
- Confirms the parser-blocking executor sees the preceding stylesheet prepared.
- Confirms later body content is not yet present when parser-blocking scripts execute.
- Confirms external and following inline parser-blocking scripts share one Runtime.
- Confirms the final committed Document contains the later body content.
- Confirms the already-executed parser-blocking scripts are not run again by the post-parse script pass.

The existing configured non-resumable parser navigation test remains the fallback regression.
- `TestComputedStyleHonorsExplicitlySkippedInlineStylesheet` verifies inactive inline media styles do not fall back to raw CSS parsing.

## Remaining work / known boundaries

- Async and defer scripts still use the existing post-parse sequential execution path; their true browser scheduling semantics are not implemented here.
- CSS cascade ordering remains bounded by the current stylesheet model and existing post-parse preparation architecture; a later stage should unify stylesheet ordering by DOM position across external and inline sheets.
- Modules remain unsupported, consistent with the existing script pipeline.
- Validate focused/full Go tests, `go vet`, race, CGO-disabled checks, and all platform CI. Do not infer test success while workflows are queued.

## Acceptance criteria

- [x] Default navigation uses the resumable HTML5 parser session.
- [x] Parser-blocking classic scripts run before the parser consumes later document content.
- [x] Reuse one navigation-owned JS Runtime and DOM bridge.
- [x] Do not fetch/prepare already-resolved blocking stylesheets twice in the post-parse pass.
- [x] Do not execute parser-blocking scripts twice.
- [x] Retain non-resumable custom parser fallback.
- [x] Add navigation-level integration regression coverage.
- [ ] Verify all CI platforms and address any failures.
- [ ] Implement true async/defer scheduling and complete DOM-position CSS cascade ordering in follow-up stages.
