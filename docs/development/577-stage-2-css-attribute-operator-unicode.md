# Stage 577 — Attribute operator Unicode semantics

## Goal
Verify all CSS attribute matching operators behave consistently with Unicode values and optional matching flags.

## Scope
- `~=` token, `|=` language-prefix, `^=` prefix, `$=` suffix, and `*=` substring operators.
- Unicode values under ASCII-insensitive `i` and case-sensitive `s` matching.
- Empty token/substring edge cases retain existing semantics.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute matching operators and empty-value handling.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSAttributeOperatorsWithUnicodeValues` in root `css_test.go` for `~=`, `|=`, `^=`, `$=`, and `*=`.
- [x] Covered Unicode values, ASCII-only `i` folding, `s` exact matching, and empty substring/prefix/suffix cases.
- [x] No production change indicated; existing operator matching satisfies the expected semantics.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 578.

## Acceptance
- Each operator matches its intended Unicode value semantics.
- `i` folds ASCII only; `s` remains exact.
- Empty edge cases remain consistent with the supported selector grammar.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50450193887](https://github.com/jilieryuyi/go-headless/actions/runs/50450193887): queued.
- CSS relative-selector Fuzz [50450193745](https://github.com/jilieryuyi/go-headless/actions/runs/50450193745): queued.
- Exact-head validation remains pending; CI delay does not block Stage 578.
