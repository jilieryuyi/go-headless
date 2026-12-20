# Stage 844 — Explicit Test262 harness include loading

**Status: implementation and colocated regression tests committed; local execution and exact-head CI verification pending**

## Goal

Add a safe, explicit loader for Test262 harness include files from a caller-supplied `io/fs.FS`. Keep suite discovery, harness resource loading, and execution separate so no upstream file is fetched or executed implicitly.

## Work items

- [x] Archive the stage plan before implementation.
- [x] Add a loader that accepts an `fs.FS`, harness root, and include names.
- [x] Validate include paths against empty, absolute, traversal, backslash, and invalid fs paths.
- [x] Read only explicitly requested include files and return a name-to-source map compatible with `test262ExecutionOptions.Includes`.
- [x] Deduplicate repeated include names while preserving deterministic behavior.
- [x] Return contextual errors for invalid roots, missing files, directories, and read failures.
- [x] Add colocated tests for successful loading, multiple includes, duplicates, missing files, traversal, absolute paths, and invalid roots.
- [x] Document caller responsibility for pinned checkout and explicit include loading; do not claim `$262` host support or full harness compatibility.
- [ ] Run focused/full/race/vet checks and inspect exact-head CI; CI remains non-blocking.

## Design constraints

- Standard library only (`io/fs`, `path`, `strings`).
- No network access, implicit discovery, source evaluation, or mutation of the supplied filesystem.
- Harness root must be a valid directory within the supplied filesystem.
- Include names are slash-separated paths relative to harness root; reject path escape attempts before reading.
- Return raw source strings; execution remains the executor's responsibility.
- Keep implementation and tests together in `js/test262_harness.go` and `js/test262_harness_test.go`.

## Verification

GitHub source editing does not execute Go commands. Record exact-head Actions status and keep local verification pending until actual successful evidence is available. CI failures do not block subsequent work.
