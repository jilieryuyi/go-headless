# Engine extraction Stage 0002 — CSS DOM adapter contract

**Date:** 2027-01-02  
**Branch:** `main`  
**Status:** IMPLEMENTED; local package-build validation pending.

## Delivered

- Created the importable `github.com/jilieryuyi/go-headless/css` package.
- Added a DOM-neutral `Node` interface covering node kind, element name, namespace, text, namespace-aware attributes, parent/child/sibling traversal.
- Added optional `StateProvider` so browser- or renderer-managed pseudo-class states can be supplied without coupling CSS to a particular DOM implementation.
- Documented the adapter contract and package purpose.
- No dependencies on root `go-headless` or `internal/html5`; no new test files.

## Boundary rationale

The CSS implementation currently reads HTML DOM fields directly in selector matching and cascade traversal. This contract is the seam for the root HTML adapter and a future SVG DOM adapter. The next stage will move a genuinely DOM-independent CSS primitive into this package, then migrate parser/selector/cascade logic behind the adapter incrementally.

## Next local commands

```bash
gofmt -w css/node.go css/doc.go
go test -p 1 ./css
go test -p 1 . -run '^TestCSS.*$' -count=1 -v -timeout=180s
```

A `[no tests to run]` result for the root regexp is not acceptance; it must execute the existing CSS test suite. Ignore CI results.
