# Stage 994 — Script execution phase ordering

## Goal

Make the current sequential navigation fallback respect script scheduling phases so defer-class scripts cannot run ahead of parser-blocking or async-class scripts merely because they appear earlier in the document.

## Implementation

- Add an explicit execution-order projection to the existing script execution plan.
- Preserve document order within parser-blocking, async, and defer classes.
- Execute parser-blocking work first, async-class work second, and defer-class work last.
- Keep the original all-scripts document-order view immutable for diagnostics and later fetch-completion scheduling.
- Add regression coverage in the existing `page_pipeline_test.go`; do not create a separate test file.

## Limitations

Async external scripts are still fetched and executed sequentially in document order within the async class. This stage does not claim browser-accurate fetch-completion timing or parallel fetching. The next stage must add bounded concurrent fetch, serialize JS execution on the single page realm, and apply candidate/request-observer side effects safely on the navigation goroutine.

## Validation

- [x] Execution phase ordering implemented.
- [x] Regression test covers interleaved classes and stable document order within each class.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
- [ ] Fix failures and record exact-head results.
