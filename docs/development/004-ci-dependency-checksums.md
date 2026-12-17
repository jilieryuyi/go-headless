# CI Baseline Repair — Dependency Checksums

## Finding

The GitHub Actions run for the DOM attribute commit failed before compiling or executing tests. The Ubuntu log reported a missing `go.sum` entry for `golang.org/x/net/html`, imported by the repository. The same workflow matrix runs the same dependency resolution on Linux, macOS, and Windows.

## Change

- Added `go.sum` entries for the exact direct dependency already pinned in `go.mod`: `golang.org/x/net v0.38.0`.
- Did not change the dependency version or add a new dependency.
- Updated the development plan to require successful checks on the exact commit before calling a stage verified.

## Changed files

- `go.sum`
- `docs/development/000-development-plan.md`
- `docs/development/004-ci-dependency-checksums.md`

## Verification

- The previous CI failure was traced to dependency checksum resolution, not a test assertion.
- The new commit triggers the repository's existing Linux, macOS, and Windows test/vet matrix.
- This record must be amended only after the new run completes; no passing result is claimed at commit time.

## Next step

Inspect the new run. If it passes, resume Stage 1 DOM work with a separate implementation and colocated-test commit.
