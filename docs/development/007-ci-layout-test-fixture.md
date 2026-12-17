# CI regression: correct layout fixture root indexing

## Context

The workflow for commit `574c892eadeb6a7713b98a0934f4d34b251041f0` passed dependency setup and compilation on Linux and Windows, but `go test ./...` panicked in `TestDocumentBlockLayout` at `layout_test.go:17`. The fixture assumed the layout root contained two element boxes and selected index 1. The layout implementation omits the non-rendered `head` element, so the only rendered child of `html` is `body`, at index 0.

## Change

- Updated root-to-body traversal in the colocated `layout_test.go` fixtures to select the rendered body at index 0.
- Kept all layout tests beside `layout.go`; no production layout behavior was changed.
- Updated the development plan to record the actual CI failure rather than the earlier compile issue.

## Verification

- CI on the parent commit confirmed the same panic on Linux and Windows.
- The corrected tests are committed for a fresh cross-platform CI run. This record does not claim that the new run has passed.
