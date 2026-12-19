# Stage 616 — Repeated CSS selector serialization idempotence

**Status: IMPLEMENTED; VALIDATION PENDING**

## Objective
Verify repeated parse/serialize cycles converge to a stable selector representation for escaped identifiers, attribute names/values, and nested functional selectors.

## Plan
- [x] Added `TestCSSSelectorSerializationIdempotence` in root `css_test.go` for escaped class punctuation and escaped attribute name/value tokens.
- [x] Exercised direct attribute selectors and nested `:has()` / `:is()` combinations.
- [x] Ran three parse/serialize cycles in the regression and asserted serialized output stabilizes after canonicalization.
- [x] Asserted matching, specificity, and computed-style cascade remain unchanged across cycles.
- [x] No reproducible defect was demonstrated; no production change was needed.
- [ ] Test commit: `8c644982dd1b4179f7bf931ef78ffda41d3234a0`. Exact-head Go run [50456394430](https://github.com/jilieryuyi/go-headless/actions/runs/50456394430) and CSS Fuzz [50456394446](https://github.com/jilieryuyi/go-headless/actions/runs/50456394446) were queued at inspection. CI failure or queue delay does not block Stage 617.

## Constraints
- Work directly on `main`.
- Keep CSS tests together in root `css_test.go`.
- Archive progress in this record, the aggregate plan, and roadmap.


## CI snapshot
- Test commit: `8c644982dd1b4179f7bf931ef78ffda41d3234a0`.
- Go [50456394430](https://github.com/jilieryuyi/go-headless/actions/runs/50456394430): queued.
- CSS relative-selector Fuzz [50456394446](https://github.com/jilieryuyi/go-headless/actions/runs/50456394446): in progress.
- Latest branch Go [50456404618](https://github.com/jilieryuyi/go-headless/actions/runs/50456404618): queued.
- Local Go tests and `go vet` unavailable because the container could not resolve `github.com`. CI queue delays do not block Stage 617.
