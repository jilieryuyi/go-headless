# CI Baseline Repair — Layout Compile Error

## Finding

After the Go module graph was completed, the Ubuntu CI job successfully downloaded the pinned dependency and reached package compilation. Compilation then failed because `layout.go` declared `usedMargins` in `resolveBlockWidth` but never used it. This is an existing compile-time defect unrelated to the DOM changes.

## Change

- Removed the unused local declaration.
- Kept layout behavior unchanged; the variable had no reads or side effects.
- Added this record and linked the development records from the roadmap.

## Changed files

- `layout.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/006-ci-layout-compile-fix.md`

## Verification

- The exact CI failure was confirmed from the Ubuntu job log for commit `307202fdf666870573bc45ee498152a665bbc12e`.
- The correction triggers a fresh Linux, macOS, and Windows matrix.
- Do not mark CI green until all jobs for the new commit pass.

## Next step

Re-run the full matrix. Once the repository compiles and tests pass, resume Stage 1 DOM implementation without combining unrelated layout behavior changes.
