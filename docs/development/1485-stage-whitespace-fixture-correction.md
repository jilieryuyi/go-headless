# Stage 1485 — correct raw-string whitespace fixtures

## Root cause

The Stage 1484 HTML snippets used Go raw-string literals with the characters \n. Raw strings do not interpret escapes, so the test inserted literal backslash+n text rather than whitespace-only content. The child-discovery helpers correctly treated that non-whitespace text as inline content.

## Changes

- Replaced the two literal escape sequences with actual newline characters in `layout_test.go`.
- Kept the regression cases in the existing `TestLayoutInFlowBlockChildDiscoveryRespectsInlineEdges` table.
- No production layout code changed; no new test file created.

## Validation

- [ ] `go test ./... -run TestLayoutInFlowBlockChildDiscoveryRespectsInlineEdges -count=1 -v`
- [ ] `go test ./... -count=1 -v -timeout 10s`
- CI results are intentionally ignored.
