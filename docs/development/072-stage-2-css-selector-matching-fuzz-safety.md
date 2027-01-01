# Stage 072 — CSS selector matching fuzz safety

## Goal

Extend selector robustness checks from parser-only determinism to the integrated selector matching path.

## Implementation

Added `FuzzCSSSelectorMatchingDeterminism` to `css_test.go`. It exercises the existing selector parser and matcher against a fixed representative DOM containing nested elements, attributes, sibling relationships, and classes. The seed corpus covers combinators, structural and functional pseudo-classes, attribute selectors, malformed delimiters, dangling escapes, and empty input.

For each input, the target evaluates the same selector twice and asserts that both evaluations return the same DOM node. Any panic is reported by Go's fuzzing engine. Inputs larger than 64 KiB are skipped to keep fuzz execution bounded.

## Test organization

All CSS tests and fuzz targets remain together in the root package's `css_test.go`; no standalone test file is introduced.

## Verification

The exact implementation commit must pass `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows. Extended mutation fuzzing can be run with:

```sh
CGO_ENABLED=0 go test -run=^$ -fuzz=FuzzCSSSelectorMatchingDeterminism -fuzztime=30s
```

This stage improves panic and determinism coverage; it does not claim complete Selectors conformance.
