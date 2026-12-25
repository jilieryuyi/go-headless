# CI Baseline Repair — Dependency Checksums

## Finding

The first CI repair added the checksum for `golang.org/x/net v0.38.0`, but the next GitHub Actions run progressed further and then failed with `go: updates to go.mod needed; to update it: go mod tidy`. Inspection of the pinned dependency's module metadata showed that it declares Go 1.23.0 and four module-graph dependencies.

## Change

- Set the module language version to `go 1.23.0`, matching the dependency's declared minimum.
- Recorded the dependency graph required by `golang.org/x/net v0.38.0`: `x/crypto v0.36.0`, `x/sys v0.31.0`, `x/term v0.30.0`, and `x/text v0.23.0` as indirect requirements.
- Added the corresponding module and go.mod checksums to `go.sum`.
- No application dependency version was upgraded.

## Changed files

- `go.mod`
- `go.sum`
- `docs/development/004-ci-dependency-checksums.md`

## Verification

- The prior CI failure is now understood as an incomplete Go module graph, not an application test failure.
- The revised module metadata triggers a fresh Linux, macOS, and Windows test/vet matrix.
- This repair is not considered verified until the exact commit's matrix completes successfully.

## Next step

Inspect the new CI run. Once green, keep Stage 1 DOM changes and follow-up selector work isolated in their own commits with colocated tests.
