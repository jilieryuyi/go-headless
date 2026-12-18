# Stage 264 — Aggregate fieldset validity with nested range controls

## Goal

Verify fieldset aggregate validity across nested fieldsets and disabled-fieldset candidate boundaries when numeric range constraints are present.

## Plan and progress

- [x] Inspect descendant aggregation and `isCSSDisabledByFieldset` candidate handling.
- [ ] Assert an out-of-range descendant invalidates both inner and outer fieldsets.
- [ ] Assert disabled out-of-range descendants are excluded from aggregate invalidity.
- [ ] Assert an out-of-range control in the first legend remains a candidate inside a disabled fieldset.
- [ ] Add tests to `css_validity_container_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; integration tests pending.

## Progress update

- [x] Added nested inner/outer fieldset range-failure coverage.
- [x] Added disabled-only and first-legend exception coverage.
- [x] Kept tests in `css_validity_container_test.go`.
- [x] Ubuntu full `go test ./...` and `go vet ./...` passed in exact-head Actions run [50300466390](https://github.com/jilieryuyi/go-headless/actions/runs/50300466390).
- [ ] Windows test/vet still running; macOS remains queued at last check.

Test commit: [9e8050d3d8ecf2c34e8457c4668af1e30b86a092](https://github.com/jilieryuyi/go-headless/commit/9e8050d3d8ecf2c34e8457c4668af1e30b86a092).
