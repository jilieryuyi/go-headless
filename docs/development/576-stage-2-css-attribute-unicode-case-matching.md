# Stage 576 — Attribute Unicode case matching

## Goal
Verify the CSS attribute selector `i` flag performs ASCII-only case folding and does not collapse distinct non-ASCII values.

## Scope
- ASCII letters inside values containing non-ASCII characters.
- Non-ASCII case distinctions under `i`, `s`, and default matching.
- Escaped Unicode string content.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute matching and ASCII-insensitive comparison behavior.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSAttributeUnicodeCaseMatching` in root `css_test.go` for ASCII-only folding, non-ASCII case distinction, exact `s`/default matching, and escaped Unicode string values.
- [x] Verified expected matching outcomes for `Ä` versus `ä` while ASCII letters fold under `i`.
- [x] No production change indicated; existing ASCII comparison and CSS string escape decoding satisfy these cases.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 577.

## Acceptance
- `i` folds ASCII letters while preserving non-ASCII distinctions.
- `s` and default matching remain exact.
- CSS Unicode escapes decode to the intended string value.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50450111465](https://github.com/jilieryuyi/go-headless/actions/runs/50450111465): queued.
- CSS relative-selector Fuzz [50450111438](https://github.com/jilieryuyi/go-headless/actions/runs/50450111438): queued.
- Exact-head validation remains pending; CI delay does not block Stage 577.
