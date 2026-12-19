# Stage 773 — Reconcile Goja module requirements with Go 1.23

**Status: PLANNED**

## Context

The exact-head CI for the prior JavaScript runtime integration fails on all three operating systems before package tests run. Go 1.23 reports that the module files need updates and explicitly requests `go mod tidy`. The current `go.mod` lists Goja and a partial set of transitive modules, while the checked-in `go.sum` already contains additional checksums downloaded during CI.

## Acceptance criteria

- [ ] Reconcile `go.mod` with the dependency graph of the pinned Goja revision without changing the Go version or upgrading dependencies unnecessarily.
- [ ] Preserve `CGO_ENABLED=0` compatibility.
- [ ] Keep `go.sum` consistent with the resolved graph; avoid removing valid checksums unless `go mod tidy` evidence supports it.
- [ ] Run `go mod tidy` (or reproduce its exact module-file result), `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Record exact-head Linux/macOS/Windows CI; continue development regardless of queued or failed CI.

## Implementation sequence

1. [x] Inspect exact-head CI failure logs and pinned Goja dependency metadata.
2. [x] Archive this plan and update the master plan / roadmap before dependency changes.
3. [ ] Add the missing pinned indirect requirements in a minimal, reproducible way.
4. [ ] Verify module consistency and run all tests/vet available in this environment.
5. [ ] Record exact-head Actions result and remaining limitations.

## Constraints

- Work directly on `main`.
- Do not upgrade Goja or Go unless required by evidence.
- Do not treat CI failure as a reason to stop unrelated implementation work.

## Progress

- [x] Confirmed main baseline: `90b0918995fc787cbf86ed7d3c01a31e002357bf`.
- [x] Inspected failing prior Actions run [50502894708](https://github.com/jilieryuyi/go-headless/actions/runs/50502894708): all three OS jobs stop at `go test ./...` with “updates to go.mod needed; go mod tidy”.
- [x] Confirmed the pinned Goja revision requires additional modules already represented in `go.sum`.
- [ ] Dependency correction and verification pending.
