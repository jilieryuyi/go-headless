# Stage 071 — CSS selector parser fuzz seeds and invariants

## Goal

Add a Go fuzz target around the bounded CSS selector tokenizer and selector-list parser. The target focuses on panic discovery and deterministic behavior for arbitrary byte-derived strings.

## Implementation

Added `FuzzCSSSelectorParserDeterminism` to `css_test.go`. Its seed corpus includes valid selectors, nested functional pseudo-classes, quoted delimiters, escapes, malformed delimiters, incomplete functions, invalid branches, deeply nested parentheses, and non-UTF-8 bytes.

For every fuzz input, the target invokes tokenization and selector-list parsing twice. It verifies that tokenizer acceptance and token output are deterministic, and that serialized selector-list output is deterministic. Go's fuzzing engine reports panics as failures.

## Scope

This stage adds a fuzz entry point and regression seed corpus; it does not change selector grammar or claim that a bounded parser supports all CSS syntax. The fuzz target runs its seed corpus during ordinary `go test ./...`; extended mutation fuzzing can be run with `go test -fuzz=FuzzCSSSelectorParserDeterminism`.

All CSS tests and fuzz targets remain in `css_test.go`.

## Verification

Exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows are pending. Stage acceptance requires all three platforms to pass.
