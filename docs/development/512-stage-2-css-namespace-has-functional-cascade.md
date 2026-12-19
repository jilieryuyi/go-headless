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

PLANNED.

- [ ] Add colocated nested functional namespace matching and cascade tests.
- [ ] Run focused/full tests and vet where available.
- [ ] Record exact-head Go and CSS Fuzz outcomes.
