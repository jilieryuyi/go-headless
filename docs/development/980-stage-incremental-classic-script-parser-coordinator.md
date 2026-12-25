# Stage 980 — Incremental classic-script parser coordinator

## Goal

Connect the existing cancellation-aware HTML token scanner and script-parser lifecycle model with a small coordinator. Keep the HTML5 tree builder authoritative until a resumable implementation can preserve WHATWG tree-construction semantics.

## Implementation

- Added `scriptParserCoordinator` in `javascript.go`.
- Parser-blocking classic scripts pause the coordinator while the supplied execution callback runs, then resume after successful completion.
- Async and defer classic scripts are collected into separate ordered queues. This stage deliberately does not claim async fetch-completion ordering, defer-after-parse execution, or event-loop semantics.
- Scanner errors and cancellation transition the coordinator to failed; script callback failures are wrapped with the script order and also transition to failed.
- Queue accessors return copies so callers cannot mutate coordinator-owned scheduling state.
- Reused `page_pipeline_test.go` for all new tests to keep same-module coverage together.

## Validation

- [x] Implementation and regression tests committed on `main`.
- [ ] Focused coordinator/scanner tests.
- [ ] Full `CGO_ENABLED=0 go test ./...`.
- [ ] `go test -race ./...` and `go vet ./...`.
- [ ] Exact-head Linux, macOS, and Windows CI.

The exact-head GitHub Actions run [50728570521](https://github.com/jilieryuyi/go-headless/actions/runs/50728570521) has been created. At the time of this record update, all three matrix jobs (Ubuntu, macOS, and Windows) are queued; no pass/fail result is available yet.

## Explicit limitations / next work

This is a tokenizer-level coordination boundary, not a resumable HTML5 Tree Builder. The scanner emits a script after its closing token; the callback pause/resume boundary therefore does not yet pause DOM construction at the parser's script insertion point. The next increment must investigate or implement a resumable tree-builder integration without regressing malformed-markup recovery, insertion modes, raw-text handling, or document order. Async and defer queues remain handoff data for the navigation scheduler.
