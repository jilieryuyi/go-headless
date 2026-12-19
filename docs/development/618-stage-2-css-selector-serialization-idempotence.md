# Stage 618 — CSS selector serialization idempotence

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Record and validate the already-landed repeated CSS selector serialization regression, which was present in `css_test.go` but missing a correctly numbered stage record.

## Changes
- Existing test: `TestCSSSelectorSerializationIdempotence`.
- Covers escaped class punctuation, escaped attribute names and values, and nested functional selectors.
- Runs three parse/serialize cycles and checks canonical output stability.
- Checks matching, specificity, and computed-style cascade at every cycle.
- This stage is a documentation/progress reconciliation for commit `8c644982dd1b4179f7bf931ef78ffda41d3234a0`; it does not duplicate the test.

## Files
- `css_test.go` — test landed in the CSS test file.
- `docs/development/000-development-plan.md` and `docs/roadmap.md` — stage numbering and status reconciled.

## Validation
- Test commit: `8c644982dd1b4179f7bf931ef78ffda41d3234a0`.
- Exact-head Go tests/vet and CSS Fuzz status: pending inspection.
- No local Go execution is claimed.
- CI failure or queue delay does not block further development.

## Handoff
Stage 619 extends repeated serialization coverage to namespace-qualified selectors and comments.
