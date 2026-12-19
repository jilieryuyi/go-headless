# Stage 395 — CSS namespace declaration order and selector binding integration

## Goal

Verify the end-to-end interaction between CSS namespace declarations, stylesheet prelude ordering, namespace binding snapshots, and selector matching.

## Planned changes

- Cover duplicate prefix declarations and confirm the last valid declaration before the stylesheet rule is effective.
- Cover default namespace and explicit prefixed selectors against elements in distinct namespaces.
- Cover namespace declarations appearing after a qualified rule and confirm they do not retroactively or prospectively alter the stylesheet's namespace environment.
- Keep all CSS regression tests colocated in root `css_test.go`.
- Record Stage 394 CI status, but do not wait for queued or failed CI before advancing.

## Progress

- [x] Inspect `parseCSS` namespace prelude handling and per-rule namespace binding snapshots.
- [x] Inspect existing namespace parser and selector matching regression coverage.
- [x] Add focused end-to-end namespace declaration/order/matching regressions in `css_test.go`: last prefix declaration wins; default and explicit prefix selectors match their namespace URIs; declarations after a qualified rule do not alter later rule bindings.
- [ ] Run focused namespace tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` when an execution environment is available.
- [ ] Run focused namespace tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`; no local execution evidence is available in this workflow.
- [ ] Record exact-head Linux/macOS/Windows CI and CSS fuzz status. Stage 395 Go run [50417666900](https://github.com/jilieryuyi/go-headless/actions/runs/50417666900) and CSS fuzz run [50417666884](https://github.com/jilieryuyi/go-headless/actions/runs/50417666884) are queued. Stage 394 Go run [50417333237](https://github.com/jilieryuyi/go-headless/actions/runs/50417333237) remains queued and fuzz run [50417333227](https://github.com/jilieryuyi/go-headless/actions/runs/50417333227) remains in progress. CI does not block Stage 396.

## Status

IMPLEMENTED; VALIDATION PENDING.
