# Stage 512 — Verify namespace propagation through nested functional selectors in :has()

## Goal

Exercise nested :is(), :where(), and :not() compositions inside :has() and verify both namespace-aware matching and specificity-driven cascade behavior.

## Scope and decisions

- Add colocated regression coverage beside css.go in root css_test.go.
- Cover child-relative selectors with nested functional pseudo-classes and multiple namespace bindings.
- Include same-local-name elements in different namespaces to catch accidental namespace leakage.
- Verify specificity and computed-style cascade for :has() arguments, including :where() zero specificity.
- Change production code only when a test demonstrates a defect.
- CI failures or delays do not block Stage 513.

## Verification

- Run focused/full Go tests and vet when local execution is available.
- Track exact-head Ubuntu, Windows, macOS and CSS Fuzz outcomes.

## Status

IMPLEMENTED; VALIDATION PENDING.

- [x] Add colocated nested functional namespace matching tests for :is(), :where(), and :not() in :has().
- [x] Verify namespace-aware positive matching and specificity (including :where() zero specificity).
- [x] Verify computed-style cascade for :has(:is()) and :has(:where()).
- [ ] Run focused/full Go tests and vet where available.
- [x] Trigger exact-head Go [50439868850](https://github.com/jilieryuyi/go-headless/actions/runs/50439868850) and CSS Fuzz [50439868777](https://github.com/jilieryuyi/go-headless/actions/runs/50439868777) for test commit `696153a91be3f6dda8471d2cfda6374cb3784789`; both runs were queued at last check. Final outcomes pending.
- [ ] Run focused/full tests and vet where available.
- [ ] Record exact-head Go and CSS Fuzz outcomes.
