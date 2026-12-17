# Development Plan

## Working agreement

- Target repository: `jilieryuyi/go-headless`.
- Work directly on `main`, as requested; do not create a feature branch.
- Keep each module's tests beside its implementation (Go `*_test.go` files in the same package directory).
- Before each code increment, inspect the current `main` head and the exact files being changed.
- Prefer small, reviewable increments. Do not overwrite concurrent changes or force-update refs.
- Every stage gets a development record under `docs/development/` describing scope, decisions, changed files, and verification.
- Update `docs/roadmap.md` when milestone status or acceptance criteria change.
- Never describe a partial subset as full browser or standards compatibility.

## Stages

| Stage | Scope | Exit criteria |
| --- | --- | --- |
| 0. Repository audit and plan | Record baseline, architecture, constraints, and prioritized work | Audit and this plan committed; no unverified capability claims |
| 1. DOM foundation | Define engine-owned node/attribute access and safe mutation semantics, then selectors/serialization gaps | API behavior documented; focused tests colocated; existing tests and CI pass |
| 2. CSS correctness | Improve parser recovery/tokenization and selector/cascade behavior in bounded increments | Regression tests cover accepted syntax and malformed input; unsupported syntax is explicit |
| 3. Layout correctness | Address documented block-flow gaps, beginning with parent/child and empty-block margin collapsing and BFC boundaries | Geometry fixtures cover positive, negative, and mixed margins; unsupported cases documented |
| 4. Paint pipeline | Display list, raster backend, paint primitives, then image encoding and screenshot API | Deterministic image fixtures; CGO-disabled tests pass |
| 5. Runtime/platform | Evaluate JavaScript and browser-platform work only after static rendering foundations | Explicit engine boundary, per-page isolation, resource/security limits, compatibility tests |

## Current progress

- Stage 0 (repository audit and plan): recorded in `001-project-audit.md` and `002-stage-0-baseline.md`.
- Stage 1 (DOM foundation): in progress; the first increment adds basic attribute mutation and colocated regression tests.

## Immediate next increment

Continue Stage 1 with a bounded DOM behavior: define text-content replacement and element serialization semantics, or expand selector coverage only after writing acceptance tests. Then proceed to CSS parser recovery. Do not start a large standards implementation without a bounded acceptance test.

## Verification policy

For each code stage, run the narrow package tests first, then:

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

The repository CI currently runs these checks on Linux, macOS, and Windows. If execution is unavailable through the connected GitHub interface, report that limitation explicitly and do not claim the checks passed; inspect the resulting GitHub Actions run when available.
