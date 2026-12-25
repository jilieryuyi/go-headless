# Stage 516 — Validate nested :has() rejection boundaries

## Goal

Ensure nested :has() is rejected wherever it appears inside a :has() relative selector, while quoted attribute values and escaped identifier punctuation do not create false positives.

## Scope and decisions

- Add focused parser regression tests in root css_test.go.
- Cover nested :has() through :is(), :where(), and :not().
- Cover :has-like text inside quoted attribute values and escaped class identifiers.
- Verify malformed nested forms are rejected without rejecting valid literal text.
- Change parser implementation only if tests demonstrate a defect.
- CI failures or delays do not block Stage 517.

## Verification

- Run focused/full Go tests and vet when local execution is available.
- Track exact-head Go matrix and CSS selector fuzz workflow.

## Status

IMPLEMENTED; VALIDATION PENDING.

- [x] Add nested :has() rejection tests through :is(), :where(), and :not().
- [x] Add valid quoted-attribute and escaped-identifier false-positive boundary tests.
- [x] Keep tests beside css.go in root css_test.go.
- [ ] Run focused/full Go tests and vet where available.
- [x] The initial run [50440395234](https://github.com/jilieryuyi/go-headless/actions/runs/50440395234) exposed an over-escaped test fixture; corrected it in `86d9781215987976e8cdd5aa5f2f99d3839f1ee6`. Corrected Go run [50440511629](https://github.com/jilieryuyi/go-headless/actions/runs/50440511629): Ubuntu and Windows passed, macOS queued at last check. CSS Fuzz [50440511649](https://github.com/jilieryuyi/go-headless/actions/runs/50440511649) remained in progress.
