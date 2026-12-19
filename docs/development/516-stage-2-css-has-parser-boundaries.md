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
- [x] Triggered exact-head Go [50440395234](https://github.com/jilieryuyi/go-headless/actions/runs/50440395234) and CSS Fuzz [50440395188](https://github.com/jilieryuyi/go-headless/actions/runs/50440395188) for test commit `0b59fb44fa74d0a14eeaadd4cffa309445d0074c`; Go queued and CSS Fuzz in progress at last check. Final outcomes pending.
