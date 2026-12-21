# Stage 969 — Classic-script type filtering during token discovery

**Status: implementation and colocated regression committed; focused/full validation and exact-head CI pending.**

## Changes

- Align incremental token discovery with the classic JavaScript MIME-type allowlist already used by DOM-based execution.
- Ignore module scripts and non-executable data blocks such as `application/ld+json`.
- Accept classic JavaScript MIME types case-insensitively and tolerate MIME parameters.
- Preserve source-order positions when non-classic script elements are skipped.
- Keep regression coverage in the existing `page_pipeline_test.go`; no new test file.

## Validation and boundaries

- Run focused scanner tests, the full `CGO_ENABLED=0 go test ./...` suite, race detector, and `go vet`.
- Verify exact-head Linux, macOS, and Windows CI; repair failures and continue.
- This stage does not implement parser-time execution, HTML tree-builder integration, or async/defer event-loop scheduling. Those remain in the Stage 571/568 follow-up plan.
