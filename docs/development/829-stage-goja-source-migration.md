# Stage 829 — Bring the Goja JavaScript engine source into js/

## Goal

Make the JavaScript engine source part of this repository under `js/`, so go-headless can maintain and extend the engine and its browser host integration together. Preserve upstream attribution and license terms.

## Baseline

- Current main head: 43bb5380a173d9adec6c5bb796a853b665d910ba.
- Current engine dependency: `github.com/dop251/goja v0.0.0-20250630131328-58d95d85e994`.
- Current integration lives in root `javascript.go` and imports the external Goja package.
- Upstream source snapshot: `dop251/goja` commit `58d95d85e9949a7bad069058977368acf30c72dd`.
- The upstream snapshot contains 137 tracked files, including 119 Go files across the root package and internal packages. Its license is MIT; preserve the complete license and copyright notices.
- This is a source-ownership migration, not a claim of full ECMAScript or browser compatibility.

## Migration decisions

1. Preserve upstream package boundaries and directory structure under `js/` (root engine package plus `ast`, `file`, `ftoa`, `parser`, `token`, and `unistring` as present in the pinned tree).
2. Rewrite only Goja's internal module import paths from `github.com/dop251/goja` to `github.com/jilieryuyi/go-headless/js`; do not rename package identifiers or change engine semantics as part of the import migration.
3. Keep upstream tests beside their corresponding source files. Keep project-level Page/DOM integration tests in root `page_test.go`.
4. Preserve upstream MIT license text and record the exact upstream commit in `js/UPSTREAM.md`.
5. Keep third-party dependencies external where appropriate; remove the direct Goja module dependency only after all production imports and module graph references have been migrated.
6. Keep browser-specific host APIs outside the ECMAScript core where possible, with a documented boundary between `js/` and go-headless's DOM/Page integration.
7. Do not blindly import Node.js compatibility packages; browser host behavior must be designed and implemented deliberately.

## Incremental execution plan

- [x] Inventory current Goja integration, pinned upstream revision, source tree size, package directories, and license.
- [x] Import the upstream Goja engine source and colocated tests into `js/`, preserving package layout and MIT notices.
- [x] Rewrite internal Goja import paths to the repository-local `js/` packages.
- [x] Add provenance and maintenance documentation in `js/UPSTREAM.md` and preserve `js/LICENSE`.
- [x] Update root Page/JavaScript integration imports to the local engine package without changing public Page APIs.
- [ ] Reconcile `go.mod` and `go.sum`; remove the external Goja module dependency only when no imports remain.
- [x] Reuse the imported upstream engine regression suite and retain existing Page.Eval / DOM bridge regressions.
- [ ] Run focused engine tests, project tests, race tests, and vet when an execution environment is available; exact-head CI remains non-blocking.
- [ ] Update the project development plan and roadmap with commit SHAs and verification evidence.

## Scope boundaries

This stage establishes repository ownership of the existing Goja engine. It does not implement a browser event loop, HTML/CSS rendering, Web APIs, navigation, storage, workers, or complete ECMAScript conformance. Those remain separately planned capabilities.

## Verification status

Source migration is committed. Import batches: 96c4242, 8a2242e, 22009fb, 25a788e, 6b8d491, 296c745, 35ded2b, 0a151d0, 8b0e382, 22e3b1c, f65bd91, 348cad1, 406ee05, b32f7d7, 02d2ce9. Page integration/module cleanup commit: 73ae9061830b98996523fca171a78e0ad6f8bf6c. GitHub Actions run 50577622093 (Go matrix) and 50577622047 (CSS fuzz) are queued. Local Go tests, race tests, and vet have not been run; verification remains pending.
