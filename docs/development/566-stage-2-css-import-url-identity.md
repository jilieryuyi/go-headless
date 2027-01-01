# Stage 566 — CSS import URL identity and fragment deduplication

## Goal

Verify URL fragments do not create distinct network/cache identities for CSS imports, while repeated imports retain their independent cascade positions.

## Audit

- `stylesheetURLKey` clones the URL and removes `Fragment`, matching HTTP fetch identity.
- Ancestor-cycle checks happen before the navigation cache lookup.
- Redirect final URLs are added to the ancestor set and both request/final URL keys are cached after successful expansion.
- Existing `TestNavigateLoadsNestedCSSImports` covers redirect aliases, nested cycle protection, and duplicate import cascade positions.

## Progress

- [x] Add a focused navigation integration test importing one stylesheet through two distinct fragments.
- [x] Assert the server receives one request.
- [x] Assert both import positions remain represented in the expanded rule list.
- [ ] Run focused/full tests, race, vet, and inspect exact-head CI.
- [ ] Fix any demonstrated cache/cycle defect before closing the stage.

## Verification

- Regression test commit: `fefc54096a2fe1baa9b81a832ad5d930f2025637`.
- Validation remains pending; no local test execution is claimed.
