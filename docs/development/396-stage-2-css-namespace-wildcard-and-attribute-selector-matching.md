# Stage 396 — CSS namespace wildcard and attribute selector matching

## Goal

Close selector matching gaps around wildcard/empty namespace qualifiers, namespaced attributes, and undeclared prefixes.

## Planned changes

- Exercise type selectors `*|name` and `|name` against elements in named and empty namespaces.
- Exercise attribute selectors `[*|attr]`, `[|attr]`, and `[prefix|attr]` with mixed namespaced and unnamespaced attributes.
- Verify default element namespaces do not implicitly namespace attribute selectors.
- Verify undeclared prefixes fail closed for both type and attribute selectors.
- Keep CSS tests colocated in root `css_test.go`.

## Progress

- [x] Inspect namespace-aware type and attribute matching implementations.
- [x] Inspect existing Stage 395 end-to-end namespace tests.
- [x] Add table-driven type-selector coverage for `*|name`, `|name`, declared prefixes, and undeclared prefixes in `css_test.go`.
- [x] Add attribute-selector coverage for unqualified, empty-prefix, wildcard, declared-prefix, and undeclared-prefix attributes; verify the default element namespace does not implicitly namespace attributes.
- [ ] Run focused namespace tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`; no local execution evidence is available in this workflow.
- [ ] Record exact-head Linux/macOS/Windows CI and CSS fuzz status. Stage 396 Go run [50417880418](https://github.com/jilieryuyi/go-headless/actions/runs/50417880418) is queued and CSS fuzz run [50417880416](https://github.com/jilieryuyi/go-headless/actions/runs/50417880416) is in progress for code/test commit `43dddc9`. Stage 395 Go run [50417666900](https://github.com/jilieryuyi/go-headless/actions/runs/50417666900) remains queued and fuzz run [50417666884](https://github.com/jilieryuyi/go-headless/actions/runs/50417666884) remains in progress. CI does not block Stage 397.

## Status

IMPLEMENTED; VALIDATION PENDING.
