# Stage 567 — Preserve active document on CSS navigation failure

## Goal

Protect the page's transactional navigation contract when a candidate document's linked stylesheet fails to load.

## Policy

- Linked stylesheet failures and imported stylesheet failures currently fail the candidate navigation.
- Image resource failures are recorded as non-fatal resource errors.
- Do not silently weaken stylesheet failure handling; a failed candidate must not replace the previously committed document.

## Progress

- [x] Add a two-navigation integration test: first commit a valid page, then attempt a page whose stylesheet returns HTTP 503.
- [x] Assert the failed navigation returns an error and the exact previously committed document remains active and queryable.
- [ ] Run focused/full tests, race, and vet; inspect exact-head CI.
- [ ] Correct any demonstrated regression before closing the stage.

## Verification

- Test commit: df232a39796b36cca14eb7cdb499990de0a1ebfa.
- Validation pending; no local Go test execution is claimed.
