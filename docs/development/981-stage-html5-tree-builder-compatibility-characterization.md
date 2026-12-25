# Stage 981 — HTML5 tree-builder compatibility characterization

## Goal

Establish behavioral regression guards before attempting to make HTML5 tree construction resumable around parser-blocking scripts. The existing `x/net/html` parser remains the authoritative document parser in this stage.

## Changes

- Added table insertion-mode coverage to `page_pipeline_test.go`: implied `tbody`, row/cell ancestry, and foster-parented text around a table.
- Added script raw-text coverage: JavaScript containing markup-like text remains a text node and does not create DOM elements.
- Added misnested formatting coverage for adoption-agency recovery, retaining the expected paragraph text and formatting ancestry.
- Kept tests in the existing page-pipeline test file to avoid splitting same-module tests across additional files.

## Why this is a separate stage

A tokenizer callback alone is insufficient for browser-like parser blocking. The current navigation parses the complete document through `x/net/html` before discovering scripts from the DOM. A future integration must suspend tree construction at the correct insertion point, expose the already-built DOM to the script, and resume with the same parser state. It must not replace HTML5 parsing with naive token-to-node construction.

## Acceptance criteria

- [x] Characterize implied table section insertion and foster parenting.
- [x] Characterize script raw-text handling.
- [x] Characterize malformed nested formatting recovery.
- [ ] Identify a maintainable upstream parser extension/fork seam.
- [ ] Prototype resumable tree construction while keeping the current parser as the default.
- [ ] Cover malformed markup and relevant insertion modes across pause/resume.
- [ ] Validate focused/full tests and exact-head Linux/macOS/Windows CI.

## Validation status

Implementation and tests are committed on `main`. CI status is pending; the previous Stage 980 workflow run [50728570521](https://github.com/jilieryuyi/go-headless/actions/runs/50728570521) remains queued and does not validate this commit.

The latest test commit is [00ef51c](https://github.com/jilieryuyi/go-headless/commit/00ef51ce06e66df9b581bdced08511f77a6d5efd), with exact-head Actions run [50729175936](https://github.com/jilieryuyi/go-headless/actions/runs/50729175936). The run is queued; no platform result is available yet.