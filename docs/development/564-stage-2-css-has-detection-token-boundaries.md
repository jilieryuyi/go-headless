# Stage 564 — `:has()` detection token boundaries

## Goal
Ensure nested-`:has()` detection recognizes actual pseudo-class tokens rather than text that merely resembles one inside attribute strings or escaped identifiers.

## Scope
- Quoted attribute values containing `:has(` are ordinary string content.
- Escaped identifier punctuation resembling a `:has()` token is not a pseudo-class.
- Confirm the resulting relative selectors remain parseable and matchable.
- Keep CSS tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed `containsCSSHasPseudo` handling of escapes, comments, and attribute-value strings.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSHasDetectionIgnoresAttributeStringsAndEscapedIdentifiers` in root `css_test.go`.
- [x] Covered a quoted attribute value containing `:has(` and an escaped class identifier resembling a pseudo-class; both are expected to remain valid and match.
- [x] No production-code change indicated by source inspection; CI validation remains pending.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 565.

## Acceptance
- Attribute string content resembling `:has()` does not invalidate an outer `:has()`.
- Escaped identifier content resembling `:has()` does not invalidate an outer `:has()`.
- Both selectors still match their intended elements.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Latest test commit `15ca940b7e7a17c35d0b2608bb25a8c4c3c2850e` had no Actions run visible at refresh time.
- Prior Go runs are queued; Stage 563 CSS Fuzz [50449010842](https://github.com/jilieryuyi/go-headless/actions/runs/50449010842) remains in progress.
