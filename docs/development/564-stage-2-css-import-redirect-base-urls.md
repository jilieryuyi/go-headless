# Stage 564 — Nested CSS imports after redirects

## Goal

Verify relative `@import` resolution uses the final response URL at every level of a redirecting stylesheet chain.

## Acceptance

- The linked root stylesheet redirects into a different directory.
- Its relative import resolves from the root stylesheet's final URL.
- The imported stylesheet redirects again into another directory.
- Its nested relative import resolves from that second final URL.
- All expected request paths are fetched exactly once.
- Computed declarations from root, imported, and nested stylesheets are present.
- Keep the navigation regression in the existing `page_pipeline_test.go`.

## Progress

- [x] Audit current navigation/import code: external and imported stylesheets parse against `ResourceResponse.FinalURL` when available.
- [x] Add a two-hop redirect integration test with nested relative imports.
- [x] Assert exact request paths and cascade results.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-head Ubuntu, macOS, and Windows CI; fix any demonstrated failures.
- [ ] Mark validation complete only after exact-head jobs finish.

## Verification

- Test commit: `a8506728a545a10b1a71a606e018c9a32c870fd6`.
- Earlier Stage 562/563 runs were still queued at the last observed check; they are not treated as passing.
