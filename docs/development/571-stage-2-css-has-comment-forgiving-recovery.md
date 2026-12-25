# Stage 571 — `:has()` comment forgiving recovery

## Goal
Verify comments containing selector-like delimiters do not interfere with forgiving relative-selector list parsing or recovery.

## Scope
- Comment-contained commas, parentheses, and invalid pseudo-like fragments are ignored while valid sibling branches remain available.
- Unterminated comments in a relative selector fail safely without exposing a partial valid branch.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed forgiving relative-selector recovery and comment handling in selector tokenization.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSHasCommentForgivingRecovery` in root `css_test.go`.
- [x] Verified comments containing commas, unmatched parentheses, and fake pseudo fragments do not suppress a valid sibling branch.
- [x] Verified an unterminated comment rejects the containing selector; no production change indicated.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 572.

## Acceptance
- Valid relative branches survive comments containing fake separators and pseudo fragments.
- Unterminated comments invalidate the affected selector safely.
- No partial malformed branch is retained.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50449734877](https://github.com/jilieryuyi/go-headless/actions/runs/50449734877): queued.
- CSS relative-selector Fuzz [50449734907](https://github.com/jilieryuyi/go-headless/actions/runs/50449734907): queued.
- Exact-head validation remains pending; CI delay does not block Stage 572.
