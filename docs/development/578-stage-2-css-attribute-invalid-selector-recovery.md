# Stage 578 — Invalid attribute selector recovery

## Goal
Verify malformed attribute selectors are rejected safely without suppressing valid sibling selectors or later CSS rules.

## Scope
- Invalid/missing matcher values.
- Invalid attribute matching flags.
- Trailing garbage after quoted values.
- Mixed valid and invalid selector-list branches and subsequent stylesheet rules.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute-selector parser validation and recovery behavior.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSInvalidAttributeSelectorRecovery` in root `css_test.go` for missing values, malformed operators, invalid flags, and trailing garbage.
- [x] Verified invalid top-level rules are dropped while valid sibling selectors and later rules survive.
- [x] Verified `:is()` discards invalid branches and `:not()` rejects an invalid selector list; no production change indicated.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 579.

## Acceptance
- Invalid attribute selectors do not become valid matches.
- Valid sibling selectors and later rules remain available.
- No partial malformed attribute selector is retained.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50450282723](https://github.com/jilieryuyi/go-headless/actions/runs/50450282723): queued.
- CSS relative-selector Fuzz [50450282731](https://github.com/jilieryuyi/go-headless/actions/runs/50450282731): queued.
- Exact-head validation remains pending; CI delay does not block Stage 579.
